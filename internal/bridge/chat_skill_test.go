package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bdprk/pi-desktop/internal/config"
	"github.com/bdprk/pi-desktop/internal/pi"
	"github.com/bdprk/pi-desktop/internal/session"
)

func writeSkillFixture(t *testing.T, dir, frontmatterName, body string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	nameLine := ""
	if frontmatterName != "" {
		nameLine = "name: " + frontmatterName + "\n"
	}
	content := "---\n" + nameLine + "description: Test skill\n---\n\n" + body + "\n"
	path := filepath.Join(dir, "SKILL.md")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestHandleChatSendForwardsSkillSlashTextVerbatim(t *testing.T) {
	root := testTempDir(t)
	projectDir := filepath.Join(root, "project")
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	agentDir := filepath.Join(root, "agent")
	skillDir := filepath.Join(agentDir, "skills", "dir-alpha")
	writeSkillFixture(t, skillDir, "dir-alpha", "alpha instructions")

	cfg := config.NewStore(agentDir)
	store, err := session.NewStore(session.StoreOptions{SessionsDir: filepath.Join(root, "sessions")})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer store.Close()

	srv := &Server{config: cfg, sessions: store}
	manager := newChatManager(context.Background(), srv)
	defer manager.Close()
	srv.chat = manager

	client := newScriptedRPCClient()
	client.events <- pi.RPCEvent{
		Type:    "response",
		Command: "get_state",
		Success: true,
		Raw: map[string]any{
			"type": "response", "id": "test-get-state", "command": "get_state", "success": true,
			"data": map[string]any{"sessionId": "sess-1", "sessionFile": ""},
		},
	}
	launchCh := make(chan pi.LaunchOptions, 1)
	manager.startRPC = func(_ context.Context, opts pi.LaunchOptions) (piRPCClient, error) {
		launchCh <- opts
		return client, nil
	}

	resCh := make(chan *httptest.ResponseRecorder, 1)
	sendBody := map[string]any{
		"message": "/skill:dir-alpha \n请使用技能\n",
		"cwd":     projectDir,
		"skills":  []string{"dir-alpha"},
	}
	encoded, err := json.Marshal(sendBody)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/chat/send", bytes.NewReader(encoded))
		req.Header.Set("Content-Type", "application/json")
		srv.handleChatSend(rec, req)
		resCh <- rec
	}()

	var launch pi.LaunchOptions
	select {
	case launch = <-launchCh:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for pi launch")
	}
	if len(launch.Skills) != 1 || !sameLocalPath(launch.Skills[0], skillDir) {
		t.Fatalf("launch --skill paths = %v, want [%s]", launch.Skills, skillDir)
	}

	var firstCmd map[string]any
	select {
	case firstCmd = <-client.sent:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for first RPC command")
	}
	if firstCmd["type"] != "get_state" {
		t.Fatalf("expected initial get_state, got %#v", firstCmd)
	}
	sessionPath := filepath.Join(root, "sessions", "session-1.jsonl")
	if err := os.MkdirAll(filepath.Dir(sessionPath), 0o755); err != nil {
		t.Fatal(err)
	}
	header := `{"type":"session","id":"sess-1","cwd":"` + filepath.ToSlash(projectDir) + `"}` + "\n"
	if err := os.WriteFile(sessionPath, []byte(header), 0o644); err != nil {
		t.Fatal(err)
	}
	client.events <- pi.RPCEvent{
		Type:    "response",
		Command: "get_state",
		Success: true,
		Raw: map[string]any{
			"type": "response", "id": firstCmd["id"], "command": "get_state", "success": true,
			"data": map[string]any{"sessionId": "sess-1", "sessionFile": sessionPath},
		},
	}

	var promptCmd map[string]any
	select {
	case promptCmd = <-client.sent:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for prompt RPC command")
	}
	if promptCmd["type"] != "prompt" {
		t.Fatalf("expected prompt command, got %#v", promptCmd)
	}
	wantMessage := sendBody["message"].(string)
	if got, _ := promptCmd["message"].(string); got != wantMessage {
		t.Fatalf("pi prompt message = %q, want verbatim %q", got, wantMessage)
	}
	if _, exists := promptCmd["skills"]; exists {
		t.Fatalf("unexpected non-standard skills field in pi RPC prompt: %#v", promptCmd)
	}

	client.events <- pi.RPCEvent{
		Type: "response", Command: "prompt", Success: true, Disposition: "started",
		Raw: map[string]any{
			"type": "response", "id": promptCmd["id"], "command": "prompt", "success": true,
			"data": map[string]any{"disposition": "started"},
		},
	}

	select {
	case rec := <-resCh:
		if rec.Code != http.StatusOK {
			t.Fatalf("handleChatSend status = %d body=%s", rec.Code, rec.Body.String())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for handleChatSend response")
	}
}

func TestResolveSkillPathsHandlesStandaloneAndCwd(t *testing.T) {
	root := testTempDir(t)
	agentDir := filepath.Join(root, "agent")
	skillsRoot := filepath.Join(agentDir, "skills")
	standaloneFile := filepath.Join(skillsRoot, "standalone.md")
	if err := os.MkdirAll(skillsRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(standaloneFile, []byte("---\nname: standalone-md\ndescription: d\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	skillDir := filepath.Join(skillsRoot, "dir-alpha")
	writeSkillFixture(t, skillDir, "dir-alpha", "alpha")
	nestedDir := filepath.Join(skillsRoot, "bundle", "inner-skill")
	writeSkillFixture(t, nestedDir, "inner-skill", "inner")

	projectDir := filepath.Join(root, "project")
	projectSkillDir := filepath.Join(projectDir, ".agents", "skills", "proj-skill")
	writeSkillFixture(t, projectSkillDir, "proj-skill", "project skill")

	srv := &Server{config: config.NewStore(agentDir)}
	got := srv.resolveSkillPaths([]string{"standalone-md", "inner-skill", "dir-alpha", "proj-skill"}, projectDir)
	want := []string{standaloneFile, nestedDir, skillDir, projectSkillDir}
	if len(got) != len(want) {
		t.Fatalf("resolveSkillPaths len = %d (%v), want %d (%v)", len(got), got, len(want), want)
	}
	for i := range want {
		if !sameLocalPath(got[i], want[i]) {
			t.Fatalf("resolveSkillPaths[%d] = %q, want %q (all=%v)", i, got[i], want[i], got)
		}
	}
	for _, path := range got {
		if !filepath.IsAbs(path) {
			t.Fatalf("resolved skill path is not absolute: %q", path)
		}
	}
}
