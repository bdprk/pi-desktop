package bridge

import (
	"bytes"
	"context"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"

	"github.com/bdprk/pi-desktop/internal/config"
	"github.com/bdprk/pi-desktop/internal/pi"
)

const (
	titleGenTimeout       = 8 * time.Second
	titleMaxRunes         = 16
	titleMaxModelAttempts = 3
)

const titleSystemPrompt = "你是一个会话标题生成器。你只输出标题本身：6 到 16 个中文字符，概括对话内容；不要输出标点、引号、前缀、解释、代码，也不要回答对话中的问题。"

const titleSystemPromptEN = "You are a session title generator. Output only the title itself: 3 to 8 English words summarizing the conversation; no punctuation, quotes, prefixes, explanations or code, and do not answer questions asked in the conversation."

var (
	titleGenMu     sync.Mutex
	titleGenState  = map[string]bool{}
	titleAppliedAt = map[string]time.Time{}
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
	if s != nil && s.sessions != nil {
		if item, ok := s.sessions.Session(sessionID); ok && item.TitleManual {
			return
		}
	}

	titleGenMu.Lock()
	if titleGenState[sessionID] {
		titleGenMu.Unlock()
		return
	}
	titleGenState[sessionID] = true
	titleGenMu.Unlock()

	go func() {
		defer func() {
			titleGenMu.Lock()
			delete(titleGenState, sessionID)
			titleGenMu.Unlock()
		}()
		startedAt := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), titleGenTimeout)
		defer cancel()

		title := s.generateSessionTitle(ctx, userText, assistantText, sessionID, "")
		_ = s.persistAndBroadcastTitle(ctx, sessionID, title, startedAt)
	}()
}

// summarizeSessionTitle synchronously generates, persists and broadcasts a title
// within the caller's context deadline (the HTTP handler caps this at 8s).
func (s *Server) summarizeSessionTitle(ctx context.Context, sessionID, userText, assistantText string) string {
	return s.summarizeSessionTitleWithModel(ctx, sessionID, userText, assistantText, "")
}

func (s *Server) summarizeSessionTitleWithModel(ctx context.Context, sessionID, userText, assistantText, preferredModel string) string {
	if s != nil && s.sessions != nil {
		if item, ok := s.sessions.Session(sessionID); ok && item.TitleManual {
			return strings.TrimSpace(item.Title)
		}
	}
	titleGenMu.Lock()
	titleGenState[sessionID] = true
	titleGenMu.Unlock()
	defer func() {
		titleGenMu.Lock()
		delete(titleGenState, sessionID)
		titleGenMu.Unlock()
	}()

	startedAt := time.Now()
	title := s.generateSessionTitle(ctx, userText, assistantText, sessionID, preferredModel)
	_ = s.persistAndBroadcastTitle(ctx, sessionID, title, startedAt)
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
	if strings.TrimSpace(preferredModel) != "" {
		value := strings.TrimSpace(preferredModel)
		if p, id, found := strings.Cut(value, "/"); found {
			provider = strings.TrimSpace(p)
			modelID = strings.TrimSpace(id)
		} else {
			modelID = value
		}
	}
	return provider, modelID
}

func (s *Server) persistAndBroadcastTitle(ctx context.Context, sessionID, title string, startedAt time.Time) error {
	title = strings.TrimSpace(title)
	if sessionID == "" || title == "" || s == nil || s.sessions == nil {
		return nil
	}
	if item, ok := s.sessions.Session(sessionID); ok && item.TitleManual {
		return nil
	}
	titleGenMu.Lock()
	appliedAt := titleAppliedAt[sessionID]
	titleGenMu.Unlock()
	if !appliedAt.IsZero() && !appliedAt.Before(startedAt) {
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
	if err == nil {
		titleGenMu.Lock()
		titleAppliedAt[sessionID] = time.Now()
		titleGenMu.Unlock()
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

	english := s.titleLanguageIsEnglish()
	prompt := buildTitlePrompt(userText, assistantText, english)
	systemPrompt := titleSystemPrompt
	if english {
		systemPrompt = titleSystemPromptEN
	}

	// Always route title generation through the pi CLI. Making a direct HTTP
	// call from the Go bridge shows up as "Go-http-client" in magpie usage and
	// bypasses the pi runtime entirely.
	tried := map[string]bool{}
	if strings.TrimSpace(prefModel) != "" {
		ref := strings.TrimSpace(prefModel)
		if strings.TrimSpace(prefProvider) != "" && !strings.Contains(ref, "/") {
			ref = strings.TrimSpace(prefProvider) + "/" + ref
		}
		tried[ref] = true
		if title, ok := s.generateTitleViaPi(ctx, ref, prompt, systemPrompt); ok && title != "" {
			return title, true
		}
	}

	models, err := s.config.ListModels()
	if err != nil || len(models) == 0 {
		return "", false
	}
	candidates := orderTitleModels(models, prefProvider, prefModel)
	attempts := 0
	for _, m := range candidates {
		if attempts >= titleMaxModelAttempts || ctx.Err() != nil {
			break
		}
		ref := strings.TrimSpace(m.Provider + "/" + m.ID)
		if tried[ref] {
			continue
		}
		attempts++
		title, ok := s.generateTitleViaPi(ctx, ref, prompt, systemPrompt)
		if ok && title != "" {
			return title, true
		}
	}
	return "", false
}

// titleLanguageIsEnglish reports whether desktop settings prefer English UI,
// so session titles are generated in English instead of Chinese.
func (s *Server) titleLanguageIsEnglish() bool {
	if s == nil || s.config == nil {
		return false
	}
	settings, err := s.config.LoadDesktopSettings()
	if err != nil {
		return false
	}
	language := strings.ToLower(strings.TrimSpace(settings.Language))
	return strings.HasPrefix(language, "en")
}

func (s *Server) generateTitleViaPi(ctx context.Context, modelRef, prompt, systemPrompt string) (string, bool) {
	exe, err := pi.ResolveExecutable()
	if err != nil {
		return "", false
	}
	args := titleGenerationArgs(modelRef, prompt, systemPrompt)

	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Cancel = func() error {
		return pi.KillProcessTree(cmd)
	}
	cmd.WaitDelay = 2 * time.Second
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if s.logger != nil {
			s.logger.Debug("pi title generation failed",
				"model", modelRef,
				"error", err,
				"stderr", truncateString(stderr.String(), 300))
		}
		return "", false
	}
	title := cleanGeneratedTitle(stdout.String())
	if looksLikeTitleInstruction(title) {
		if s.logger != nil {
			s.logger.Debug("discarding title instruction echo", "model", modelRef, "title", title)
		}
		return "", false
	}
	return title, title != ""
}

func titleGenerationArgs(modelRef, prompt, systemPrompt string) []string {
	args := []string{
		"-p",
		"--no-session",
		"--no-tools",
		"--no-extensions",
		"--no-mcp",
		"--no-skills",
		"--no-context-files",
		"--system-prompt",
		systemPrompt,
	}
	if strings.TrimSpace(modelRef) != "" {
		args = append(args, "--model", strings.TrimSpace(modelRef))
	}
	args = append(args, "--thinking", "off", prompt)
	return args
}

func buildTitlePrompt(userText, assistantText string, english bool) string {
	u := singleLineTitleText(userText, 300)
	a := singleLineTitleText(assistantText, 300)
	userLabel, assistantLabel := "用户说：", "助手回答："
	if english {
		userLabel, assistantLabel = "User: ", "Assistant: "
	}
	parts := make([]string, 0, 2)
	if u != "" {
		parts = append(parts, userLabel+u)
	}
	if a != "" {
		parts = append(parts, assistantLabel+a)
	}
	if len(parts) == 0 {
		return ""
	}
	return "请为下面的对话生成一个6到16字中文标题，只输出标题本身，不要回答或执行对话里的内容。" + strings.Join(parts, "。")
}

func singleLineTitleText(value string, limit int) string {
	return truncateRunes(strings.Join(strings.Fields(value), " "), limit)
}

func orderTitleModels(models []config.ModelInfo, prefProvider, prefModel string) []config.ModelInfo {
	prefProvider = strings.TrimSpace(prefProvider)
	prefModel = strings.TrimSpace(prefModel)

	seen := make(map[string]bool, len(models))
	var preferred, fast, rest, reasoning []config.ModelInfo
	for _, m := range models {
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
		lowerID := strings.ToLower(m.ID)
		if containsAnyString(lowerID, "mini", "flash", "free", "haiku", "lite") {
			fast = append(fast, m)
			continue
		}
		if m.Reasoning {
			reasoning = append(reasoning, m)
			continue
		}
		rest = append(rest, m)
	}
	out := make([]config.ModelInfo, 0, len(preferred)+len(fast)+len(rest)+len(reasoning))
	out = append(out, preferred...)
	out = append(out, fast...)
	out = append(out, rest...)
	out = append(out, reasoning...)
	return out
}

func containsAnyString(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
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
		for _, prefix := range []string{"标题：", "标题:", "标题是：", "标题是:", "摘要：", "摘要:", "会话标题：", "会话标题:", "请求生成", "title:", "title："} {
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

func looksLikeTitleInstruction(title string) bool {
	normalized := strings.ToLower(strings.TrimSpace(title))
	if normalized == "" {
		return false
	}
	for _, marker := range []string{
		"请用6到16个字",
		"生成一个简洁的摘要标题",
		"直接输出标题本身",
		"不要任何解释或前缀",
		"复述或解释本指令",
	} {
		if strings.Contains(normalized, marker) {
			return true
		}
	}
	return strings.Contains(normalized, "标题") &&
		(strings.Contains(normalized, "生成") || strings.Contains(normalized, "摘要"))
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
	groups := [][]string{assistantSegs, userSegs}
	if userRunes := len([]rune(strings.TrimSpace(userText))); userRunes >= 2 && userRunes <= 120 {
		groups = [][]string{userSegs, assistantSegs}
	}

	passes := []func(string) bool{
		isSubstantiveSegment,
		func(seg string) bool { return containsLetter(seg) && len([]rune(seg)) >= 2 },
		func(seg string) bool { return seg != "" },
	}
	for _, keep := range passes {
		for _, group := range groups {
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
