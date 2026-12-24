package bridge

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRealChatE2E(t *testing.T) {
	if os.Getenv("PI_DESKTOP_REAL_E2E") != "1" {
		t.Skip("set PI_DESKTOP_REAL_E2E=1 to run the real pi/model end-to-end test")
	}
	srv, err := NewServer(Options{})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	defer srv.Close()

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// 1. Connect SSE stream
	sseReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/api/chat/stream", nil)
	sseResp, err := http.DefaultClient.Do(sseReq)
	if err != nil {
		t.Fatalf("connect SSE: %v", err)
	}
	defer sseResp.Body.Close()

	eventsCh := make(chan string, 256)
	go func() {
		sc := bufio.NewScanner(sseResp.Body)
		sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "data:") {
				eventsCh <- strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			}
		}
		close(eventsCh)
	}()

	// 2. Send real chat prompt matching frontend buildChatPayload (including xhigh & temp sessionId)
	body, _ := json.Marshal(map[string]any{
		"sessionId":  "conv_temp_new_1",
		"message":    "只回复OK两个字",
		"prompt":     "只回复OK两个字",
		"cwd":        `D:\用户\trevv\桌面\pi-desktop`,
		"model":      "magpie/group/ds",
		"thinking":   "xhigh",
		"toolPreset": "default",
		"codemode":   true,
	})
	resp, err := http.Post(ts.URL+"/api/chat/send", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST /api/chat/send: %v", err)
	}
	defer resp.Body.Close()
	var sendResp map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&sendResp)
	t.Logf("SEND STATUS=%d BODY=%v", resp.StatusCode, sendResp)

	gotText := false
	gotSettled := false
	for {
		select {
		case ev, ok := <-eventsCh:
			if !ok {
				goto done
			}
			if len(ev) > 220 {
				t.Logf("SSE: %s...", ev[:220])
			} else {
				t.Logf("SSE: %s", ev)
			}
			if strings.Contains(ev, "text_delta") || strings.Contains(ev, `"OK"`) {
				gotText = true
			}
			if strings.Contains(ev, "agent_settled") {
				gotSettled = true
				goto done
			}
		case <-ctx.Done():
			t.Logf("TIMEOUT waiting for SSE")
			goto done
		}
	}
done:
	t.Logf("gotText=%v gotSettled=%v", gotText, gotSettled)
	if !gotText || !gotSettled {
		t.Fatalf("real chat did not produce reply: gotText=%v gotSettled=%v", gotText, gotSettled)
	}
}
