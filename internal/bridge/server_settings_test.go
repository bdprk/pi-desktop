package bridge

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"github.com/bdprk/pi-desktop/internal/config"
)

func newSettingsTestServer(t *testing.T, store *config.Store) *Server {
	t.Helper()
	return &Server{
		config: store,
		logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}

func putSettings(t *testing.T, handler http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/api/settings", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestSettingsShortcutsPartialUpdatesDeepMerge(t *testing.T) {
	store := config.NewStore(testTempDir(t))
	handler := newSettingsTestServer(t, store).routes()

	if rec := putSettings(t, handler, `{"shortcuts":{"newChat":"Ctrl+Alt+N"}}`); rec.Code != http.StatusOK {
		t.Fatalf("first shortcut update status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := putSettings(t, handler, `{"shortcuts":{"search":"Ctrl+Alt+S"}}`); rec.Code != http.StatusOK {
		t.Fatalf("second shortcut update status=%d body=%s", rec.Code, rec.Body.String())
	}

	settings, err := store.LoadDesktopSettings()
	if err != nil {
		t.Fatalf("LoadDesktopSettings: %v", err)
	}
	if got := settings.Shortcuts[config.ShortcutNewChat]; got != "Ctrl+Alt+N" {
		t.Fatalf("newChat shortcut = %q, want Ctrl+Alt+N (partial update was overwritten)", got)
	}
	if got := settings.Shortcuts[config.ShortcutSearch]; got != "Ctrl+Alt+S" {
		t.Fatalf("search shortcut = %q, want Ctrl+Alt+S", got)
	}
	if got := settings.Shortcuts[config.ShortcutArchive]; got != config.DefaultShortcuts()[config.ShortcutArchive] {
		t.Fatalf("archive shortcut = %q, want default", got)
	}
}

func TestSettingsMCPExposureWriteFailureDoesNotPersist(t *testing.T) {
	store := config.NewStore(testTempDir(t))
	const malformed = "{not-json"
	if err := os.WriteFile(store.MCPPath(), []byte(malformed), 0o644); err != nil {
		t.Fatalf("write mcp.json: %v", err)
	}
	handler := newSettingsTestServer(t, store).routes()

	rec := putSettings(t, handler, `{"mcpExposure":"hidden"}`)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d, want 500; body=%s", rec.Code, rec.Body.String())
	}
	settings, err := store.LoadDesktopSettings()
	if err != nil {
		t.Fatalf("LoadDesktopSettings: %v", err)
	}
	if settings.MCPExposure != config.ExposureCodemode {
		t.Fatalf("desktop settings mcpExposure = %q, want unchanged %q", settings.MCPExposure, config.ExposureCodemode)
	}
	data, err := os.ReadFile(store.MCPPath())
	if err != nil {
		t.Fatalf("read mcp.json: %v", err)
	}
	if string(data) != malformed {
		t.Fatalf("mcp.json changed to %q", string(data))
	}
}

func TestSettingsMCPExposureSuccessUpdatesBothFiles(t *testing.T) {
	store := config.NewStore(testTempDir(t))
	const mcpJSON = `{"mcpServers":{"alpha":{"command":"node","exposure":"codemode","toolExposure":{"read":"direct"}}}}`
	if err := os.WriteFile(store.MCPPath(), []byte(mcpJSON), 0o644); err != nil {
		t.Fatalf("write mcp.json: %v", err)
	}
	handler := newSettingsTestServer(t, store).routes()

	rec := putSettings(t, handler, `{"mcpExposure":"hidden"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	settings, err := store.LoadDesktopSettings()
	if err != nil {
		t.Fatalf("LoadDesktopSettings: %v", err)
	}
	if settings.MCPExposure != config.ExposureHidden {
		t.Fatalf("desktop settings mcpExposure = %q, want hidden", settings.MCPExposure)
	}
	data, err := os.ReadFile(store.MCPPath())
	if err != nil {
		t.Fatalf("read mcp.json: %v", err)
	}
	var root struct {
		MCPServers map[string]map[string]any `json:"mcpServers"`
	}
	if err := json.Unmarshal(data, &root); err != nil {
		t.Fatalf("decode mcp.json: %v", err)
	}
	if got := root.MCPServers["alpha"]["exposure"]; got != config.ExposureHidden {
		t.Fatalf("mcp server exposure = %v, want hidden", got)
	}
	if _, ok := root.MCPServers["alpha"]["toolExposure"]; !ok {
		t.Fatalf("toolExposure was dropped: %s", data)
	}
}

func TestSettingsMCPExposureConcurrentKeepsFilesConsistent(t *testing.T) {
	store := config.NewStore(testTempDir(t))
	if err := os.WriteFile(store.MCPPath(), []byte(`{"mcpServers":{"alpha":{"command":"node"}}}`), 0o644); err != nil {
		t.Fatalf("write mcp.json: %v", err)
	}
	handler := newSettingsTestServer(t, store).routes()
	values := []string{config.ExposureHidden, config.ExposureDirect, config.ExposureDeferred, config.ExposureCodemode}

	var wg sync.WaitGroup
	statuses := make(chan int, 16)
	for index := 0; index < 16; index++ {
		wg.Add(1)
		go func(value string) {
			defer wg.Done()
			body, _ := json.Marshal(map[string]any{"mcpExposure": value})
			req := httptest.NewRequest(http.MethodPut, "/api/settings", bytes.NewReader(body))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			statuses <- rec.Code
		}(values[index%len(values)])
	}
	wg.Wait()
	close(statuses)
	for status := range statuses {
		if status != http.StatusOK {
			t.Fatalf("concurrent status=%d", status)
		}
	}

	settings, err := store.LoadDesktopSettings()
	if err != nil {
		t.Fatalf("LoadDesktopSettings: %v", err)
	}
	data, err := os.ReadFile(store.MCPPath())
	if err != nil {
		t.Fatalf("read mcp.json: %v", err)
	}
	var root struct {
		MCPServers map[string]map[string]any `json:"mcpServers"`
	}
	if err := json.Unmarshal(data, &root); err != nil {
		t.Fatalf("decode mcp.json: %v", err)
	}
	if got := root.MCPServers["alpha"]["exposure"]; got != settings.MCPExposure {
		t.Fatalf("mcp.json exposure=%v desktop settings=%q are inconsistent", got, settings.MCPExposure)
	}
}
