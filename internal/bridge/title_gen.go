package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/bdprk/pi-desktop/internal/config"
)

const (
	titleGenTimeout       = 8 * time.Second
	titleMaxRunes         = 16
	titleMaxModelAttempts = 3
)

var (
	titleGenMu         sync.Mutex
	titleGenState      = map[string]bool{}
	titleGenExplicitAt = map[string]time.Time{}
)

var (
	titleCodeFenceRe     = regexp.MustCompile("(?s)```.*?```")
	titleMarkdownLinkRe  = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	titleHTMLTagRe       = regexp.MustCompile(`<[^>\n]+>`)
	titleSentenceSplitRe = regexp.MustCompile(`[\n\r。！!？?；;，,]+`)
	titleBulletPrefixRe  = regexp.MustCompile(`^(?:[-*•>]+|\d+[.、)）])\s*`)
)

var titleFillerPhrases = map[string]bool{
	"你好": true, "您好": true, "你们好": true, "嗨": true, "喂": true,
	"hi": true, "hello": true, "hey": true,
	"好": true, "好的": true, "好吧": true, "行": true, "可以": true, "当然可以": true, "当然": true,
	"没问题": true, "是的": true, "对": true, "嗯": true, "嗯嗯": true, "哦": true, "收到": true,
	"ok": true, "okay": true, "sure": true, "yes": true,
	"谢谢": true, "谢谢你": true, "感谢": true, "不客气": true, "哈哈": true,
	"抱歉": true, "对不起": true, "不好意思": true, "很遗憾": true,
}

var titleBoilerplatePrefixes = []string{
	"有什么我可以帮", "有什么可以帮", "我能帮你什么", "我能为你做什么",
	"需要我做什么", "请问有什么需要", "请问需要什么",
}

// maybeGenerateTitle asynchronously generates a concise summary title for a session
// using an available OpenAI-compatible model (falling back to cleaned transcript
// text), persists it via RenameSession, and broadcasts bridge_status(title_updated).
func (s *Server) maybeGenerateTitle(sessionID, userText, assistantText string) {
	sessionID = strings.TrimSpace(sessionID)
	userText = strings.TrimSpace(userText)
	assistantText = strings.TrimSpace(assistantText)
	if sessionID == "" || (userText == "" && assistantText == "") {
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
		startedAt := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), titleGenTimeout)
		defer cancel()

		title := s.generateSessionTitle(ctx, userText, assistantText, sessionID, "")

		titleGenMu.Lock()
		explicitAt := titleGenExplicitAt[sessionID]
		titleGenMu.Unlock()
		if !explicitAt.IsZero() && !explicitAt.Before(startedAt) {
			return
		}
		_ = s.persistAndBroadcastTitle(ctx, sessionID, title)
	}()
}

// summarizeSessionTitle synchronously generates, persists and broadcasts a title
// within the caller's context deadline (the HTTP handler caps this at 8s).
func (s *Server) summarizeSessionTitle(ctx context.Context, sessionID, userText, assistantText string) string {
	titleGenMu.Lock()
	titleGenState[sessionID] = true
	titleGenExplicitAt[sessionID] = time.Now()
	titleGenMu.Unlock()

	title := s.generateSessionTitle(ctx, userText, assistantText, sessionID, "")
	_ = s.persistAndBroadcastTitle(ctx, sessionID, title)
	return title
}

func (s *Server) generateSessionTitle(ctx context.Context, userText, assistantText, sessionID, preferredModel string) string {
	prefProvider, prefModel := s.preferredTitleModel(sessionID, preferredModel)
	if title, ok := s.generateTitleViaModelPrefer(ctx, userText, assistantText, prefProvider, prefModel); ok && title != "" {
		return title
	}
	return fallbackSummaryTitle(userText, assistantText)
}

func (s *Server) preferredTitleModel(sessionID, preferredModel string) (string, string) {
	provider, modelID := "", ""
	if s != nil && s.sessions != nil && strings.TrimSpace(sessionID) != "" {
		if item, ok := s.sessions.Session(strings.TrimSpace(sessionID)); ok && strings.TrimSpace(item.FilePath) != "" {
			if detail, err := loadSessionDetail(item.FilePath); err == nil {
				provider, modelID = detail.Provider, detail.Model
			}
		}
	}
	if strings.TrimSpace(preferredModel) != "" {
		modelID = strings.TrimSpace(preferredModel)
	}
	if modelID == "" && s != nil && s.chat != nil {
		status := s.chat.Status()
		switch value := status.Model.(type) {
		case map[string]any:
			if id, ok := value["id"].(string); ok {
				modelID = strings.TrimSpace(id)
			}
			if p, ok := value["provider"].(string); ok {
				provider = strings.TrimSpace(p)
			}
		case string:
			raw := strings.TrimSpace(value)
			if p, id, found := strings.Cut(raw, "/"); found {
				if provider == "" {
					provider = strings.TrimSpace(p)
				}
				modelID = strings.TrimSpace(id)
			} else {
				modelID = raw
			}
		}
	}
	return provider, modelID
}

func (s *Server) persistAndBroadcastTitle(ctx context.Context, sessionID, title string) error {
	title = strings.TrimSpace(title)
	if sessionID == "" || title == "" || s == nil || s.sessions == nil {
		return nil
	}
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		err = s.sessions.RenameSession(sessionID, title)
		if err == nil || ctx.Err() != nil {
			break
		}
		s.refreshSessionsBounded(ctx, 800*time.Millisecond)
		if attempt < 2 {
			timer := time.NewTimer(200 * time.Millisecond)
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
			}
		}
	}
	if s.chat != nil {
		s.chat.publishBridge("title_updated", map[string]any{
			"sessionId": sessionID,
			"title":     title,
		})
	}
	if err != nil && s.logger != nil {
		s.logger.Debug("persist session summary title failed", "sessionId", sessionID, "error", err)
	}
	return err
}

func (s *Server) refreshSessionsBounded(ctx context.Context, maxWait time.Duration) {
	if s == nil || s.sessions == nil || ctx.Err() != nil {
		return
	}
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return
		}
		if maxWait > remaining {
			maxWait = remaining
		}
	}
	done := make(chan struct{})
	go func() {
		_ = s.sessions.Refresh(ctx)
		close(done)
	}()
	timer := time.NewTimer(maxWait)
	defer timer.Stop()
	select {
	case <-done:
	case <-ctx.Done():
	case <-timer.C:
	}
}

func (s *Server) generateTitleViaModel(ctx context.Context, userText, assistantText string) (string, bool) {
	return s.generateTitleViaModelPrefer(ctx, userText, assistantText, "", "")
}

func (s *Server) generateTitleViaModelPrefer(ctx context.Context, userText, assistantText, prefProvider, prefModel string) (string, bool) {
	if s == nil || s.config == nil {
		return "", false
	}
	ctx, cancel := context.WithTimeout(ctx, titleGenTimeout)
	defer cancel()
	if ctx.Err() != nil {
		return "", false
	}

	models, err := s.config.ListModels()
	if err != nil || len(models) == 0 {
		return "", false
	}
	doc, _ := s.config.LoadModels()
	candidates := orderTitleModels(models, prefProvider, prefModel)
	if len(candidates) == 0 {
		return "", false
	}

	u := truncateRunes(userText, 300)
	a := truncateRunes(assistantText, 300)
	prompt := "请用6到16个字为下面这段对话生成一个简洁的摘要标题。要求：直接输出标题本身，不要引号、不要句号、不要任何解释或前缀。\n\n"
	if u != "" {
		prompt += "用户：" + u + "\n"
	}
	if a != "" {
		prompt += "助手：" + a
	}

	client := &http.Client{Timeout: titleGenTimeout}
	attempts := 0
	for _, m := range candidates {
		if attempts >= titleMaxModelAttempts || ctx.Err() != nil {
			break
		}
		attempts++
		title, ok := requestModelTitle(ctx, client, doc, m, prompt)
		if ok && title != "" {
			return title, true
		}
	}
	return "", false
}

func orderTitleModels(models []config.ModelInfo, prefProvider, prefModel string) []config.ModelInfo {
	prefProvider = strings.TrimSpace(prefProvider)
	prefModel = strings.TrimSpace(prefModel)

	seen := make(map[string]bool, len(models))
	var preferred, fast, rest, reasoning []config.ModelInfo
	for _, m := range models {
		if !isOpenAICompatibleModel(m) {
			continue
		}
		key := m.Provider + "\x00" + m.ID
		if seen[key] {
			continue
		}
		seen[key] = true

		matchesPreferred := false
		if prefModel != "" && strings.EqualFold(strings.TrimSpace(m.ID), prefModel) {
			matchesPreferred = prefProvider == "" || strings.EqualFold(strings.TrimSpace(m.Provider), prefProvider)
		}
		if matchesPreferred {
			preferred = append(preferred, m)
			continue
		}
		if m.Reasoning {
			reasoning = append(reasoning, m)
			continue
		}
		lowerID := strings.ToLower(m.ID)
		if containsAnyString(lowerID, "mini", "flash", "free", "haiku", "lite") {
			fast = append(fast, m)
		} else {
			rest = append(rest, m)
		}
	}
	out := make([]config.ModelInfo, 0, len(preferred)+len(fast)+len(rest)+len(reasoning))
	out = append(out, preferred...)
	out = append(out, fast...)
	out = append(out, rest...)
	out = append(out, reasoning...)
	return out
}

func isOpenAICompatibleModel(m config.ModelInfo) bool {
	if strings.TrimSpace(m.BaseURL) == "" {
		return false
	}
	if t := strings.ToLower(strings.TrimSpace(m.Type)); t != "" && t != "chat" {
		return false
	}
	api := strings.ToLower(strings.TrimSpace(m.API))
	if api == "" {
		return true
	}
	if containsAnyString(api, "anthropic", "google", "gemini", "bedrock", "responses") {
		return false
	}
	return containsAnyString(api, "openai", "completions", "chat")
}

func containsAnyString(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func requestModelTitle(ctx context.Context, client *http.Client, doc *config.ModelsFile, m config.ModelInfo, prompt string) (string, bool) {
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

	base := strings.TrimRight(strings.TrimSpace(m.BaseURL), "/")
	endpoint := base + "/chat/completions"
	if strings.HasSuffix(base, "/chat/completions") {
		endpoint = base
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(reqBody))
	if err != nil {
		return "", false
	}
	req.Header.Set("Content-Type", "application/json")

	var prov *config.ProviderConfig
	if doc != nil {
		prov = doc.Providers[m.Provider]
	}
	if prov != nil {
		for k, v := range prov.Headers {
			if strings.TrimSpace(k) != "" {
				req.Header.Set(k, v)
			}
		}
		for _, mc := range prov.Models {
			if mc.ID == m.ID {
				for k, v := range mc.Headers {
					if strings.TrimSpace(k) != "" {
						req.Header.Set(k, v)
					}
				}
				break
			}
		}
		if prov.AuthHeader == nil || *prov.AuthHeader {
			if key := resolveProviderAPIKey(prov.APIKey, m.Provider); key != "" {
				req.Header.Set("Authorization", "Bearer "+key)
			}
		}
	} else if key := resolveProviderAPIKey("", m.Provider); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return "", false
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&parsed); err != nil || len(parsed.Choices) == 0 {
		return "", false
	}
	title := cleanGeneratedTitle(parsed.Choices[0].Message.Content)
	return title, title != ""
}

func resolveProviderAPIKey(rawKey, provider string) string {
	key := strings.TrimSpace(rawKey)
	if strings.HasPrefix(key, "${") && strings.HasSuffix(key, "}") {
		key = strings.TrimSpace(os.Getenv(key[2 : len(key)-1]))
	} else if strings.HasPrefix(key, "$") {
		key = strings.TrimSpace(os.Getenv(key[1:]))
	} else if key != "" && strings.ToUpper(key) == key && !strings.ContainsAny(key, " \t") {
		isEnvName := len(key) >= 3
		for i, r := range key {
			if r == '_' || r >= 'A' && r <= 'Z' || i > 0 && r >= '0' && r <= '9' {
				continue
			}
			isEnvName = false
			break
		}
		if isEnvName {
			if envVal := strings.TrimSpace(os.Getenv(key)); envVal != "" {
				key = envVal
			}
		}
	}
	if key != "" {
		return key
	}
	envName := strings.ToUpper(strings.NewReplacer("-", "_", ".", "_").Replace(strings.TrimSpace(provider))) + "_API_KEY"
	return strings.TrimSpace(os.Getenv(envName))
}

func truncateRunes(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	return string(r[:max])
}

func cleanGeneratedTitle(raw string) string {
	s := stripThinkBlocks(raw)
	s = strings.ReplaceAll(s, "```", "\n")
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			s = line
			break
		}
	}
	s = stripThinkBlocks(s)
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "`", "")
	for {
		trimmed := strings.TrimSpace(s)
		lower := strings.ToLower(trimmed)
		stripped := false
		for _, prefix := range []string{"标题：", "标题:", "标题是：", "标题是:", "摘要：", "摘要:", "title:", "title："} {
			if strings.HasPrefix(lower, strings.ToLower(prefix)) {
				s = strings.TrimSpace(trimmed[len(prefix):])
				stripped = true
				break
			}
		}
		if !stripped {
			s = trimmed
			break
		}
	}
	s = strings.Trim(s, "\"'“”‘’《》【】[]()（）「」『』#*_-—:：。.!！?？，,、；; \t")
	s = truncateTitleRunes(s, titleMaxRunes)
	return strings.TrimSpace(s)
}

func stripThinkBlocks(s string) string {
	for _, tag := range []string{"think", "thinking"} {
		openTag, closeTag := "<"+tag+">", "</"+tag+">"
		for {
			start := strings.Index(s, openTag)
			if start < 0 {
				break
			}
			endRel := strings.Index(s[start+len(openTag):], closeTag)
			if endRel < 0 {
				s = s[:start]
				break
			}
			end := start + len(openTag) + endRel + len(closeTag)
			s = s[:start] + "\n" + s[end:]
		}
	}
	return strings.TrimSpace(s)
}

func truncateTitleRunes(s string, maxRunes int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= maxRunes {
		return strings.TrimSpace(s)
	}
	cut := maxRunes
	isASCIIWordRune := func(ch rune) bool {
		return ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9'
	}
	if cut > 0 && cut < len(r) && isASCIIWordRune(r[cut-1]) && isASCIIWordRune(r[cut]) {
		for i := cut - 1; i >= cut-6 && i >= 0; i-- {
			if r[i] == ' ' || r[i] == '\t' {
				cut = i
				break
			}
		}
	}
	out := strings.Trim(string(r[:cut]), " \t\r\n\"'“”‘’《》【】[]()（）「」#*_-—、，,。.!！?？:：;；")
	if out == "" {
		out = strings.TrimSpace(string(r[:maxRunes]))
	}
	return out
}

func fallbackSummaryTitle(userText, assistantText string) string {
	assistantSegs := summarySegments(assistantText)
	userSegs := summarySegments(userText)

	passes := []func(string) bool{
		isSubstantiveSegment,
		func(seg string) bool { return containsLetter(seg) && len([]rune(seg)) >= 2 },
		func(seg string) bool { return seg != "" },
	}
	for _, keep := range passes {
		for _, group := range [][]string{assistantSegs, userSegs} {
			for _, seg := range group {
				if !keep(seg) {
					continue
				}
				if title := cleanGeneratedTitle(seg); title != "" {
					return title
				}
			}
		}
	}
	for _, raw := range []string{assistantText, userText} {
		if title := cleanGeneratedTitle(stripTranscriptMarkup(raw)); title != "" {
			return title
		}
	}
	return "对话摘要"
}

func summarySegments(text string) []string {
	cleaned := stripTranscriptMarkup(text)
	if cleaned == "" {
		return nil
	}
	rawParts := titleSentenceSplitRe.Split(cleaned, -1)
	segments := make([]string, 0, len(rawParts))
	for _, part := range rawParts {
		seg := cleanSegmentText(part)
		if seg != "" {
			segments = append(segments, seg)
		}
	}
	return segments
}

func stripTranscriptMarkup(text string) string {
	s := stripThinkBlocks(text)
	s = titleCodeFenceRe.ReplaceAllString(s, "\n")
	s = titleMarkdownLinkRe.ReplaceAllString(s, "$1")
	s = titleHTMLTagRe.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "__", "")
	s = strings.ReplaceAll(s, "`", "")
	return s
}

func cleanSegmentText(raw string) string {
	s := strings.TrimSpace(raw)
	s = titleBulletPrefixRe.ReplaceAllString(s, "")
	s = strings.Trim(s, "\"'“”‘’《》【】[]()（）「」『』#*_-—、，,。.!！?？:：;； \t")
	lower := strings.ToLower(s)
	for _, prefix := range []string{"标题：", "标题:", "摘要：", "摘要:"} {
		if strings.HasPrefix(lower, prefix) {
			s = strings.TrimSpace(s[len(prefix):])
			break
		}
	}
	return strings.TrimSpace(s)
}

func containsLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

func isSubstantiveSegment(seg string) bool {
	runes := []rune(seg)
	if len(runes) < 4 || !containsLetter(seg) {
		return false
	}
	lower := strings.ToLower(seg)
	if titleFillerPhrases[lower] {
		return false
	}
	for _, prefix := range titleBoilerplatePrefixes {
		if strings.HasPrefix(seg, prefix) {
			return false
		}
	}
	return true
}
