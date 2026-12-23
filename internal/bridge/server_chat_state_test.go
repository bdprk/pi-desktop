package bridge

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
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
	repo := t.TempDir()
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
	manager.mu.Lock()
	manager.client = client
	manager.sessionID = info.SessionID
	manager.sessionPath = info.SessionPath
	manager.cwd = info.Cwd
	manager.sessionKey = sessionKeyFor(info)
	manager.mu.Unlock()
	go manager.consume(client, info)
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
	manager.mu.Lock()
	manager.client = current
	manager.sessionKey = "current"
	manager.mu.Unlock()
	go manager.consume(stale, chatSessionInfo{Cwd: t.TempDir()})
	defer manager.Close()

	stale.events <- pi.RPCEvent{Type: "agent_start", Raw: map[string]any{"type": "agent_start"}}
	stale.events <- pi.RPCEvent{Type: "agent_settled", Raw: map[string]any{"type": "agent_settled"}}
	if err := stale.Close(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		manager.mu.Lock()
		client := manager.client
		running := manager.running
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
