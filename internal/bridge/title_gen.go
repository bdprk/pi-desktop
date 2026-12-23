package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

var (
	titleGenMu    sync.Mutex
	titleGenState = map[string]bool{}
)

// maybeGenerateTitle asynchronously generates a concise summary title for a session
// using an available OpenAI-compatible model, persists it via RenameSession, and
// broadcasts a bridge_status(title_updated) SSE event to the frontend.
func (s *Server) maybeGenerateTitle(sessionID, userText, assistantText string) {
	sessionID = strings.TrimSpace(sessionID)
	userText = strings.TrimSpace(userText)
	assistantText = strings.TrimSpace(assistantText)
	if sessionID == "" || (len([]rune(userText)) < 4 && len([]rune(assistantText)) < 8) {
		return
	}

	titleGenMu.Lock()
	if titleGenState[sessionID] {
		titleGenMu.Unlock()
		return
	}
	titleGenState[sessionID] = true
	titleGenMu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		title, ok := s.generateTitleViaModel(ctx, userText, assistantText)
		if !ok || title == "" {
			return
		}
		if err := s.sessions.RenameSession(sessionID, title); err != nil {
			return
		}
		if s.chat != nil {
			s.chat.publishBridge("title_updated", map[string]any{
				"sessionId": sessionID,
				"title":     title,
			})
		}
	}()
}

func (s *Server) generateTitleViaModel(ctx context.Context, userText, assistantText string) (string, bool) {
	models, err := s.config.ListModels()
	if err != nil || len(models) == 0 {
		return "", false
	}

	// Prefer fast/free routes first, then any configured OpenAI-compatible model with BaseURL.
	chosen := -1
	for i, m := range models {
		if strings.TrimSpace(m.BaseURL) == "" {
			continue
		}
		lower := strings.ToLower(m.ID)
		if strings.Contains(lower, "free") || strings.Contains(lower, "flash") || strings.Contains(lower, "mini") {
			chosen = i
			break
		}
		if chosen == -1 {
			chosen = i
		}
	}
	if chosen == -1 {
		return "", false
	}
	m := models[chosen]

	u := truncateRunes(userText, 300)
	a := truncateRunes(assistantText, 300)
	prompt := "请用8到16个字为下面这段对话生成一个简洁的摘要标题。要求：直接输出标题本身，不要引号、不要句号、不要任何解释或前缀。\n\n用户：" + u
	if a != "" {
		prompt += "\n助手：" + a
	}

	reqBody, err := json.Marshal(map[string]any{
		"model":       m.ID,
		"max_tokens":  32,
		"temperature": 0.2,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	})
	if err != nil {
		return "", false
	}

	endpoint := strings.TrimRight(strings.TrimSpace(m.BaseURL), "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(reqBody))
	if err != nil {
		return "", false
	}
	req.Header.Set("Content-Type", "application/json")
	if doc, derr := s.config.LoadModels(); derr == nil && doc != nil {
		if prov, ok := doc.Providers[m.Provider]; ok {
			if key := strings.TrimSpace(prov.APIKey); key != "" {
				req.Header.Set("Authorization", "Bearer "+key)
			}
		}
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", false
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil || len(parsed.Choices) == 0 {
		return "", false
	}
	return cleanGeneratedTitle(parsed.Choices[0].Message.Content), true
}

func truncateRunes(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	return string(r[:max])
}

func cleanGeneratedTitle(raw string) string {
	s := strings.TrimSpace(raw)
	if idx := strings.IndexByte(s, '\n'); idx >= 0 {
		s = strings.TrimSpace(s[:idx])
	}
	s = strings.Trim(s, "\"'“”‘’《》【】[]()（）:：。.!！?？ ")
	r := []rune(s)
	if len(r) > 28 {
		s = string(r[:28])
	}
	return strings.TrimSpace(s)
}
