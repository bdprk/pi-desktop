package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/bdprk/pi-desktop/internal/pi"
)

func newChatQueueTestServer(t *testing.T, running bool) (*Server, *scriptedRPCClient, *chatSessionState) {
	t.Helper()
	root := testTempDir(t)
	manager := newChatManager(context.Background(), &Server{})
	client := newScriptedRPCClient()
	state := &chatSessionState{
		key:         "id:session-A",
		client:      client,
		sessionID:   "session-A",
		sessionPath: filepath.Join(root, "a.jsonl"),
		cwd:         root,
		running:     running,
		lastActive:  time.Now(),
	}
	manager.mu.Lock()
	manager.sessions[state.key] = state
	manager.focusedKey = state.key
	manager.mu.Unlock()
	go manager.consume(client, state, chatSessionInfo{
		SessionID:   state.sessionID,
		SessionPath: state.sessionPath,
		Cwd:         state.cwd,
	})
	t.Cleanup(manager.Close)
	return &Server{chat: manager}, client, state
}

func chatRequest(t *testing.T, handler http.HandlerFunc, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler(rec, req)
	return rec
}

func respondToSentCommand(t *testing.T, client *scriptedRPCClient, command map[string]any, data map[string]any) {
	t.Helper()
	id, _ := command["id"].(string)
	if id == "" {
		t.Fatalf("command has no id: %#v", command)
	}
	client.events <- pi.RPCEvent{
		Type:        "response",
		Command:     firstString(command["type"]),
		Success:     true,
		Disposition: rawString(data, "disposition"),
		Raw: map[string]any{
			"type":    "response",
			"id":      id,
			"command": command["type"],
			"success": true,
			"data":    data,
		},
	}
}

func firstString(value any) string {
	text, _ := value.(string)
	return text
}

func TestChatSendRequiresStreamingBehaviorWhileRunning(t *testing.T) {
	server, client, _ := newChatQueueTestServer(t, true)
	rec := chatRequest(t, server.handleChatSend, `{"sessionId":"session-A","message":"queue me"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status=%d, want 409; body=%s", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("streamingBehavior")) {
		t.Fatalf("body=%s, want streamingBehavior guidance", rec.Body.String())
	}
	select {
	case command := <-client.sent:
		t.Fatalf("running prompt without behavior reached pi: %#v", command)
	default:
	}
}

func TestChatSendRejectsInvalidStreamingBehavior(t *testing.T) {
	server, client, _ := newChatQueueTestServer(t, true)
	rec := chatRequest(t, server.handleChatSend, `{"sessionId":"session-A","message":"x","streamingBehavior":"follow_up"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	select {
	case command := <-client.sent:
		t.Fatalf("invalid behavior reached pi: %#v", command)
	default:
	}
}

func TestChatFollowUpSendsPromptWithFollowUpBehavior(t *testing.T) {
	server, client, _ := newChatQueueTestServer(t, true)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/chat/followup", bytes.NewBufferString(`{"sessionId":"session-A","message":"afterwards"}`))
	req.Header.Set("Content-Type", "application/json")
	done := make(chan struct{})
	go func() {
		server.handleChatFollowUp(rec, req)
		close(done)
	}()
	var command map[string]any
	select {
	case command = <-client.sent:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for followup command")
	}
	if command["type"] != "prompt" || command["streamingBehavior"] != "followUp" || command["message"] != "afterwards" {
		t.Fatalf("unexpected followup command: %#v", command)
	}
	respondToSentCommand(t, client, command, map[string]any{"disposition": "queued"})
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("followup handler did not finish")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, body=%s", rec.Code, rec.Body.String())
	}
}

func TestChatQueueClearReturnsBothQueues(t *testing.T) {
	server, client, _ := newChatQueueTestServer(t, true)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/chat/queue/clear", bytes.NewBufferString(`{"sessionId":"session-A"}`))
	req.Header.Set("Content-Type", "application/json")
	done := make(chan struct{})
	go func() {
		server.handleChatQueueClear(rec, req)
		close(done)
	}()
	var command map[string]any
	select {
	case command = <-client.sent:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for clear_queue command")
	}
	if command["type"] != "clear_queue" {
		t.Fatalf("unexpected clear command: %#v", command)
	}
	respondToSentCommand(t, client, command, map[string]any{
		"steering": []any{"steer one"},
		"followUp": []any{"follow one", "follow two"},
	})
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("queue clear handler did not finish")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{`"steer one"`, `"follow one"`, `"follow two"`} {
		if !bytes.Contains([]byte(body), []byte(want)) {
			t.Fatalf("body=%s, missing %s", body, want)
		}
	}
}

func TestFindSessionLockedMatchesTemporaryConversationKey(t *testing.T) {
	manager := newChatManager(context.Background(), &Server{})
	defer manager.Close()
	client := newScriptedRPCClient()
	state := &chatSessionState{
		key:        "new-id:conv-temp-1",
		client:     client,
		lastActive: time.Now(),
	}
	manager.mu.Lock()
	manager.sessions[state.key] = state
	manager.mu.Unlock()
	manager.mu.Lock()
	found := manager.findSessionLocked("CONV-TEMP-1", "")
	manager.mu.Unlock()
	if found != state {
		t.Fatalf("findSessionLocked(temp id) = %#v, want %#v", found, state)
	}
}

func TestChatSendSteerAndFollowUpPublishChatSubmission(t *testing.T) {
	for _, behavior := range []string{"steer", "followUp"} {
		t.Run(behavior, func(t *testing.T) {
			server, client, _ := newChatQueueTestServer(t, true)
			history, stream, cancel := server.chat.Attach(0, true)
			defer cancel()
			events := make(chan map[string]any, 16)
			go func() {
				for event := range stream {
					var decoded map[string]any
					if err := json.Unmarshal(event.Data, &decoded); err == nil {
						events <- decoded
					}
				}
			}()
			body, err := json.Marshal(map[string]any{
				"sessionId":         "session-A",
				"message":           "look at @D:/work/awesome-mygo and fix it",
				"submissionId":      "sub_123",
				"streamingBehavior": behavior,
				"images":            []map[string]any{{"type": "image", "data": "QUJD", "mimeType": "image/png"}},
			})
			if err != nil {
				t.Fatal(err)
			}
			rec := httptest.NewRecorder()
			done := make(chan struct{})
			go func() {
				server.handleChatSend(rec, httptest.NewRequest(http.MethodPost, "/api/chat/send", bytes.NewReader(body)))
				close(done)
			}()
			var command map[string]any
			select {
			case command = <-client.sent:
			case <-time.After(2 * time.Second):
				t.Fatal("timed out waiting for prompt command")
			}
			if command["type"] != "prompt" || command["streamingBehavior"] != behavior {
				t.Fatalf("unexpected command: %#v", command)
			}
			respondToSentCommand(t, client, command, map[string]any{"disposition": "queued"})
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Fatal("handleChatSend did not finish")
			}
			if rec.Code != http.StatusOK {
				t.Fatalf("status=%d, body=%s", rec.Code, rec.Body.String())
			}
			found := false
			for !found {
				var decoded map[string]any
				select {
				case decoded = <-events:
				case <-time.After(1500 * time.Millisecond):
					t.Fatalf("chat_submission event missing or incorrect; history=%#v", history)
				}
				if rawString(decoded, "type") != "chat_submission" {
					continue
				}
				if rawString(decoded, "submissionId") != "sub_123" ||
					rawString(decoded, "kind") != behavior ||
					rawString(decoded, "message") != "look at @D:/work/awesome-mygo and fix it" ||
					rawString(decoded, "sessionId") != "session-A" {
					continue
				}
				images, _ := decoded["images"].([]any)
				if len(images) != 1 {
					continue
				}
				found = true
			}
		})
	}
}

func TestChatQueueGetReturnsPiQueues(t *testing.T) {
	server, client, _ := newChatQueueTestServer(t, true)
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		server.handleChatQueueGet(rec, httptest.NewRequest(http.MethodGet, "/api/chat/queue?sessionId=session-A", nil))
		close(done)
	}()
	var command map[string]any
	select {
	case command = <-client.sent:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for get_queue command")
	}
	if command["type"] != "get_queue" {
		t.Fatalf("unexpected command: %#v", command)
	}
	respondToSentCommand(t, client, command, map[string]any{
		"steering": []any{"steer one"},
		"followUp": []any{"follow one"},
	})
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("handleChatQueueGet did not finish")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{`"steer one"`, `"follow one"`} {
		if !bytes.Contains([]byte(body), []byte(want)) {
			t.Fatalf("body=%s, missing %s", body, want)
		}
	}
}
