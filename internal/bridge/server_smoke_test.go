package bridge_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bdprk/pi-desktop/internal/bridge"
	"github.com/bdprk/pi-desktop/internal/config"
	piresolve "github.com/bdprk/pi-desktop/internal/pi"
	"github.com/bdprk/pi-desktop/internal/session"
)

const realPiTestEnv = "PI_DESKTOP_REAL_PI"

// requireRealPi keeps tests that need a real local pi installation opt-in.
// Ordinary CI has no pi CLI on PATH and must not fail because of that.
func requireRealPi(t *testing.T) {
	t.Helper()
	if os.Getenv(realPiTestEnv) != "1" && os.Getenv("PI_DESKTOP_REAL_E2E") != "1" {
		t.Skipf("set %s=1 to run tests that need the real pi CLI", realPiTestEnv)
	}
	if _, err := piresolve.ResolveExecutable(); err != nil {
		t.Skipf("pi CLI is not available: %v", err)
	}
}

func waitForCounter(t *testing.T, name string, counter *atomic.Int32, want int32) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if counter.Load() == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("%s=%d, want %d", name, counter.Load(), want)
}

func TestBridgeSmoke(t *testing.T) {
	root := t.TempDir()
	if wd, err := os.Getwd(); err == nil {
		t.Logf("cwd=%s", wd)
	}
	if _, err := os.Stat(filepath.Join("..", "..", "preview", "index.html")); err != nil {
		t.Logf("preview check: %v", err)
	}
	agentDir := filepath.Join(root, "agent")
	sessionsDir := filepath.Join(root, "sessions")
	projectDir := filepath.Join(root, "project")
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sessionID := "01b23456-789a-7bcd-8def-0123456789ab"
	folder := "--" + strings.Trim(strings.NewReplacer(":", "-", "\\", "--", "/", "--").Replace(filepath.Clean(projectDir)), "-") + "--"
	filePath := filepath.Join(sessionsDir, folder, "2026-12-23T10-00-00-000Z_"+sessionID+".jsonl")
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	lines := []map[string]any{
		{"type": "session", "version": 3, "id": sessionID, "timestamp": now.Format(time.RFC3339Nano), "cwd": projectDir},
		{"type": "message", "id": "m1", "parentId": sessionID, "timestamp": now.Add(time.Second).Format(time.RFC3339Nano), "message": map[string]any{"role": "user", "content": "hello smoke", "timestamp": now.UnixMilli()}},
	}
	var data bytes.Buffer
	for _, line := range lines {
		encoded, _ := json.Marshal(line)
		data.Write(encoded)
		data.WriteByte('\n')
	}
	if err := os.WriteFile(filePath, data.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	store, err := session.NewStore(session.StoreOptions{SessionsDir: sessionsDir})
	if err != nil {
		t.Fatal(err)
	}
	server, err := bridge.New(bridge.Options{
		Config:                config.NewStore(agentDir),
		Sessions:              store,
		DisableBackgroundScan: true,
		PreviewDir:            filepath.Join("..", "..", "preview"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	var minimized, maximized, restored, closed atomic.Int32
	server.SetWindowActions(bridge.WindowActions{
		Minimize: func() { minimized.Add(1) },
		Maximize: func() { maximized.Add(1) },
		Restore:  func() { restored.Add(1) },
		Close:    func() { closed.Add(1) },
	})
	base, err := server.Start()
	if err != nil {
		t.Fatal(err)
	}

	request := func(method, path string, body any) (int, map[string]any) {
		var reader *bytes.Reader
		if body == nil {
			reader = bytes.NewReader(nil)
		} else {
			encoded, _ := json.Marshal(body)
			reader = bytes.NewReader(encoded)
		}
		req, _ := http.NewRequest(method, base+strings.TrimPrefix(path, "/"), reader)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer resp.Body.Close()
		var payload map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&payload)
		return resp.StatusCode, payload
	}

	status, bootstrap := request("GET", "/api/bootstrap", nil)
	if status != 200 {
		t.Fatalf("bootstrap status=%d payload=%v", status, bootstrap)
	}
	if got := len(bootstrap["sessions"].([]any)); got != 1 {
		t.Fatalf("sessions=%d want 1", got)
	}
	piInfo, ok := bootstrap["pi"].(map[string]any)
	if !ok {
		t.Fatalf("pi status missing: %v", bootstrap["pi"])
	}
	if _, err := piresolve.ResolveExecutable(); err == nil {
		if piInfo["found"] != true {
			t.Fatalf("pi status=%v, want found=true because pi is on PATH", piInfo)
		}
	} else {
		if piInfo["found"] != false {
			t.Fatalf("pi status=%v, want found=false because pi is not on PATH", piInfo)
		}
		t.Logf("pi CLI unavailable; smoke test continues without a real pi: %v", piInfo["error"])
	}

	status, heat := request("GET", "/api/heatmap?range=7", nil)
	if status != 200 || len(heat["days"].([]any)) != 7 {
		t.Fatalf("heatmap status=%d payload=%v", status, heat)
	}

	status, settings := request("PUT", "/api/settings", map[string]any{"theme": "dark", "language": "en"})
	if status != 200 || settings["theme"] != "dark" || settings["language"] != "en" {
		t.Fatalf("settings status=%d payload=%v", status, settings)
	}

	status, _ = request("POST", "/api/window/restore", nil)
	if status != 200 {
		t.Fatalf("window restore status=%d", status)
	}
	waitForCounter(t, "window restored", &restored, 1)

	status, models := request("POST", "/api/models", map[string]any{"provider": "smoke", "id": "model-1", "name": "Smoke", "nativeThinking": true})
	if status != 200 || models["ok"] != true {
		t.Fatalf("model create status=%d payload=%v", status, models)
	}
	status, _ = request("DELETE", "/api/models?provider=smoke&id=model-1", nil)
	if status != 200 {
		t.Fatalf("model delete status=%d", status)
	}

	status, project := request("POST", "/api/projects", map[string]any{"name": "Smoke Project", "path": projectDir})
	if status != 200 || project["ok"] != true {
		t.Fatalf("project status=%d payload=%v", status, project)
	}

	status, updatedProject := request("POST", "/api/projects", map[string]any{"action": "update", "path": projectDir, "newName": "Smoke Project Renamed"})
	if status != 200 || updatedProject["ok"] != true || updatedProject["name"] != "Smoke Project Renamed" {
		t.Fatalf("project update status=%d payload=%v", status, updatedProject)
	}

	movedDir := filepath.Join(t.TempDir(), "moved")
	status, updatedProject = request("POST", "/api/projects", map[string]any{"action": "update", "path": projectDir, "newName": "Smoke Project", "newPath": movedDir})
	if status != 200 || updatedProject["ok"] != true {
		t.Fatalf("project move status=%d payload=%v", status, updatedProject)
	}
	status, _ = request("DELETE", "/api/projects?path="+url.QueryEscape(movedDir), nil)
	if status != 200 {
		t.Fatalf("project cleanup status=%d", status)
	}

	status, pin := request("POST", "/api/sessions/action", map[string]any{"action": "pin", "sessionId": sessionID})
	if status != 200 || pin["ok"] != true {
		t.Fatalf("pin status=%d payload=%v", status, pin)
	}

	for _, action := range []string{"minimize", "maximize", "close"} {
		status, payload := request("POST", "/api/window/"+action, nil)
		if status != 200 || payload["ok"] != true {
			t.Fatalf("window %s status=%d payload=%v", action, status, payload)
		}
	}
	waitForCounter(t, "window minimized", &minimized, 1)
	waitForCounter(t, "window maximized", &maximized, 1)
	waitForCounter(t, "window closed", &closed, 1)

	resp, err := http.Get(base)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var html bytes.Buffer
	_, _ = html.ReadFrom(resp.Body)
	if !strings.Contains(html.String(), "pi-bridge-window") {
		t.Fatalf("index html missing bridge injection: status=%d body=%s", resp.StatusCode, html.String()[:min(300, html.Len())])
	}

	streamCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	streamReq, _ := http.NewRequestWithContext(streamCtx, http.MethodGet, base+"api/chat/stream", nil)
	streamResp, err := http.DefaultClient.Do(streamReq)
	if err != nil {
		t.Fatal(err)
	}
	defer streamResp.Body.Close()
	if contentType := streamResp.Header.Get("Content-Type"); !strings.Contains(contentType, "text/event-stream") {
		t.Fatalf("stream content type=%q", contentType)
	}
	reader := bufio.NewReader(streamResp.Body)
	firstLine, _ := reader.ReadString('\n')
	if !strings.Contains(firstLine, "retry:") {
		t.Fatalf("first SSE line=%q", firstLine)
	}
	buffer := make([]byte, 512)
	n, _ := io.ReadAtLeast(reader, buffer, 20)
	if !strings.Contains(string(buffer[:n]), "bridge_ready") {
		t.Fatalf("SSE ready event missing: %q", string(buffer[:n]))
	}

	fmt.Println("smoke ok")
}

func TestRealBootstrap(t *testing.T) {
	requireRealPi(t)
	store, err := session.OpenDefaultStore()
	if err != nil {
		t.Skip(err)
	}
	cfg, err := config.DefaultStore()
	if err != nil {
		t.Skip(err)
	}
	server, err := bridge.New(bridge.Options{
		Config:                cfg,
		Sessions:              store,
		DisableBackgroundScan: true,
		PreviewDir:            filepath.Join("..", "..", "preview"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	base, err := server.Start()
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get(base + "api/bootstrap")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	counts, _ := payload["counts"].(map[string]any)
	t.Logf("real bootstrap: status=%d sessions=%v projects=%v models=%v mcp=%v extensions=%v skills=%v pi=%v discovered=%v",
		resp.StatusCode, counts["sessions"], counts["projects"], counts["models"],
		counts["mcpServers"], counts["extensions"], counts["skills"], payload["pi"], counts["discoveredModels"])
	if counts["sessions"].(float64) < 1 {
		t.Fatalf("expected real sessions")
	}
}
