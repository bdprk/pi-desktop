package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bdprk/pi-desktop/internal/config"
	"github.com/bdprk/pi-desktop/internal/pi"
	"github.com/bdprk/pi-desktop/internal/session"
)

func TestEnsureSyncsPiStateAndPublishesStarted(t *testing.T) {
	root := testTempDir(t)
	sessionsDir := filepath.Join(root, "sessions")
	projectDir := filepath.Join(root, "project")
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}

	cfg := config.NewStore(filepath.Join(root, "agent"))
	store, err := session.NewStore(session.StoreOptions{SessionsDir: sessionsDir})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer store.Close()

	manager := newChatManager(context.Background(), &Server{config: cfg, sessions: store})
	defer manager.Close()
	client := newScriptedRPCClient()
	launchCh := make(chan pi.LaunchOptions, 1)
	manager.startRPC = func(_ context.Context, opts pi.LaunchOptions) (piRPCClient, error) {
		launchCh <- opts
		return client, nil
	}

	type ensureResult struct {
		client piRPCClient
		info   chatSessionInfo
		err    error
	}
	resultCh := make(chan ensureResult, 1)
	go func() {
		client, info, err := manager.Ensure(ChatRequest{Cwd: projectDir})
		resultCh <- ensureResult{client: client, info: info, err: err}
	}()

	var command map[string]any
	select {
	case command = <-client.sent:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for get_state command")
	}
	if command["type"] != "get_state" {
		t.Fatalf("first RPC command = %#v, want get_state", command)
	}

	sessionFile := filepath.Join(sessionsDir, "--project--", "2026-12-24T00-00-00-000Z_real-session-id.jsonl")
	model := map[string]any{
		"id":            "model-a",
		"provider":      "test",
		"contextWindow": float64(128000),
	}
	client.events <- pi.RPCEvent{
		Type:    "response",
		Command: "get_state",
		Success: true,
		Raw: map[string]any{
			"type":    "response",
			"id":      command["id"],
			"command": "get_state",
			"success": true,
			"data": map[string]any{
				"sessionFile":   sessionFile,
				"sessionId":     "real-session-id",
				"model":         model,
				"thinkingLevel": "high",
			},
		},
	}

	var result ensureResult
	select {
	case result = <-resultCh:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Ensure")
	}
	if result.err != nil {
		t.Fatalf("Ensure: %v", result.err)
	}
	if result.client != client {
		t.Fatal("Ensure returned unexpected RPC client")
	}
	wantPath := cleanSessionPath(sessionFile)
	if result.info.SessionID != "real-session-id" || result.info.SessionPath != wantPath {
		t.Fatalf("Ensure info = %#v, want sessionId real-session-id and path %q", result.info, wantPath)
	}
	if result.info.ThinkingLevel != "high" {
		t.Fatalf("Ensure thinkingLevel = %q, want high", result.info.ThinkingLevel)
	}

	launch := <-launchCh
	if launch.SessionPath != "" || launch.Cwd != projectDir {
		t.Fatalf("fresh launch options = %#v, want empty session path and cwd %q", launch, projectDir)
	}

	status := manager.Status()
	if status.SessionID != "real-session-id" || status.SessionPath != wantPath || status.ThinkingLevel != "high" {
		t.Fatalf("manager status = %#v", status)
	}
	statusModel, ok := status.Model.(map[string]any)
	if !ok || statusModel["id"] != "model-a" {
		t.Fatalf("manager model = %#v", status.Model)
	}

	history, _, cancel := manager.Attach(0, true)
	defer cancel()
	started := findBridgeEvent(t, history, "started")
	if started["sessionId"] != "real-session-id" ||
		started["sessionPath"] != wantPath ||
		started["thinkingLevel"] != "high" {
		t.Fatalf("started bridge payload = %#v", started)
	}
	startedModel, ok := started["model"].(map[string]any)
	if !ok || startedModel["id"] != "model-a" {
		t.Fatalf("started model = %#v", started["model"])
	}
}

func TestSessionDetailReturnsRealContextUsage(t *testing.T) {
	root := testTempDir(t)
	sessionsDir := filepath.Join(root, "sessions")
	projectDir := filepath.Join(root, "project")
	agentDir := filepath.Join(root, "agent")
	for _, path := range []string{projectDir, agentDir} {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(agentDir, config.ModelsFileName), []byte(`{
  "providers": {
    "test": {
      "models": [
        {"id": "model-a", "name": "Model A", "contextWindow": 100000}
      ]
    }
  }
}`), 0o644); err != nil {
		t.Fatal(err)
	}

	id := "44444444-4444-7444-8444-444444444444"
	filePath := filepath.Join(sessionsDir, "project", "session.jsonl")
	now := time.Date(2026, 12, 24, 1, 2, 3, 0, time.UTC)
	writeTestSessionLines(t, filePath,
		sessionTestLine("session", map[string]any{
			"version": 3, "id": id, "timestamp": now.Format(time.RFC3339Nano), "cwd": projectDir,
		}),
		sessionTestMessageLine("u1", id, "user", "q", now.Add(time.Second), "", "", nil),
		sessionTestMessageLine("a1", "u1", "assistant", "first", now.Add(2*time.Second), "old-model", "test", map[string]any{
			"input": 900, "output": 100, "cacheRead": 50, "cacheWrite": 0, "totalTokens": 1050,
		}),
		sessionTestMessageLine("u2", "a1", "user", "q", now.Add(3*time.Second), "", "", nil),
		sessionTestMessageLine("a2", "u2", "assistant", "ok", now.Add(4*time.Second), "model-a", "test", map[string]any{
			"input": 500, "output": 100, "cacheRead": 3000, "cacheWrite": 200, "totalTokens": 3800,
		}),
	)

	store, err := session.NewStore(session.StoreOptions{SessionsDir: sessionsDir})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer store.Close()
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}

	server := &Server{config: config.NewStore(agentDir), sessions: store}
	if got := server.resolveSessionContextWindow("missing", "missing"); got != defaultSessionContextWindow {
		t.Fatalf("fallback context window = %d, want %d", got, defaultSessionContextWindow)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/sessions/detail?id="+url.QueryEscape(id), nil)
	rec := httptest.NewRecorder()
	server.handleSessionDetail(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("detail status = %d body=%s", rec.Code, rec.Body.String())
	}
	var payload sessionDetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode detail: %v", err)
	}
	if payload.TotalTokens != 3800 {
		t.Fatalf("totalTokens = %d, want 3800", payload.TotalTokens)
	}
	if payload.ContextTokens != 3700 {
		t.Fatalf("contextTokens = %d, want 3700", payload.ContextTokens)
	}
	if payload.ContextWindow != 100000 {
		t.Fatalf("contextWindow = %d, want 100000", payload.ContextWindow)
	}
	if math.Abs(payload.ContextPct-3.7) > 0.0001 {
		t.Fatalf("contextPct = %v, want 3.7", payload.ContextPct)
	}
	if math.Abs(payload.CacheHit-81.08) > 0.0001 {
		t.Fatalf("cacheHit = %v, want 81.08", payload.CacheHit)
	}
	if len(payload.Turns) != 2 {
		t.Fatalf("turns = %d, want 2", len(payload.Turns))
	}
}

func TestSessionDetailPaginatesTurns(t *testing.T) {
	root := testTempDir(t)
	sessionsDir := filepath.Join(root, "sessions")
	projectDir := filepath.Join(root, "project")
	agentDir := filepath.Join(root, "agent")
	for _, path := range []string{projectDir, agentDir} {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	id := "99999999-9999-7999-8999-999999999999"
	filePath := filepath.Join(sessionsDir, "project", "session.jsonl")
	now := time.Date(2026, 12, 24, 3, 0, 0, 0, time.UTC)
	lines := []string{
		sessionTestLine("session", map[string]any{
			"version": 3, "id": id, "timestamp": now.Format(time.RFC3339Nano), "cwd": projectDir,
		}),
	}
	for i := 0; i < 25; i++ {
		userID := fmt.Sprintf("u%d", i+1)
		assistantID := fmt.Sprintf("a%d", i+1)
		lines = append(lines,
			sessionTestMessageLine(userID, id, "user", fmt.Sprintf("question %d", i+1), now.Add(time.Duration(i*2)*time.Second), "", "", nil),
			sessionTestMessageLine(assistantID, userID, "assistant", fmt.Sprintf("answer %d", i+1), now.Add(time.Duration(i*2+1)*time.Second), "model-a", "test", nil),
		)
	}
	writeTestSessionLines(t, filePath, lines...)
	store, err := session.NewStore(session.StoreOptions{SessionsDir: sessionsDir})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer store.Close()
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	server := &Server{config: config.NewStore(agentDir), sessions: store}

	req := httptest.NewRequest(http.MethodGet, "/api/sessions/detail?id="+url.QueryEscape(id)+"&limit=5", nil)
	rec := httptest.NewRecorder()
	server.handleSessionDetail(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("detail status = %d body=%s", rec.Code, rec.Body.String())
	}
	var payload sessionDetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode detail: %v", err)
	}
	if len(payload.Turns) != 5 {
		t.Fatalf("turns = %d, want 5", len(payload.Turns))
	}
	if payload.TotalTurnCount != 25 || !payload.HasMore || payload.NextBefore == "" {
		t.Fatalf("pagination metadata = %+v", payload)
	}
	if payload.Turns[0].User != "question 21" || payload.Turns[4].User != "question 25" {
		t.Fatalf("wrong page: first=%q last=%q", payload.Turns[0].User, payload.Turns[4].User)
	}

	nextReq := httptest.NewRequest(http.MethodGet, "/api/sessions/detail?id="+url.QueryEscape(id)+"&limit=5&before="+url.QueryEscape(payload.NextBefore), nil)
	nextRec := httptest.NewRecorder()
	server.handleSessionDetail(nextRec, nextReq)
	var nextPayload sessionDetailResponse
	if err := json.Unmarshal(nextRec.Body.Bytes(), &nextPayload); err != nil {
		t.Fatalf("decode next detail: %v", err)
	}
	if len(nextPayload.Turns) != 5 || nextPayload.Turns[4].User != "question 20" {
		t.Fatalf("next page: len=%d last=%q", len(nextPayload.Turns), nextPayload.Turns[len(nextPayload.Turns)-1].User)
	}
}

func TestSessionDetailRejectsUnknownBeforeCursor(t *testing.T) {
	root := testTempDir(t)
	sessionsDir := filepath.Join(root, "sessions")
	projectDir := filepath.Join(root, "project")
	agentDir := filepath.Join(root, "agent")
	for _, path := range []string{projectDir, agentDir} {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	id := "88888888-8888-7888-8888-888888888888"
	filePath := filepath.Join(sessionsDir, "project", "session.jsonl")
	now := time.Date(2026, 12, 24, 4, 0, 0, 0, time.UTC)
	lines := []string{
		sessionTestLine("session", map[string]any{
			"version": 3, "id": id, "timestamp": now.Format(time.RFC3339Nano), "cwd": projectDir,
		}),
	}
	for i := 0; i < 5; i++ {
		userID := fmt.Sprintf("u%d", i+1)
		assistantID := fmt.Sprintf("a%d", i+1)
		lines = append(lines,
			sessionTestMessageLine(userID, id, "user", fmt.Sprintf("question %d", i+1), now.Add(time.Duration(i*2)*time.Second), "", "", nil),
			sessionTestMessageLine(assistantID, userID, "assistant", fmt.Sprintf("answer %d", i+1), now.Add(time.Duration(i*2+1)*time.Second), "model-a", "test", nil),
		)
	}
	writeTestSessionLines(t, filePath, lines...)
	store, err := session.NewStore(session.StoreOptions{SessionsDir: sessionsDir})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer store.Close()
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	server := &Server{config: config.NewStore(agentDir), sessions: store}

	req := httptest.NewRequest(http.MethodGet, "/api/sessions/detail?id="+url.QueryEscape(id)+"&limit=2&before=missing-cursor", nil)
	rec := httptest.NewRecorder()
	server.handleSessionDetail(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown before status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if message, _ := payload["error"].(string); !strings.Contains(message, "before cursor not found") {
		t.Fatalf("error = %q, want before cursor message", message)
	}
}

func TestSessionActionMoveAndAssignProjectPersist(t *testing.T) {
	root := testTempDir(t)
	sessionsDir := filepath.Join(root, "sessions")
	alpha := filepath.Join(root, "alpha")
	gamma := filepath.Join(root, "gamma")
	delta := filepath.Join(root, "delta")
	for _, path := range []string{alpha, gamma, delta} {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	id := "55555555-5555-7555-8555-555555555555"
	now := time.Date(2026, 12, 24, 2, 0, 0, 0, time.UTC)
	filePath := filepath.Join(sessionsDir, "alpha", "session.jsonl")
	writeTestSessionLines(t, filePath,
		sessionTestLine("session", map[string]any{
			"version": 3, "id": id, "timestamp": now.Format(time.RFC3339Nano), "cwd": alpha,
		}),
		sessionTestMessageLine("u1", id, "user", "hi", now.Add(time.Second), "", "", nil),
	)

	opts := session.StoreOptions{SessionsDir: sessionsDir}
	store, err := session.NewStore(opts)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	server := &Server{sessions: store}

	for _, testCase := range []struct {
		action      string
		projectPath string
	}{
		{action: "move_to_project", projectPath: gamma},
		{action: "assign_project", projectPath: delta},
	} {
		body, err := json.Marshal(map[string]any{
			"action":      testCase.action,
			"sessionId":   id,
			"projectPath": testCase.projectPath,
		})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/sessions/action", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		server.handleSessionAction(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status=%d body=%s", testCase.action, rec.Code, rec.Body.String())
		}
		var payload struct {
			OK      bool            `json:"ok"`
			Action  string          `json:"action"`
			Session session.Session `json:"session"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("decode %s response: %v", testCase.action, err)
		}
		if !payload.OK || payload.Action != testCase.action {
			t.Fatalf("%s response = %#v", testCase.action, payload)
		}
		if payload.Session.ProjectPath != testCase.projectPath || payload.Session.Cwd != testCase.projectPath {
			t.Fatalf("%s session = %#v, want projectPath and cwd %q",
				testCase.action, payload.Session, testCase.projectPath)
		}
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := session.NewStore(opts)
	if err != nil {
		t.Fatalf("reopen NewStore: %v", err)
	}
	defer reopened.Close()
	persisted, ok := reopened.Session(id)
	if !ok {
		t.Fatal("session missing after reopen")
	}
	if persisted.ProjectPath != delta || persisted.Cwd != delta {
		t.Fatalf("persisted session projectPath=%q cwd=%q, want %q",
			persisted.ProjectPath, persisted.Cwd, delta)
	}
}

func findBridgeEvent(t *testing.T, events []ChatEvent, status string) map[string]any {
	t.Helper()
	for _, event := range events {
		var payload map[string]any
		if err := json.Unmarshal(event.Data, &payload); err != nil {
			t.Fatalf("decode chat event: %v", err)
		}
		if payload["type"] == "bridge_status" && payload["status"] == status {
			return payload
		}
	}
	t.Fatalf("bridge event %q not found", status)
	return nil
}

func writeTestSessionLines(t *testing.T, path string, lines ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	data := bytes.Buffer{}
	for _, line := range lines {
		data.WriteString(line)
		data.WriteByte('\n')
	}
	if err := os.WriteFile(path, data.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func sessionTestLine(lineType string, fields map[string]any) string {
	fields["type"] = lineType
	encoded, err := json.Marshal(fields)
	if err != nil {
		panic(err)
	}
	return string(encoded)
}

func sessionTestMessageLine(id, parent, role, content string, at time.Time, model, provider string, usage map[string]any) string {
	message := map[string]any{
		"role":      role,
		"content":   content,
		"timestamp": at.UnixMilli(),
	}
	if model != "" {
		message["model"] = model
	}
	if provider != "" {
		message["provider"] = provider
	}
	if usage != nil {
		message["usage"] = usage
	}
	return sessionTestLine("message", map[string]any{
		"id":        id,
		"parentId":  parent,
		"timestamp": at.Format(time.RFC3339Nano),
		"message":   message,
	})
}

func TestSessionActionDeleteRemovesSessionFile(t *testing.T) {
	root := testTempDir(t)
	sessionsDir := filepath.Join(root, "sessions")
	alpha := filepath.Join(root, "alpha")
	if err := os.MkdirAll(alpha, 0o755); err != nil {
		t.Fatal(err)
	}

	id := "66666666-6666-7666-8666-666666666666"
	now := time.Date(2026, 12, 24, 3, 0, 0, 0, time.UTC)
	filePath := filepath.Join(sessionsDir, "alpha", "session.jsonl")
	writeTestSessionLines(t, filePath,
		sessionTestLine("session", map[string]any{
			"version": 3, "id": id, "timestamp": now.Format(time.RFC3339Nano), "cwd": alpha,
		}),
		sessionTestMessageLine("u1", id, "user", "bye", now.Add(time.Second), "", "", nil),
	)

	opts := session.StoreOptions{SessionsDir: sessionsDir}
	store, err := session.NewStore(opts)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	server := &Server{sessions: store}

	doAction := func(sessionID string) *httptest.ResponseRecorder {
		body, err := json.Marshal(map[string]any{"action": "delete", "sessionId": sessionID})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/sessions/action", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		server.handleSessionAction(rec, req)
		return rec
	}

	rec := doAction(id)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload struct {
		OK     bool   `json:"ok"`
		Action string `json:"action"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode delete response: %v", err)
	}
	if !payload.OK || payload.Action != "delete" {
		t.Fatalf("delete response = %#v", payload)
	}
	if _, err := os.Stat(filePath); !os.IsNotExist(err) {
		t.Fatalf("session file still present after delete: %v", err)
	}
	if _, ok := store.Session(id); ok {
		t.Fatal("deleted session still resolvable")
	}

	if rec := doAction("77777777-7777-7777-7777-777777777777"); rec.Code != http.StatusNotFound {
		t.Fatalf("delete unknown session status=%d body=%s, want 404", rec.Code, rec.Body.String())
	}

	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	reopened, err := session.NewStore(opts)
	if err != nil {
		t.Fatalf("reopen NewStore: %v", err)
	}
	defer reopened.Close()
	if err := reopened.Refresh(context.Background()); err != nil {
		t.Fatalf("reopen Refresh: %v", err)
	}
	if _, ok := reopened.Session(id); ok {
		t.Fatal("deleted session resurrected after reopen")
	}
}
