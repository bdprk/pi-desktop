// Package session indexes Pi session files for the desktop client.
//
// The scanner is append-only and incremental: each JSONL file keeps a byte
// offset for the last complete line that was parsed, so subsequent scans only
// read newly appended data. Parsed metadata is cached in a small sidecar file
// next to the sessions so the UI can render the previous snapshot immediately
// at startup while a background scan refreshes it.
package session

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/bdprk/pi-desktop/internal/config"
)

const (
	stateVersion      = 1
	defaultScanPeriod = 2 * time.Second
	maxTitleRunes     = 80
	maxFirstMessage   = 4096
)

var (
	// ErrSessionNotFound is returned when a session ID is not present in the index.
	ErrSessionNotFound = errors.New("session not found")
	// ErrProjectNotFound is returned when a project path is not present in the index.
	ErrProjectNotFound = errors.New("project not found")
)

// TokenUsage is the aggregated model usage of one or more Pi entries.
// CacheHitRate is intentionally not stored: it is derived from the three input
// categories exactly like Pi's own footer does.
type TokenUsage struct {
	InputTokens      int64 `json:"inputTokens"`
	OutputTokens     int64 `json:"outputTokens"`
	CacheReadTokens  int64 `json:"cacheReadTokens"`
	CacheWriteTokens int64 `json:"cacheWriteTokens"`
	TotalTokens      int64 `json:"totalTokens"`
}

// Add returns the arithmetic sum of two usage records.
func (u TokenUsage) Add(other TokenUsage) TokenUsage {
	return TokenUsage{
		InputTokens:      u.InputTokens + other.InputTokens,
		OutputTokens:     u.OutputTokens + other.OutputTokens,
		CacheReadTokens:  u.CacheReadTokens + other.CacheReadTokens,
		CacheWriteTokens: u.CacheWriteTokens + other.CacheWriteTokens,
		TotalTokens:      u.TotalTokens + other.TotalTokens,
	}
}

// IsZero reports whether no token count was recorded.
func (u TokenUsage) IsZero() bool {
	return u.InputTokens == 0 && u.OutputTokens == 0 &&
		u.CacheReadTokens == 0 && u.CacheWriteTokens == 0 && u.TotalTokens == 0
}

// CacheTokens returns the total number of cached prompt tokens (read + write).
func (u TokenUsage) CacheTokens() int64 {
	return u.CacheReadTokens + u.CacheWriteTokens
}

// CacheHitRate returns cacheRead/(input+cacheRead+cacheWrite) as a percentage,
// matching Pi's footer calculation. The result is rounded to two decimals.
func (u TokenUsage) CacheHitRate() float64 {
	denominator := u.InputTokens + u.CacheReadTokens + u.CacheWriteTokens
	if denominator <= 0 {
		return 0
	}
	return round2(float64(u.CacheReadTokens) / float64(denominator) * 100)
}

// Session is the desktop-facing metadata for one Pi session JSONL file.
type Session struct {
	ID                string     `json:"id"`
	Title             string     `json:"title"`
	TitleManual       bool       `json:"titleManual,omitempty"`
	Name              string     `json:"name,omitempty"`
	FirstMessage      string     `json:"firstMessage,omitempty"`
	ProjectPath       string     `json:"projectPath"`
	Cwd               string     `json:"cwd,omitempty"`
	FilePath          string     `json:"filePath"`
	ParentSessionPath string     `json:"parentSessionPath,omitempty"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
	Pinned            bool       `json:"pinned"`
	Unread            bool       `json:"unread"`
	Archived          bool       `json:"archived"`
	MessageCount      int        `json:"messageCount"`
	Usage             TokenUsage `json:"usage"`
}

// SessionMeta is an alias kept for callers that prefer the explicit name.
type SessionMeta = Session

// Project is a project grouping in the left sidebar. ID and Path are both the
// canonical absolute project path; ID is provided so UI state can use a stable
// identifier without special-casing paths.
type Project struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Path         string    `json:"path"`
	SessionIDs   []string  `json:"sessionIds"`
	SessionCount int       `json:"sessionCount"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// ProjectSortMode controls the order returned by Store.Projects.
type ProjectSortMode string

const (
	// ProjectSortManual uses the user's drag-and-drop order.
	ProjectSortManual ProjectSortMode = "manual"
	// ProjectSortName sorts project names case-insensitively.
	ProjectSortName ProjectSortMode = "name"
	// ProjectSortRecent sorts by the most recently active session.
	ProjectSortRecent ProjectSortMode = "recent"
)

// ProjectSort is an alias for ProjectSortMode.
type ProjectSort = ProjectSortMode

// HeatmapRange identifies one of the four token heatmap ranges in settings.
type HeatmapRange string

const (
	Range7Days  HeatmapRange = "7"
	Range30Days HeatmapRange = "30"
	Range90Days HeatmapRange = "90"
	RangeTotal  HeatmapRange = "total"
)

// ParseHeatmapRange converts UI values ("7", "30", "90", "total", "all")
// into a HeatmapRange. An empty value means the total range.
func ParseHeatmapRange(value string) (HeatmapRange, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "total", "all":
		return RangeTotal, nil
	case "7":
		return Range7Days, nil
	case "30":
		return Range30Days, nil
	case "90":
		return Range90Days, nil
	default:
		return "", fmt.Errorf("unknown heatmap range %q", value)
	}
}

// DayCount returns the fixed number of days for 7/30/90; zero means all days.
func (r HeatmapRange) DayCount() int {
	switch r {
	case Range7Days:
		return 7
	case Range30Days:
		return 30
	case Range90Days:
		return 90
	default:
		return 0
	}
}

// DailyTokenUsage is one day in a token heatmap. Date is a local calendar date
// (YYYY-MM-DD). Level is a 0-4 intensity for direct SVG/canvas rendering.
type DailyTokenUsage struct {
	Date             string  `json:"date"`
	InputTokens      int64   `json:"inputTokens"`
	OutputTokens     int64   `json:"outputTokens"`
	CacheReadTokens  int64   `json:"cacheReadTokens"`
	CacheWriteTokens int64   `json:"cacheWriteTokens"`
	CacheTokens      int64   `json:"cacheTokens"`
	TotalTokens      int64   `json:"totalTokens"`
	CacheHitRate     float64 `json:"cacheHitRate"`
	Level            int     `json:"level"`
}

// DailyUsage is an alias for DailyTokenUsage.
type DailyUsage = DailyTokenUsage

// TokenHeatmap is a complete, zero-filled heatmap range. Totals and
// CacheHitRate cover exactly the returned Days.
type TokenHeatmap struct {
	Range        HeatmapRange      `json:"range"`
	Start        string            `json:"start"`
	End          string            `json:"end"`
	Days         []DailyTokenUsage `json:"days"`
	Totals       TokenUsage        `json:"totals"`
	CacheHitRate float64           `json:"cacheHitRate"`
	MaxTokens    int64             `json:"maxTokens"`
}

// Heatmap is an alias for TokenHeatmap.
type Heatmap = TokenHeatmap

// StoreOptions configures a Store. Zero values select production defaults.
type StoreOptions struct {
	// SessionsDir is the Pi sessions root. Default: <agent dir>/sessions,
	// where the agent dir honors PI_CODING_AGENT_DIR / PI_AGENT_DIR.
	SessionsDir string
	// StatePath is the desktop metadata/cache sidecar. Default:
	// <SessionsDir>/.pi-desktop-state.json.
	StatePath string
	// Location is used to assign usage entries to calendar days.
	// Default: time.Local.
	Location *time.Location
	// Now is injectable for deterministic tests. Default: time.Now.
	Now func() time.Time
	// ScanInterval controls the background polling period. Default: 2s.
	ScanInterval time.Duration
}

// Snapshot is a consistent view of the current index.
type Snapshot struct {
	Sessions    []Session `json:"sessions"`
	Projects    []Project `json:"projects"`
	GeneratedAt time.Time `json:"generatedAt"`
	Generation  uint64    `json:"generation"`
}

// Store maintains an in-memory index of Pi sessions and desktop-only metadata
// (pin, unread, archive, rename, project assignment).
type Store struct {
	opts StoreOptions

	mu       sync.RWMutex
	scanMu   sync.Mutex
	saveMu   sync.Mutex
	files    map[string]*fileState
	states   map[string]*sessionState
	projects []*projectState
	// removed holds path keys of manually deleted projects. Derived projects
	// (auto-discovered from session cwds) stay hidden for those paths until
	// the path is explicitly created or assigned again.
	removed    map[string]bool
	lastScan   time.Time
	lastErr    error
	generation uint64
	subs       map[chan struct{}]struct{}

	startOnce sync.Once
	closeOnce sync.Once
	cancel    context.CancelFunc
	done      chan struct{}
}

// NewStore opens a store and synchronously loads its last cached snapshot.
// The initial full scan is left to Start (or an explicit Refresh), keeping the
// UI first paint non-blocking.
func NewStore(opts StoreOptions) (*Store, error) {
	normalized, err := normalizeStoreOptions(opts)
	if err != nil {
		return nil, err
	}
	s := &Store{
		opts:    normalized,
		files:   make(map[string]*fileState),
		states:  make(map[string]*sessionState),
		removed: make(map[string]bool),
		subs:    make(map[chan struct{}]struct{}),
	}
	if err := s.loadState(); err != nil {
		// A corrupt cache must never prevent the desktop client from starting.
		s.lastErr = fmt.Errorf("load session cache: %w", err)
	}
	return s, nil
}

// New is a convenience constructor for an explicit sessions directory.
func New(sessionsDir string) (*Store, error) {
	return NewStore(StoreOptions{SessionsDir: sessionsDir})
}

// OpenDefaultStore opens the store rooted at the Pi agent sessions directory.
func OpenDefaultStore() (*Store, error) {
	return NewStore(StoreOptions{})
}

// DefaultSessionsDir returns Pi's default session directory. It follows the
// same agent-directory resolution as the pi CLI, honoring PI_CODING_AGENT_DIR
// and the PI_AGENT_DIR alias before falling back to ~/.pi/agent.
func DefaultSessionsDir() (string, error) {
	agentDir, err := config.DefaultAgentDir()
	if err != nil {
		return "", fmt.Errorf("resolve agent directory: %w", err)
	}
	return filepath.Join(agentDir, "sessions"), nil
}

func normalizeStoreOptions(opts StoreOptions) (StoreOptions, error) {
	if strings.TrimSpace(opts.SessionsDir) == "" {
		dir, err := DefaultSessionsDir()
		if err != nil {
			return StoreOptions{}, err
		}
		opts.SessionsDir = dir
	}
	abs, err := filepath.Abs(opts.SessionsDir)
	if err != nil {
		return StoreOptions{}, fmt.Errorf("resolve sessions dir: %w", err)
	}
	opts.SessionsDir = filepath.Clean(abs)
	if strings.TrimSpace(opts.StatePath) == "" {
		opts.StatePath = filepath.Join(opts.SessionsDir, ".pi-desktop-state.json")
	} else {
		stateAbs, err := filepath.Abs(opts.StatePath)
		if err != nil {
			return StoreOptions{}, fmt.Errorf("resolve state path: %w", err)
		}
		opts.StatePath = filepath.Clean(stateAbs)
	}
	if opts.Location == nil {
		opts.Location = time.Local
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.ScanInterval <= 0 {
		opts.ScanInterval = defaultScanPeriod
	}
	return opts, nil
}

// Start performs an asynchronous initial scan and then polls incrementally at
// the configured interval until ctx is canceled or Close is called.
func (s *Store) Start(ctx context.Context) {
	s.startOnce.Do(func() {
		runCtx, cancel := context.WithCancel(ctx)
		s.cancel = cancel
		s.done = make(chan struct{})
		go func() {
			defer close(s.done)
			s.run(runCtx)
		}()
	})
}

func (s *Store) run(ctx context.Context) {
	_ = s.Refresh(ctx)
	interval := s.opts.ScanInterval
	if interval <= 0 {
		interval = defaultScanPeriod
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = s.Refresh(ctx)
		}
	}
}

// Close stops the background loop and flushes the cache. It is idempotent.
func (s *Store) Close() error {
	var closeErr error
	s.closeOnce.Do(func() {
		if s.cancel != nil {
			s.cancel()
		}
		if s.done != nil {
			<-s.done
		}
		closeErr = s.saveState()
	})
	return closeErr
}

// Subscribe returns a coalescing change notification channel and an unsubscribe
// function. Notifications are sent after a scan or metadata mutation commits.
func (s *Store) Subscribe() (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	s.mu.Lock()
	s.subs[ch] = struct{}{}
	s.mu.Unlock()
	cancel := func() {
		s.mu.Lock()
		delete(s.subs, ch)
		s.mu.Unlock()
	}
	return ch, cancel
}

func (s *Store) notify() {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for ch := range s.subs {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// Refresh synchronously performs one incremental scan. It is safe to call
// concurrently with Snapshot and metadata mutation methods.
func (s *Store) Refresh(ctx context.Context) error {
	s.scanMu.Lock()
	defer s.scanMu.Unlock()

	paths, err := s.discoverSessionFiles()
	if err != nil {
		s.setLastError(err)
		return err
	}

	s.mu.RLock()
	previous := make(map[string]*fileState, len(s.files))
	for path, state := range s.files {
		previous[path] = cloneFileState(state)
	}
	s.mu.RUnlock()

	next := make(map[string]*fileState, len(paths))
	var errs []error
	changed := false

	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return err
		}
		info, statErr := os.Stat(path)
		if statErr != nil {
			if !os.IsNotExist(statErr) {
				errs = append(errs, fmt.Errorf("stat %s: %w", path, statErr))
			}
			changed = true
			continue
		}
		old := previous[path]
		if old != nil && old.HeaderOK && old.Session.ID != "" &&
			old.Size == info.Size() && old.ModTime == info.ModTime().UnixNano() {
			next[path] = old
			continue
		}
		state, parsed, scanErr := s.scanFile(ctx, path, info, old)
		if scanErr != nil {
			errs = append(errs, scanErr)
			if old != nil {
				next[path] = old
			}
			continue
		}
		next[path] = state
		if parsed || old == nil {
			changed = true
		}
	}

	for path := range previous {
		if _, ok := next[path]; !ok {
			changed = true
		}
	}

	s.mu.Lock()
	s.files = next
	s.lastScan = s.opts.Now()
	if len(errs) > 0 {
		s.lastErr = errors.Join(errs...)
	} else {
		s.lastErr = nil
	}
	if changed {
		s.generation++
	}
	s.mu.Unlock()

	if changed {
		if saveErr := s.saveState(); saveErr != nil {
			s.setLastError(saveErr)
			return errors.Join(append(errs, saveErr)...)
		}
		s.notify()
	}
	return errors.Join(errs...)
}

func (s *Store) discoverSessionFiles() ([]string, error) {
	info, err := os.Stat(s.opts.SessionsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("stat sessions dir: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("sessions path is not a directory: %s", s.opts.SessionsDir)
	}

	var files []string
	walkErr := filepath.WalkDir(s.opts.SessionsDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if path == s.opts.SessionsDir {
				return walkErr
			}
			return nil
		}
		if entry.IsDir() {
			if path != s.opts.SessionsDir && strings.HasPrefix(entry.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.EqualFold(filepath.Ext(entry.Name()), ".jsonl") {
			files = append(files, path)
		}
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("walk sessions dir: %w", walkErr)
	}
	sort.Strings(files)
	return files, nil
}

// scanFile reads only bytes after prev.Offset when the file has grown.
// Returns parsed=true when at least one new complete line was consumed.
func (s *Store) scanFile(ctx context.Context, path string, info fs.FileInfo, prev *fileState) (*fileState, bool, error) {
	resume := prev != nil && prev.HeaderOK && prev.Session.ID != "" &&
		info.Size() >= prev.Offset && info.Size() > prev.Size

	var state *fileState
	if resume {
		state = cloneFileState(prev)
	} else {
		state = newFileState()
	}
	state.Session.FilePath = path

	file, err := os.Open(path)
	if err != nil {
		return nil, false, fmt.Errorf("open session %s: %w", path, err)
	}
	defer file.Close()

	if resume {
		if _, err := file.Seek(state.Offset, io.SeekStart); err != nil {
			return nil, false, fmt.Errorf("seek session %s: %w", path, err)
		}
	}

	startOffset := state.Offset
	offset := state.Offset
	reader := bufio.NewReaderSize(file, 128*1024)
	for {
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}
		line, readErr := reader.ReadBytes('\n')
		if len(line) > 0 && line[len(line)-1] == '\n' {
			offset += int64(len(line))
			s.applyEntry(state, line)
		} else if len(line) > 0 {
			// A partial trailing line is deliberately not consumed. Once the
			// writer completes it, the next scan starts at the same offset.
			break
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			return nil, false, fmt.Errorf("read session %s: %w", path, readErr)
		}
	}

	state.Offset = offset
	state.Size = info.Size()
	state.ModTime = info.ModTime().UnixNano()
	if state.Session.UpdatedAt.IsZero() {
		if !state.Session.CreatedAt.IsZero() {
			state.Session.UpdatedAt = state.Session.CreatedAt
		} else {
			state.Session.UpdatedAt = info.ModTime()
		}
	}
	return state, offset > startOffset || !resume, nil
}

type sessionEntry struct {
	Type          string        `json:"type"`
	ID            string        `json:"id"`
	Timestamp     string        `json:"timestamp"`
	Cwd           string        `json:"cwd"`
	ParentSession string        `json:"parentSession"`
	Name          string        `json:"name"`
	Message       *messageEntry `json:"message"`
	Usage         *usageRecord  `json:"usage"`
}

type messageEntry struct {
	Role      string          `json:"role"`
	Content   json.RawMessage `json:"content"`
	Timestamp int64           `json:"timestamp"`
	Usage     *usageRecord    `json:"usage"`
}

type usageRecord struct {
	Input       int64 `json:"input"`
	Output      int64 `json:"output"`
	CacheRead   int64 `json:"cacheRead"`
	CacheWrite  int64 `json:"cacheWrite"`
	Reasoning   int64 `json:"reasoning"`
	TotalTokens int64 `json:"totalTokens"`
}

func (u *usageRecord) tokenUsage() TokenUsage {
	if u == nil {
		return TokenUsage{}
	}
	total := u.Input + u.Output + u.CacheRead + u.CacheWrite
	if total == 0 {
		total = u.TotalTokens
	}
	return TokenUsage{
		InputTokens:      u.Input,
		OutputTokens:     u.Output,
		CacheReadTokens:  u.CacheRead,
		CacheWriteTokens: u.CacheWrite,
		TotalTokens:      total,
	}
}

func (s *Store) applyEntry(state *fileState, raw []byte) {
	if state.Invalid {
		return
	}
	line := strings.TrimSpace(strings.TrimPrefix(string(raw), "\ufeff"))
	if line == "" {
		return
	}
	var entry sessionEntry
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		return
	}

	if !state.HeaderOK {
		if entry.Type != "session" {
			state.Invalid = true
			return
		}
		state.HeaderOK = true
		state.Session.ID = strings.TrimSpace(entry.ID)
		if state.Session.ID == "" {
			state.Session.ID = sessionIDFromPath(state.Session.FilePath)
		}
		state.Session.Cwd = cleanPath(entry.Cwd)
		state.Session.ProjectPath = state.Session.Cwd
		state.Session.ParentSessionPath = strings.TrimSpace(entry.ParentSession)
		state.Session.CreatedAt = parseTimestamp(entry.Timestamp)
		state.Session.UpdatedAt = state.Session.CreatedAt
		state.Session.Title = "(no messages)"
		if strings.TrimSpace(entry.ID) != "" {
			state.LastEntryID = entry.ID
		}
		return
	}

	if entry.ID != "" {
		state.LastEntryID = entry.ID
	}

	entryTime := parseTimestamp(entry.Timestamp)
	switch entry.Type {
	case "session_info":
		state.Session.Name = strings.TrimSpace(entry.Name)
		if state.Session.Name != "" {
			state.Session.Title = state.Session.Name
		} else if state.Session.FirstMessage != "" {
			state.Session.Title = truncateTitle(state.Session.FirstMessage)
		} else {
			state.Session.Title = "(no messages)"
		}
	case "message":
		state.Session.MessageCount++
		if entry.Message == nil {
			break
		}
		message := entry.Message
		activityAt := entryTime
		if message.Timestamp > 0 {
			activityAt = time.UnixMilli(message.Timestamp)
		}
		if message.Role == "user" || message.Role == "assistant" {
			if !activityAt.IsZero() && activityAt.After(state.Session.UpdatedAt) {
				state.Session.UpdatedAt = activityAt
			}
		}
		if message.Role == "user" {
			text := normalizeMessageText(message.Content)
			if state.Session.FirstMessage == "" && text != "" {
				state.Session.FirstMessage = truncateRunes(text, maxFirstMessage)
				if state.Session.Name == "" {
					state.Session.Title = truncateTitle(text)
				}
			}
		}
		if message.Usage != nil {
			s.addUsage(state, message.Usage.tokenUsage(), activityAt)
		}
	}
	if entry.Usage != nil {
		s.addUsage(state, entry.Usage.tokenUsage(), entryTime)
	}
}

func (s *Store) addUsage(state *fileState, usage TokenUsage, at time.Time) {
	if usage.IsZero() {
		return
	}
	state.Session.Usage = state.Session.Usage.Add(usage)
	if at.IsZero() {
		return
	}
	key := at.In(s.opts.Location).Format("2006-01-02")
	state.UsageByDay[key] = state.UsageByDay[key].Add(usage)
}

func normalizeMessageText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return normalizeWhitespace(text)
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &blocks); err != nil {
		return ""
	}
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		if block.Type == "text" && strings.TrimSpace(block.Text) != "" {
			parts = append(parts, block.Text)
		}
	}
	return normalizeWhitespace(strings.Join(parts, " "))
}

func normalizeWhitespace(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func truncateTitle(text string) string {
	text = normalizeWhitespace(text)
	if text == "" {
		return "(no messages)"
	}
	return truncateRunes(text, maxTitleRunes)
}

func truncateRunes(text string, limit int) string {
	if limit <= 0 || utf8.RuneCountInString(text) <= limit {
		return text
	}
	runes := []rune(text)
	return string(runes[:limit]) + "…"
}

func parseTimestamp(value string) time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05.999999999Z0700"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed
		}
	}
	return time.Time{}
}

func sessionIDFromPath(path string) string {
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if index := strings.LastIndex(base, "_"); index >= 0 && index+1 < len(base) {
		return base[index+1:]
	}
	return base
}

// Sessions returns every indexed session, including pinned and archived ones,
// ordered by most recent activity.
func (s *Store) Sessions() []Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sessionsLocked()
}

// PinnedSessions returns non-archived pinned sessions.
func (s *Store) PinnedSessions() []Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	all := s.sessionsLocked()
	result := make([]Session, 0, len(all))
	for _, session := range all {
		if session.Pinned && !session.Archived {
			result = append(result, session)
		}
	}
	return result
}

// RecentSessions returns non-pinned, non-archived sessions. A limit <= 0 means
// no limit.
func (s *Store) RecentSessions(limit int) []Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	all := s.sessionsLocked()
	result := make([]Session, 0, len(all))
	for _, session := range all {
		if session.Pinned || session.Archived {
			continue
		}
		result = append(result, session)
		if limit > 0 && len(result) >= limit {
			break
		}
	}
	return result
}

// Session returns one session by ID.
func (s *Store) Session(id string) (Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, session := range s.sessionsLocked() {
		if session.ID == id {
			return session, true
		}
	}
	return Session{}, false
}

// UnreadCount returns the number of non-archived unread sessions.
func (s *Store) UnreadCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, session := range s.sessionsLocked() {
		if session.Unread && !session.Archived {
			count++
		}
	}
	return count
}

func (s *Store) sessionsLocked() []Session {
	byID := make(map[string]Session, len(s.files))
	for _, state := range s.files {
		if state == nil || !state.HeaderOK || state.Invalid || state.Session.ID == "" {
			continue
		}
		session := state.Session
		if overlay := s.states[session.ID]; overlay != nil {
			if overlay.Title != nil {
				session.Title = *overlay.Title
			}
			session.TitleManual = overlay.TitleManual
			if overlay.ProjectPath != "" {
				session.ProjectPath = overlay.ProjectPath
			}
			if overlay.Cwd != "" {
				session.Cwd = overlay.Cwd
			}
			session.Pinned = overlay.Pinned
			session.Unread = overlay.Unread
			session.Archived = overlay.Archived
		}
		if existing, ok := byID[session.ID]; !ok || session.UpdatedAt.After(existing.UpdatedAt) {
			byID[session.ID] = session
		}
	}
	sessions := make([]Session, 0, len(byID))
	for _, session := range byID {
		sessions = append(sessions, session)
	}
	sort.SliceStable(sessions, func(i, j int) bool {
		if !sessions[i].UpdatedAt.Equal(sessions[j].UpdatedAt) {
			return sessions[i].UpdatedAt.After(sessions[j].UpdatedAt)
		}
		return sessions[i].ID < sessions[j].ID
	})
	return sessions
}

// Snapshot returns sessions and the default (manual-order) project list in one
// consistent read.
func (s *Store) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sessions := s.sessionsLocked()
	return Snapshot{
		Sessions:    sessions,
		Projects:    s.projectsLocked(sessions, ProjectSortManual),
		GeneratedAt: s.lastScan,
		Generation:  s.generation,
	}
}

// Projects returns projects sorted by the requested mode.
func (s *Store) Projects(mode ProjectSortMode) []Project {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.projectsLocked(s.sessionsLocked(), mode)
}

// ProjectList is an alias for Projects with manual ordering.
func (s *Store) ProjectList() []Project {
	return s.Projects(ProjectSortManual)
}

func (s *Store) projectsLocked(sessions []Session, mode ProjectSortMode) []Project {
	explicitOrder := make(map[string]int, len(s.projects))
	explicitName := make(map[string]string, len(s.projects))
	for _, state := range s.projects {
		key := pathKey(state.Path)
		explicitOrder[key] = state.Order
		explicitName[key] = state.Name
	}
	sortedExplicit := make([]*projectState, len(s.projects))
	copy(sortedExplicit, s.projects)
	sort.SliceStable(sortedExplicit, func(i, j int) bool {
		if sortedExplicit[i].Order != sortedExplicit[j].Order {
			return sortedExplicit[i].Order < sortedExplicit[j].Order
		}
		return strings.ToLower(sortedExplicit[i].Path) < strings.ToLower(sortedExplicit[j].Path)
	})

	entries := make(map[string]*projectEntry, len(sortedExplicit)+4)
	add := func(path, name string, order int) *projectEntry {
		key := pathKey(path)
		if entry, ok := entries[key]; ok {
			if name != "" {
				entry.Name = name
			}
			if order < entry.order {
				entry.order = order
			}
			return entry
		}
		if strings.TrimSpace(name) == "" {
			name = projectNameForPath(path)
		}
		entry := &projectEntry{
			Project: Project{ID: path, Name: name, Path: path},
			order:   order,
		}
		entries[key] = entry
		return entry
	}

	for index, state := range sortedExplicit {
		add(state.Path, state.Name, index)
	}

	// Collect projects derived from session cwd/project assignments. They are
	// appended to manual order alphabetically so the result is deterministic.
	// Paths the user explicitly removed stay hidden.
	derived := make([]string, 0)
	seenDerived := make(map[string]bool)
	for _, session := range sessions {
		if strings.TrimSpace(session.ProjectPath) == "" {
			continue
		}
		key := pathKey(session.ProjectPath)
		if _, explicit := explicitOrder[key]; explicit {
			continue
		}
		if s.removed[key] {
			continue
		}
		if !seenDerived[key] {
			seenDerived[key] = true
			derived = append(derived, session.ProjectPath)
		}
	}
	sort.SliceStable(derived, func(i, j int) bool {
		left, right := projectNameForPath(derived[i]), projectNameForPath(derived[j])
		if strings.ToLower(left) != strings.ToLower(right) {
			return strings.ToLower(left) < strings.ToLower(right)
		}
		return strings.ToLower(derived[i]) < strings.ToLower(derived[j])
	})
	for index, path := range derived {
		add(path, "", len(sortedExplicit)+index)
	}

	for _, session := range sessions {
		if strings.TrimSpace(session.ProjectPath) == "" {
			continue
		}
		key := pathKey(session.ProjectPath)
		entry, ok := entries[key]
		if !ok {
			// Never resurrect a project the user explicitly removed; explicit
			// entries are already present in entries and stay untouched.
			if s.removed[key] {
				continue
			}
			entry = add(session.ProjectPath, "", len(entries))
		}
		entry.SessionIDs = append(entry.SessionIDs, session.ID)
		if session.UpdatedAt.After(entry.UpdatedAt) {
			entry.UpdatedAt = session.UpdatedAt
		}
	}

	result := make([]Project, 0, len(entries))
	projectEntries := make([]*projectEntry, 0, len(entries))
	for _, entry := range entries {
		entry.SessionCount = len(entry.SessionIDs)
		if explicitName[pathKey(entry.Path)] != "" {
			entry.Name = explicitName[pathKey(entry.Path)]
		}
		projectEntries = append(projectEntries, entry)
	}
	sort.SliceStable(projectEntries, func(i, j int) bool {
		left, right := projectEntries[i], projectEntries[j]
		switch mode {
		case ProjectSortName:
			ln, rn := strings.ToLower(left.Name), strings.ToLower(right.Name)
			if ln != rn {
				return ln < rn
			}
			return strings.ToLower(left.Path) < strings.ToLower(right.Path)
		case ProjectSortRecent:
			if !left.UpdatedAt.Equal(right.UpdatedAt) {
				return left.UpdatedAt.After(right.UpdatedAt)
			}
			return strings.ToLower(left.Name) < strings.ToLower(right.Name)
		default:
			if left.order != right.order {
				return left.order < right.order
			}
			ln, rn := strings.ToLower(left.Name), strings.ToLower(right.Name)
			if ln != rn {
				return ln < rn
			}
			return strings.ToLower(left.Path) < strings.ToLower(right.Path)
		}
	})
	for _, entry := range projectEntries {
		result = append(result, entry.Project)
	}
	return result
}

type projectEntry struct {
	Project
	order int
}

// Heatmap aggregates daily token usage for the requested range. All known
// sessions are included, just as the settings page counts cross-session usage.
func (s *Store) Heatmap(heatmapRange HeatmapRange) TokenHeatmap {
	s.mu.RLock()
	defer s.mu.RUnlock()

	byDay := make(map[string]TokenUsage)
	for _, state := range s.files {
		for day, usage := range state.UsageByDay {
			byDay[day] = byDay[day].Add(usage)
		}
	}

	location := s.opts.Location
	today := dateOnly(s.opts.Now().In(location), location)
	var start time.Time
	if days := heatmapRange.DayCount(); days > 0 {
		start = today.AddDate(0, 0, -(days - 1))
	} else {
		start = earliestUsageDay(byDay, location)
		if start.IsZero() || start.After(today) {
			start = today
		}
	}

	days := make([]DailyTokenUsage, 0, int(today.Sub(start).Hours()/24)+1)
	var totals TokenUsage
	var maxTokens int64
	for cursor := start; !cursor.After(today); cursor = cursor.AddDate(0, 0, 1) {
		key := cursor.Format("2006-01-02")
		usage := byDay[key]
		daily := DailyTokenUsage{
			Date:             key,
			InputTokens:      usage.InputTokens,
			OutputTokens:     usage.OutputTokens,
			CacheReadTokens:  usage.CacheReadTokens,
			CacheWriteTokens: usage.CacheWriteTokens,
			CacheTokens:      usage.CacheTokens(),
			TotalTokens:      usage.TotalTokens,
			CacheHitRate:     usage.CacheHitRate(),
		}
		if usage.TotalTokens > maxTokens {
			maxTokens = usage.TotalTokens
		}
		totals = totals.Add(usage)
		days = append(days, daily)
	}
	applyHeatLevels(days, maxTokens)

	heatmap := TokenHeatmap{
		Range:        heatmapRange,
		Days:         days,
		Totals:       totals,
		CacheHitRate: totals.CacheHitRate(),
		MaxTokens:    maxTokens,
	}
	if len(days) > 0 {
		heatmap.Start = days[0].Date
		heatmap.End = days[len(days)-1].Date
	}
	return heatmap
}

// UsageHeatmap is a convenience alias for Heatmap.
func (s *Store) UsageHeatmap(heatmapRange HeatmapRange) TokenHeatmap {
	return s.Heatmap(heatmapRange)
}

func earliestUsageDay(byDay map[string]TokenUsage, location *time.Location) time.Time {
	var earliest time.Time
	for key, usage := range byDay {
		if usage.IsZero() {
			continue
		}
		parsed, err := time.ParseInLocation("2006-01-02", key, location)
		if err != nil {
			continue
		}
		if earliest.IsZero() || parsed.Before(earliest) {
			earliest = parsed
		}
	}
	return earliest
}

func applyHeatLevels(days []DailyTokenUsage, maxTokens int64) {
	if maxTokens <= 0 {
		return
	}
	for index := range days {
		tokens := days[index].TotalTokens
		switch {
		case tokens <= 0:
			days[index].Level = 0
		case float64(tokens) <= float64(maxTokens)*0.25:
			days[index].Level = 1
		case float64(tokens) <= float64(maxTokens)*0.50:
			days[index].Level = 2
		case float64(tokens) <= float64(maxTokens)*0.75:
			days[index].Level = 3
		default:
			days[index].Level = 4
		}
	}
}

func dateOnly(value time.Time, location *time.Location) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, location)
}

func round2(value float64) float64 {
	return float64(int64(value*100+0.5)) / 100
}

// SetPinned pins or unpins a session.
func (s *Store) SetPinned(sessionID string, pinned bool) error {
	return s.mutateSession(sessionID, func(state *sessionState) bool {
		if state.Pinned == pinned {
			return false
		}
		state.Pinned = pinned
		return true
	})
}

// SetArchived archives or unarchives a session.
func (s *Store) SetArchived(sessionID string, archived bool) error {
	return s.mutateSession(sessionID, func(state *sessionState) bool {
		if state.Archived == archived {
			return false
		}
		state.Archived = archived
		return true
	})
}

// SetUnread marks a session as read or unread.
func (s *Store) SetUnread(sessionID string, unread bool) error {
	return s.mutateSession(sessionID, func(state *sessionState) bool {
		if state.Unread == unread {
			return false
		}
		state.Unread = unread
		return true
	})
}

// MarkRead clears the unread flag.
func (s *Store) MarkRead(sessionID string) error {
	return s.SetUnread(sessionID, false)
}

// MarkUnread sets the unread flag.
func (s *Store) MarkUnread(sessionID string) error {
	return s.SetUnread(sessionID, true)
}

// DeleteSession removes a session completely: the JSONL file on disk is
// deleted and the cached metadata (including pin/archive/title overrides)
// is dropped. A still-running Pi process holding the file open makes the
// removal fail and the underlying error is returned unchanged.
func (s *Store) DeleteSession(sessionID string) error {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return ErrSessionNotFound
	}
	s.mu.RLock()
	var path string
	for filePath, state := range s.files {
		if state != nil && state.HeaderOK && !state.Invalid && state.Session.ID == sessionID {
			path = filePath
			break
		}
	}
	s.mu.RUnlock()
	if path == "" {
		return fmt.Errorf("%w: %s", ErrSessionNotFound, sessionID)
	}
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("delete session file: %w", err)
	}
	s.mu.Lock()
	delete(s.files, path)
	delete(s.states, sessionID)
	s.generation++
	s.mu.Unlock()
	if err := s.saveState(); err != nil {
		return err
	}
	s.notify()
	return nil
}

// RenameSession sets a desktop-side title override. Passing an empty title
// clears the override and restores Pi's own session_info name or first message.
func (s *Store) RenameSession(sessionID, title string) error {
	title = strings.TrimSpace(title)
	return s.mutateSession(sessionID, func(state *sessionState) bool {
		if title == "" {
			if state.Title == nil {
				return false
			}
			state.Title = nil
			return true
		}
		if state.Title != nil && *state.Title == title {
			return false
		}
		value := title
		state.Title = &value
		return true
	})
}

// RenameSessionManual sets a user-authored title override. Unlike
// RenameSession, the manual flag protects the title from later automatic
// summary generation, including across restarts.
func (s *Store) RenameSessionManual(sessionID, title string) error {
	title = strings.TrimSpace(title)
	return s.mutateSession(sessionID, func(state *sessionState) bool {
		changed := false
		if title == "" {
			if state.Title != nil {
				state.Title = nil
				changed = true
			}
			if state.TitleManual {
				state.TitleManual = false
				changed = true
			}
			return changed
		}
		if state.Title == nil || *state.Title != title {
			value := title
			state.Title = &value
			changed = true
		}
		if !state.TitleManual {
			state.TitleManual = true
			changed = true
		}
		return changed
	})
}

func (s *Store) mutateSession(sessionID string, mutate func(*sessionState) bool) error {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return ErrSessionNotFound
	}
	s.mu.Lock()
	if !s.hasSessionLocked(sessionID) {
		s.mu.Unlock()
		return fmt.Errorf("%w: %s", ErrSessionNotFound, sessionID)
	}
	state := s.states[sessionID]
	if state == nil {
		state = &sessionState{}
		s.states[sessionID] = state
	}
	changed := mutate(state)
	if !changed {
		s.mu.Unlock()
		return nil
	}
	s.generation++
	s.mu.Unlock()

	err := s.saveState()
	s.notify()
	return err
}

func (s *Store) hasSessionLocked(sessionID string) bool {
	for _, state := range s.files {
		if state != nil && state.HeaderOK && !state.Invalid && state.Session.ID == sessionID {
			return true
		}
	}
	return false
}

// CreateProject adds a manual project. Path must be absolute. If the project
// already exists, its display name is updated and the existing project returned.
func (s *Store) CreateProject(name, path string) (Project, error) {
	cleaned, err := validateAbsolutePath(path)
	if err != nil {
		return Project{}, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = projectNameForPath(cleaned)
	}

	s.mu.Lock()
	if existing := s.findProjectLocked(cleaned); existing != nil {
		if s.removed != nil {
			delete(s.removed, pathKey(cleaned))
		}
		if existing.Name != name {
			existing.Name = name
			s.generation++
			s.mu.Unlock()
			if saveErr := s.saveState(); saveErr != nil {
				return Project{}, saveErr
			}
			s.notify()
			return s.projectByPath(cleaned)
		}
		s.mu.Unlock()
		return s.projectByPath(cleaned)
	}
	if s.removed != nil {
		delete(s.removed, pathKey(cleaned))
	}
	nextOrder := 0
	for _, project := range s.projects {
		if project.Order >= nextOrder {
			nextOrder = project.Order + 1
		}
	}
	s.projects = append(s.projects, &projectState{
		Path:  cleaned,
		Name:  name,
		Order: nextOrder,
	})
	s.generation++
	s.mu.Unlock()

	if err := s.saveState(); err != nil {
		return Project{}, err
	}
	s.notify()
	return s.projectByPath(cleaned)
}

// DeleteProject removes a manual project and clears assignments pointing at it.
// Derived-only projects (no explicit entry, discovered from session cwds) are
// hidden through a tombstone so they do not resurrect on the next scan.
func (s *Store) DeleteProject(path string) error {
	cleaned, err := validateAbsolutePath(path)
	if err != nil {
		return err
	}
	s.mu.Lock()
	index := s.projectIndexLocked(cleaned)
	key := pathKey(cleaned)
	if index < 0 {
		// No explicit entry: only proceed when sessions still reference the
		// path, i.e. it is a derived project visible in the UI.
		referenced := false
		for _, fileState := range s.files {
			if fileState == nil {
				continue
			}
			if (fileState.Session.ProjectPath != "" && pathKey(fileState.Session.ProjectPath) == key) ||
				(fileState.Session.Cwd != "" && pathKey(fileState.Session.Cwd) == key) {
				referenced = true
				break
			}
		}
		if !referenced {
			for _, overlay := range s.states {
				if overlay == nil {
					continue
				}
				if (overlay.ProjectPath != "" && pathKey(overlay.ProjectPath) == key) ||
					(overlay.Cwd != "" && pathKey(overlay.Cwd) == key) {
					referenced = true
					break
				}
			}
		}
		if !referenced {
			s.mu.Unlock()
			return fmt.Errorf("%w: %s", ErrProjectNotFound, cleaned)
		}
	} else {
		s.projects = append(s.projects[:index], s.projects[index+1:]...)
	}
	if s.removed == nil {
		s.removed = make(map[string]bool)
	}
	// Tombstone the path so projects derived from session cwds stay hidden
	// until the user explicitly re-creates or re-assigns it.
	s.removed[key] = true
	for _, state := range s.states {
		if state.ProjectPath != "" && pathKey(state.ProjectPath) == key {
			state.ProjectPath = ""
			state.Cwd = ""
		}
	}
	s.generation++
	s.mu.Unlock()

	if err := s.saveState(); err != nil {
		return err
	}
	s.notify()
	return nil
}

// RenameProject changes a project display name.
func (s *Store) RenameProject(path, name string) error {
	cleaned, err := validateAbsolutePath(path)
	if err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("project name is required")
	}
	s.mu.Lock()
	project := s.findProjectLocked(cleaned)
	if project == nil {
		s.projects = append(s.projects, &projectState{
			Path:  cleaned,
			Name:  name,
			Order: len(s.projects),
		})
	} else if project.Name == name {
		s.mu.Unlock()
		return nil
	} else {
		project.Name = name
	}
	s.generation++
	s.mu.Unlock()
	if err := s.saveState(); err != nil {
		return err
	}
	s.notify()
	return nil
}

// UpdateProject changes a project's display name and source path. When the
// path changes, session assignments follow the project to the new path.
// An empty name keeps the current name; an empty or unchanged newPath keeps
// the current path.
func (s *Store) UpdateProject(oldPath, name, newPath string) (Project, error) {
	cleanedOld, err := validateAbsolutePath(oldPath)
	if err != nil {
		return Project{}, err
	}
	cleanedNew := cleanedOld
	if trimmed := strings.TrimSpace(newPath); trimmed != "" && pathKey(trimmed) != pathKey(cleanedOld) {
		cleanedNew, err = validateAbsolutePath(newPath)
		if err != nil {
			return Project{}, err
		}
	}
	name = strings.TrimSpace(name)

	s.mu.Lock()
	project := s.findProjectLocked(cleanedOld)
	if project == nil {
		s.mu.Unlock()
		return Project{}, fmt.Errorf("%w: %s", ErrProjectNotFound, cleanedOld)
	}
	oldKey := pathKey(project.Path)
	if pathKey(cleanedNew) != oldKey {
		if existing := s.findProjectLocked(cleanedNew); existing != nil {
			s.mu.Unlock()
			return Project{}, fmt.Errorf("project already exists: %s", cleanedNew)
		}
	}
	if name != "" {
		project.Name = name
	}
	moved := pathKey(cleanedNew) != oldKey
	project.Path = cleanedNew
	if moved {
		// The folder moved: sessions that pointed at the old path follow it.
		for _, fileState := range s.files {
			if fileState == nil {
				continue
			}
			if fileState.Session.ProjectPath != "" && pathKey(fileState.Session.ProjectPath) == oldKey {
				fileState.Session.ProjectPath = cleanedNew
			}
			if fileState.Session.Cwd != "" && pathKey(fileState.Session.Cwd) == oldKey {
				fileState.Session.Cwd = cleanedNew
			}
		}
		for _, overlay := range s.states {
			if overlay == nil {
				continue
			}
			if overlay.ProjectPath != "" && pathKey(overlay.ProjectPath) == oldKey {
				overlay.ProjectPath = cleanedNew
			}
			if overlay.Cwd != "" && pathKey(overlay.Cwd) == oldKey {
				overlay.Cwd = cleanedNew
			}
		}
		if s.removed != nil {
			delete(s.removed, pathKey(cleanedNew))
		}
	}
	s.generation++
	s.mu.Unlock()

	if err := s.saveState(); err != nil {
		return Project{}, err
	}
	s.notify()
	return s.projectByPath(cleanedNew)
}

// ReorderProjects persists a manual project order. Paths must be absolute.
// Any existing projects omitted from paths keep their relative order after the
// listed ones.
func (s *Store) ReorderProjects(paths []string) error {
	cleaned := make([]string, 0, len(paths))
	for _, path := range paths {
		value, err := validateAbsolutePath(path)
		if err != nil {
			return err
		}
		cleaned = append(cleaned, value)
	}

	s.mu.Lock()
	existing := make(map[string]*projectState, len(s.projects))
	for _, project := range s.projects {
		existing[pathKey(project.Path)] = project
	}
	ordered := make([]*projectState, 0, len(s.projects)+len(cleaned))
	seen := make(map[string]bool, len(cleaned))
	for _, path := range cleaned {
		key := pathKey(path)
		if seen[key] {
			continue
		}
		seen[key] = true
		project := existing[key]
		if project == nil {
			project = &projectState{Path: path, Name: projectNameForPath(path)}
		}
		ordered = append(ordered, project)
	}
	remaining := make([]*projectState, 0, len(s.projects))
	for _, project := range s.projects {
		if !seen[pathKey(project.Path)] {
			remaining = append(remaining, project)
		}
	}
	sort.SliceStable(remaining, func(i, j int) bool {
		if remaining[i].Order != remaining[j].Order {
			return remaining[i].Order < remaining[j].Order
		}
		return strings.ToLower(remaining[i].Path) < strings.ToLower(remaining[j].Path)
	})
	ordered = append(ordered, remaining...)
	for index, project := range ordered {
		project.Order = index
	}
	s.projects = ordered
	s.generation++
	s.mu.Unlock()
	if err := s.saveState(); err != nil {
		return err
	}
	s.notify()
	return nil
}

// AssignSessionToProject moves a session into a project, persisting both the
// project assignment and the session's effective cwd. An empty projectPath
// restores the session's own cwd as its project.
func (s *Store) AssignSessionToProject(sessionID, projectPath string) error {
	cleaned := ""
	var err error
	if strings.TrimSpace(projectPath) != "" {
		cleaned, err = validateAbsolutePath(projectPath)
		if err != nil {
			return err
		}
	}
	s.mu.Lock()
	if !s.hasSessionLocked(sessionID) {
		s.mu.Unlock()
		return fmt.Errorf("%w: %s", ErrSessionNotFound, sessionID)
	}
	state := s.states[sessionID]
	if state == nil {
		state = &sessionState{}
		s.states[sessionID] = state
	}
	if state.ProjectPath == cleaned && state.Cwd == cleaned {
		s.mu.Unlock()
		return nil
	}
	state.ProjectPath = cleaned
	state.Cwd = cleaned
	if cleaned != "" && s.removed != nil {
		delete(s.removed, pathKey(cleaned))
	}
	if cleaned != "" && s.findProjectLocked(cleaned) == nil {
		s.projects = append(s.projects, &projectState{
			Path:  cleaned,
			Name:  projectNameForPath(cleaned),
			Order: len(s.projects),
		})
	}
	s.generation++
	s.mu.Unlock()
	if err := s.saveState(); err != nil {
		return err
	}
	s.notify()
	return nil
}

// MoveSessionToProject is an alias for AssignSessionToProject.
func (s *Store) MoveSessionToProject(sessionID, projectPath string) error {
	return s.AssignSessionToProject(sessionID, projectPath)
}

// SetSessionProject is an alias for AssignSessionToProject.
func (s *Store) SetSessionProject(sessionID, projectPath string) error {
	return s.AssignSessionToProject(sessionID, projectPath)
}

func (s *Store) projectByPath(path string) (Project, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	projects := s.projectsLocked(s.sessionsLocked(), ProjectSortManual)
	key := pathKey(path)
	for _, project := range projects {
		if pathKey(project.Path) == key {
			return project, nil
		}
	}
	return Project{}, fmt.Errorf("%w: %s", ErrProjectNotFound, path)
}

func (s *Store) findProjectLocked(path string) *projectState {
	index := s.projectIndexLocked(path)
	if index < 0 {
		return nil
	}
	return s.projects[index]
}

func (s *Store) projectIndexLocked(path string) int {
	key := pathKey(path)
	for index, project := range s.projects {
		if pathKey(project.Path) == key {
			return index
		}
	}
	return -1
}

// LastScanTime returns the wall-clock time of the last completed scan.
func (s *Store) LastScanTime() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastScan
}

// LastScanError returns the most recent scan/cache error, if any.
func (s *Store) LastScanError() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastErr
}

func (s *Store) setLastError(err error) {
	if err == nil {
		return
	}
	s.mu.Lock()
	s.lastErr = err
	s.mu.Unlock()
}

type sessionState struct {
	Pinned      bool    `json:"pinned,omitempty"`
	Unread      bool    `json:"unread,omitempty"`
	Archived    bool    `json:"archived,omitempty"`
	Title       *string `json:"title,omitempty"`
	TitleManual bool    `json:"titleManual,omitempty"`
	ProjectPath string  `json:"projectPath,omitempty"`
	Cwd         string  `json:"cwd,omitempty"`
}

type projectState struct {
	Path  string `json:"path"`
	Name  string `json:"name,omitempty"`
	Order int    `json:"order"`
}

type fileState struct {
	Offset      int64                 `json:"offset"`
	Size        int64                 `json:"size"`
	ModTime     int64                 `json:"modTime"`
	HeaderOK    bool                  `json:"headerOk"`
	Invalid     bool                  `json:"invalid,omitempty"`
	Session     Session               `json:"session"`
	UsageByDay  map[string]TokenUsage `json:"usageByDay,omitempty"`
	LastEntryID string                `json:"lastEntryId,omitempty"`
}

func newFileState() *fileState {
	return &fileState{UsageByDay: make(map[string]TokenUsage)}
}

func cloneFileState(state *fileState) *fileState {
	if state == nil {
		return nil
	}
	clone := *state
	clone.UsageByDay = make(map[string]TokenUsage, len(state.UsageByDay))
	for day, usage := range state.UsageByDay {
		clone.UsageByDay[day] = usage
	}
	return &clone
}

type persistedState struct {
	Version  int                      `json:"version"`
	Location string                   `json:"location,omitempty"`
	Files    map[string]*fileState    `json:"files,omitempty"`
	Sessions map[string]*sessionState `json:"sessions,omitempty"`
	Projects []*projectState          `json:"projects,omitempty"`
	Removed  []string                 `json:"removedProjects,omitempty"`
}

func (s *Store) loadState() error {
	data, err := os.ReadFile(s.opts.StatePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var persisted persistedState
	if err := json.Unmarshal(data, &persisted); err != nil {
		return err
	}
	if persisted.Version != stateVersion {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if persisted.Sessions != nil {
		s.states = persisted.Sessions
	}
	if persisted.Projects != nil {
		s.projects = persisted.Projects
	}
	if len(persisted.Removed) > 0 {
		if s.removed == nil {
			s.removed = make(map[string]bool, len(persisted.Removed))
		}
		for _, key := range persisted.Removed {
			if key != "" {
				s.removed[key] = true
			}
		}
	}
	// Usage day keys depend on the store location. If the timezone changed,
	// fall back to a full rescan rather than mixing calendars.
	if persisted.Location == s.opts.Location.String() && persisted.Files != nil {
		for path, state := range persisted.Files {
			if state == nil || state.Session.ID == "" {
				continue
			}
			if state.UsageByDay == nil {
				state.UsageByDay = make(map[string]TokenUsage)
			}
			state.Session.FilePath = path
			s.files[path] = state
		}
	}
	if s.lastScan.IsZero() && len(s.files) > 0 {
		s.lastScan = s.opts.Now()
	}
	return nil
}

func (s *Store) saveState() error {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()

	s.mu.RLock()
	payload := persistedState{
		Version:  stateVersion,
		Location: s.opts.Location.String(),
		Files:    s.files,
		Sessions: s.states,
		Projects: s.projects,
		Removed:  removedKeysLocked(s.removed),
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	s.mu.RUnlock()
	if err != nil {
		return fmt.Errorf("encode session state: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(s.opts.StatePath), 0o755); err != nil {
		return fmt.Errorf("create state dir: %w", err)
	}
	tempPath := s.opts.StatePath + ".tmp"
	if err := os.WriteFile(tempPath, data, 0o644); err != nil {
		return fmt.Errorf("write session state: %w", err)
	}
	defer os.Remove(tempPath)
	if err := os.Rename(tempPath, s.opts.StatePath); err != nil {
		return fmt.Errorf("replace session state: %w", err)
	}
	return nil
}

func validateAbsolutePath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", errors.New("path is required")
	}
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("path must be absolute: %s", path)
	}
	return filepath.Clean(path), nil
}

func projectNameForPath(path string) string {
	base := filepath.Base(filepath.Clean(path))
	if base == "." || base == string(filepath.Separator) || base == "" {
		if volume := filepath.VolumeName(path); volume != "" {
			return volume
		}
		return path
	}
	return base
}

func pathKey(path string) string {
	cleaned := filepath.Clean(path)
	if runtime.GOOS == "windows" {
		cleaned = strings.ToLower(cleaned)
	}
	return cleaned
}

// removedKeysLocked serializes the removed-project tombstones for persistence.
func removedKeysLocked(removed map[string]bool) []string {
	if len(removed) == 0 {
		return nil
	}
	keys := make([]string, 0, len(removed))
	for key := range removed {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func cleanPath(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if !filepath.IsAbs(value) {
		return value
	}
	return filepath.Clean(value)
}
