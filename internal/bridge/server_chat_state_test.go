package bridge

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bdprk/pi-desktop/internal/pi"
)

type scriptedRPCClient struct {
	events    chan pi.RPCEvent
	sent      chan map[string]any
	closeOnce sync.Once
}

func newScriptedRPCClient() *scriptedRPCClient {
	return &scriptedRPCClient{
		events: make(chan pi.RPCEvent, 64),
		sent:   make(chan map[string]any, 16),
	}
}

func (c *scriptedRPCClient) SendCommand(payload any) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		return err
	}
	c.sent <- decoded
	return nil
}

func (c *scriptedRPCClient) Events() <-chan pi.RPCEvent {
	return c.events
}

func (c *scriptedRPCClient) Close() error {
	c.closeOnce.Do(func() { close(c.events) })
	return nil
}

func TestChatLifecycleWaitsForAgentSettledAndPublishesWorkspaceDiff(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	repo := testTempDir(t)
	runTestGit(t, repo, "init")
	runTestGit(t, repo, "config", "user.email", "bridge-test@example.invalid")
	runTestGit(t, repo, "config", "user.name", "Bridge Test")
	runTestGit(t, repo, "config", "core.autocrlf", "false")
	runTestGit(t, repo, "config", "commit.gpgsign", "false")
	if err := os.WriteFile(filepath.Join(repo, "app.txt"), []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, repo, "add", "app.txt")
	runTestGit(t, repo, "commit", "-m", "initial")
	if err := os.WriteFile(filepath.Join(repo, "app.txt"), []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	manager := newChatManager(context.Background(), &Server{})
	client := newScriptedRPCClient()
	info := chatSessionInfo{SessionID: "session-1", SessionPath: filepath.Join(repo, "session.jsonl"), Cwd: repo}
	state := &chatSessionState{
		key:         sessionKeyFor(info),
		client:      client,
		sessionID:   info.SessionID,
		sessionPath: info.SessionPath,
		cwd:         info.Cwd,
		lastActive:  time.Now(),
	}
	manager.mu.Lock()
	manager.sessions[state.key] = state
	manager.focusedKey = state.key
	manager.mu.Unlock()
	go manager.consume(client, state, info)
	defer manager.Close()

	_, events, cancel := manager.Attach(0, true)
	defer cancel()

	commandErr := make(chan error, 1)
	go func() {
		_, err := manager.Command(
			client,
			map[string]any{"type": "prompt", "message": "change the file"},
			2*time.Second,
		)
		commandErr <- err
	}()
	var command map[string]any
	select {
	case command = <-client.sent:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for prompt command")
	}
	commandID, _ := command["id"].(string)
	if commandID == "" || command["type"] != "prompt" {
		t.Fatalf("unexpected command payload: %#v", command)
	}
	client.events <- pi.RPCEvent{
		Type:        "response",
		Command:     "prompt",
		Success:     true,
		Disposition: "started",
		Raw: map[string]any{
			"type":    "response",
			"id":      commandID,
			"command": "prompt",
			"success": true,
			"data":    map[string]any{"disposition": "started"},
		},
	}
	waitForChatEvent(t, events, "response")
	if err := <-commandErr; err != nil {
		t.Fatalf("prompt command: %v", err)
	}
	if !manager.Running() {
		t.Fatal("accepted prompt did not mark the session running")
	}

	client.events <- pi.RPCEvent{Type: "agent_start", Raw: map[string]any{"type": "agent_start"}}
	waitForChatEvent(t, events, "agent_start")
	client.events <- pi.RPCEvent{Type: "agent_end", Raw: map[string]any{"type": "agent_end"}}
	waitForChatEvent(t, events, "agent_end")
	if !manager.Running() {
		t.Fatal("agent_end cleared running before agent_settled")
	}

	client.events <- pi.RPCEvent{
		Type:    "response",
		Command: "abort",
		Success: true,
		Raw: map[string]any{
			"type":    "response",
			"id":      "abort-1",
			"command": "abort",
			"success": true,
		},
	}
	waitForChatEvent(t, events, "response")
	if !manager.Running() {
		t.Fatal("abort response cleared running before agent_settled")
	}

	client.events <- pi.RPCEvent{
		Type: "agent_settled",
		Raw:  map[string]any{"type": "agent_settled", "aborted": true},
	}
	waitForChatEvent(t, events, "agent_settled")
	if manager.Running() {
		t.Fatal("agent_settled did not clear running")
	}

	diffPayload := waitForChatEvent(t, events, "workspace_diff")
	if diffPayload["status"] != "ready" {
		t.Fatalf("workspace_diff status = %v, payload=%v", diffPayload["status"], diffPayload)
	}
	if diffPayload["filesChanged"] != float64(1) ||
		diffPayload["additions"] != float64(1) ||
		diffPayload["deletions"] != float64(1) ||
		diffPayload["summary"] != "1 files changed +1 -1" {
		t.Fatalf("workspace_diff payload = %v", diffPayload)
	}
}

func TestStaleClientEventsDoNotAffectCurrentSession(t *testing.T) {
	manager := newChatManager(context.Background(), &Server{})
	current := newScriptedRPCClient()
	stale := newScriptedRPCClient()
	currentState := &chatSessionState{key: "current", client: current, lastActive: time.Now()}
	manager.mu.Lock()
	manager.sessions[currentState.key] = currentState
	manager.focusedKey = currentState.key
	manager.mu.Unlock()
	go manager.consume(stale, &chatSessionState{key: "stale", client: stale}, chatSessionInfo{Cwd: testTempDir(t)})
	defer manager.Close()

	stale.events <- pi.RPCEvent{Type: "agent_start", Raw: map[string]any{"type": "agent_start"}}
	stale.events <- pi.RPCEvent{Type: "agent_settled", Raw: map[string]any{"type": "agent_settled"}}
	if err := stale.Close(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		manager.mu.Lock()
		session := manager.sessions["current"]
		client := piRPCClient(nil)
		running := false
		if session != nil {
			client = session.client
			running = session.running
		}
		manager.mu.Unlock()
		if client == current {
			if running {
				t.Fatal("stale client marked the current session running")
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("stale client replaced the current client")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestChatManagerKeepsIndependentPiProcessPerSession(t *testing.T) {
	root := testTempDir(t)
	projectDir := filepath.Join(root, "project")
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	makeSession := func(id string) string {
		path := filepath.Join(root, id+".jsonl")
		writeTestSessionLines(t, path, sessionTestLine("session", map[string]any{
			"version": 3,
			"id":      id,
			"cwd":     projectDir,
		}))
		return path
	}
	firstPath := makeSession("session-one")
	secondPath := makeSession("session-two")

	manager := newChatManager(context.Background(), &Server{})
	defer manager.Close()
	var clients []*scriptedRPCClient
	manager.startRPC = func(_ context.Context, opts pi.LaunchOptions) (piRPCClient, error) {
		client := newScriptedRPCClient()
		clients = append(clients, client)
		go func() {
			command := <-client.sent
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
						"sessionId":   strings.TrimSuffix(filepath.Base(opts.SessionPath), ".jsonl"),
						"sessionFile": opts.SessionPath,
					},
				},
			}
		}()
		return client, nil
	}

	firstReq := ChatRequest{SessionPath: firstPath}
	firstClient, firstInfo, err := manager.Ensure(firstReq)
	if err != nil {
		t.Fatalf("Ensure first: %v", err)
	}
	secondReq := ChatRequest{SessionPath: secondPath}
	secondClient, secondInfo, err := manager.Ensure(secondReq)
	if err != nil {
		t.Fatalf("Ensure second: %v", err)
	}
	if firstClient == secondClient || len(clients) != 2 {
		t.Fatalf("expected two independent pi clients, got %d", len(clients))
	}
	if firstInfo.SessionID != "session-one" || secondInfo.SessionID != "session-two" {
		t.Fatalf("unexpected session ids: first=%q second=%q", firstInfo.SessionID, secondInfo.SessionID)
	}
	if got, _, err := manager.ClientFor(firstReq); err != nil || got != firstClient {
		t.Fatalf("ClientFor(first) = %p, %v; want %p", got, err, firstClient)
	}
	if got, _, err := manager.ClientFor(secondReq); err != nil || got != secondClient {
		t.Fatalf("ClientFor(second) = %p, %v; want %p", got, err, secondClient)
	}
	manager.mu.Lock()
	sessionCount := len(manager.sessions)
	manager.mu.Unlock()
	if sessionCount != 2 {
		t.Fatalf("active pi sessions = %d, want 2", sessionCount)
	}
}

func waitForChatEvent(t *testing.T, events <-chan ChatEvent, eventType string) map[string]any {
	t.Helper()
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	for {
		select {
		case event := <-events:
			var payload map[string]any
			if err := json.Unmarshal(event.Data, &payload); err != nil {
				t.Fatalf("decode chat event: %v; data=%s", err, event.Data)
			}
			if payload["type"] == eventType {
				return payload
			}
		case <-timer.C:
			t.Fatalf("timed out waiting for chat event %q", eventType)
		}
	}
}
