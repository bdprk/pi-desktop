package bridge

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestChatSteerAbortRequireExplicitSession(t *testing.T) {
	root := testTempDir(t)
	manager := newChatManager(context.Background(), &Server{})
	defer manager.Close()
	client := newScriptedRPCClient()
	state := &chatSessionState{
		key:         "id:session-A",
		client:      client,
		sessionID:   "session-A",
		sessionPath: filepath.Join(root, "a.jsonl"),
		cwd:         root,
		running:     true,
		lastActive:  time.Now(),
	}
	manager.mu.Lock()
	manager.sessions[state.key] = state
	manager.focusedKey = state.key
	manager.mu.Unlock()
	server := &Server{chat: manager}

	post := func(path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		switch path {
		case "/api/chat/steer":
			server.handleChatSteer(rec, req)
		case "/api/chat/abort":
			server.handleChatAbort(rec, req)
		default:
			t.Fatalf("unexpected path %s", path)
		}
		return rec
	}

	cases := []struct {
		name      string
		path      string
		body      string
		wantError string
	}{
		{name: "steer without session", path: "/api/chat/steer", body: `{"message":"unqualified"}`, wantError: "sessionId or sessionPath is required"},
		{name: "steer blank session", path: "/api/chat/steer", body: `{"sessionId":"  ","message":"unqualified"}`, wantError: "sessionId or sessionPath is required"},
		{name: "abort empty object", path: "/api/chat/abort", body: `{}`, wantError: "sessionId or sessionPath is required"},
		{name: "abort blank session path", path: "/api/chat/abort", body: `{"sessionPath":" "}`, wantError: "sessionId or sessionPath is required"},
		{name: "abort malformed json", path: "/api/chat/abort", body: `{bad`, wantError: "invalid JSON body"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			rec := post(testCase.path, testCase.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status=%d, want 400; body=%s", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), testCase.wantError) {
				t.Fatalf("body=%s, want error containing %q", rec.Body.String(), testCase.wantError)
			}
		})
	}

	select {
	case command := <-client.sent:
		t.Fatalf("unqualified request reached focused session with command %#v", command)
	default:
	}
}
