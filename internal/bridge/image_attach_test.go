package bridge

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMessageImagesParsesFlatNestedAndURLBlocks(t *testing.T) {
	raw := json.RawMessage(`[
		{"type":"text","text":"hello"},
		{"type":"image","data":"AAAA","mimeType":"image/png"},
		{"type":"image","source":{"type":"base64","media_type":"image/jpeg","data":"BBBB"}},
		{"type":"image","source":{"type":"url","url":"https://example.test/pic.webp"}}
	]`)
	images := messageImages(raw)
	if len(images) != 3 {
		t.Fatalf("messageImages returned %d images, want 3: %#v", len(images), images)
	}
	if got := images[0]["url"]; got != "data:image/png;base64,AAAA" {
		t.Fatalf("flat image URL = %v", got)
	}
	if got := images[0]["name"]; got != "image-1.png" {
		t.Fatalf("flat image name = %v", got)
	}
	if got := images[1]["url"]; got != "data:image/jpeg;base64,BBBB" {
		t.Fatalf("nested image URL = %v", got)
	}
	if got := images[1]["name"]; got != "image-2.jpg" {
		t.Fatalf("nested image name = %v", got)
	}
	if got := images[2]["url"]; got != "https://example.test/pic.webp" {
		t.Fatalf("url image URL = %v", got)
	}
	if got := images[2]["mimeType"]; got != "image/webp" {
		t.Fatalf("url image mime = %v", got)
	}
}

func TestLoadSessionDetailIncludesUserImages(t *testing.T) {
	path := filepath.Join(testTempDir(t), "session.jsonl")
	lines := []string{
		`{"type":"session","id":"sess-images","cwd":"C:/tmp/project"}`,
		`{"type":"message","id":"u1","timestamp":"2026-12-24T10:00:00Z","message":{"role":"user","content":[{"type":"text","text":""},{"type":"image","data":"AAAA","mimeType":"image/png"}],"timestamp":1766560800000}}`,
		`{"type":"message","id":"a1","timestamp":"2026-12-24T10:00:01Z","message":{"role":"assistant","content":[{"type":"text","text":"看到了"}],"timestamp":1766560801000}}`,
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	detail, err := loadSessionDetail(path)
	if err != nil {
		t.Fatalf("loadSessionDetail: %v", err)
	}
	if len(detail.Turns) != 1 {
		t.Fatalf("turns = %d, want 1", len(detail.Turns))
	}
	turn := detail.Turns[0]
	if turn.User != "" {
		t.Fatalf("user text = %q, want empty", turn.User)
	}
	if len(turn.Images) != 1 {
		t.Fatalf("images = %#v, want one", turn.Images)
	}
	if got := turn.Images[0]["url"]; got != "data:image/png;base64,AAAA" {
		t.Fatalf("image url = %v", got)
	}
}

func TestHandleFileImageReadsLocalPNG(t *testing.T) {
	path := filepath.Join(testTempDir(t), "测试图片.png")
	png := mustDecodeBase64(t, "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==")
	if err := os.WriteFile(path, png, 0o644); err != nil {
		t.Fatal(err)
	}
	server := &Server{}
	body, _ := json.Marshal(map[string]string{"path": path})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/files/image", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	server.handleFileImage(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var response map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response["ok"] != true {
		t.Fatalf("response = %#v", response)
	}
	if got, _ := response["dataUrl"].(string); !strings.HasPrefix(got, "data:image/png;base64,") {
		t.Fatalf("dataUrl = %q", got)
	}
	if got := response["name"]; got != "测试图片.png" {
		t.Fatalf("name = %v", got)
	}
}

func TestHandleFileImageRejectsNonImageAndOversize(t *testing.T) {
	dir := testTempDir(t)
	textPath := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(textPath, []byte("not an image"), 0o644); err != nil {
		t.Fatal(err)
	}
	server := &Server{}
	request := func(body map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		encoded, _ := json.Marshal(body)
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/files/image", bytes.NewReader(encoded))
		req.Header.Set("Content-Type", "application/json")
		server.handleFileImage(rec, req)
		return rec
	}
	if rec := request(map[string]string{"path": textPath}); rec.Code != http.StatusBadRequest {
		t.Fatalf("non-image status = %d body=%s", rec.Code, rec.Body.String())
	}
	largePath := filepath.Join(dir, "huge.png")
	file, err := os.Create(largePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(maxImageAttachmentBytes + 1); err != nil {
		file.Close()
		t.Fatal(err)
	}
	file.Close()
	if rec := request(map[string]string{"path": largePath}); rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversize status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestChatSendAcceptsImagesWithoutMessage(t *testing.T) {
	server, client, _ := newChatQueueTestServer(t, false)
	body := `{"sessionId":"session-A","message":"","images":[{"type":"image","data":"AAAA","mimeType":"image/png"}]}`
	recCh := make(chan *httptest.ResponseRecorder, 1)
	req := httptest.NewRequest(http.MethodPost, "/api/chat/send", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	go func() {
		rec := httptest.NewRecorder()
		server.handleChatSend(rec, req)
		recCh <- rec
	}()

	var command map[string]any
	select {
	case command = <-client.sent:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for prompt command")
	}
	if command["type"] != "prompt" {
		t.Fatalf("command = %#v", command)
	}
	if message, _ := command["message"].(string); message != "" {
		t.Fatalf("prompt message = %q, want empty", message)
	}
	images, ok := command["images"].([]any)
	if !ok || len(images) != 1 {
		t.Fatalf("prompt images = %#v", command["images"])
	}
	respondToSentCommand(t, client, command, map[string]any{"disposition": "started"})

	select {
	case rec := <-recCh:
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("chat send handler did not finish")
	}
}

func TestChatSendRejectsEmptyMessageWithoutImages(t *testing.T) {
	server, client, _ := newChatQueueTestServer(t, false)
	rec := chatRequest(t, server.handleChatSend, `{"sessionId":"session-A","message":""}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	select {
	case command := <-client.sent:
		t.Fatalf("empty prompt reached pi: %#v", command)
	default:
	}
}

func TestQueuedImageOnlyMessagesReachPi(t *testing.T) {
	cases := []struct {
		name     string
		path     string
		handler  http.HandlerFunc
		wantType string
	}{
		{name: "followup", path: "/api/chat/followup", handler: nil, wantType: "prompt"},
		{name: "steer", path: "/api/chat/steer", handler: nil, wantType: "steer"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			server, client, _ := newChatQueueTestServer(t, true)
			handler := server.handleChatFollowUp
			if testCase.name == "steer" {
				handler = server.handleChatSteer
			}
			body := `{"sessionId":"session-A","message":"","images":[{"type":"image","data":"AAAA","mimeType":"image/png"}]}`
			recCh := make(chan *httptest.ResponseRecorder, 1)
			req := httptest.NewRequest(http.MethodPost, testCase.path, bytes.NewBufferString(body))
			req.Header.Set("Content-Type", "application/json")
			go func() {
				rec := httptest.NewRecorder()
				handler(rec, req)
				recCh <- rec
			}()
			var command map[string]any
			select {
			case command = <-client.sent:
			case <-time.After(2 * time.Second):
				t.Fatal("timed out waiting for command")
			}
			if command["type"] != testCase.wantType {
				t.Fatalf("command type = %v, want %v (%#v)", command["type"], testCase.wantType, command)
			}
			respondToSentCommand(t, client, command, map[string]any{"disposition": "queued"})
			select {
			case rec := <-recCh:
				if rec.Code != http.StatusOK {
					t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
				}
			case <-time.After(2 * time.Second):
				t.Fatal("handler did not finish")
			}
		})
	}
}

func mustDecodeBase64(t *testing.T, value string) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
