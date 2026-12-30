// Package bridge provides the local HTTP/SSE API that connects the MyGo
// WebView frontend with the real pi CLI, session index, configuration store
// and memlog process.
package bridge

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"math"
	"mime"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/bdprk/pi-desktop/internal/config"
	"github.com/bdprk/pi-desktop/internal/pi"
	"github.com/bdprk/pi-desktop/internal/session"
)

const (
	defaultAppVersion = "0.1.0"
	maxRequestBody    = 2 << 20
	maxSSEHistory     = 500
	piProbeTTL        = 30 * time.Second
	piGetStateTimeout = 5 * time.Second
	createNoWindow    = 0x08000000

	defaultSessionContextWindow int64 = 200000
)

// WindowActions are the host window callbacks injected by main.go. Keeping
// this as plain functions makes the bridge independent from MyGo.
type WindowActions struct {
	Minimize func()
	Maximize func()
	Restore  func()
	Close    func()
}

// Options configures a bridge Server. A zero Options value uses the real
// default pi agent/session directories.
type Options struct {
	// Assets is the preview frontend filesystem. When nil, PreviewDir or the
	// repository's preview/ directory is used.
	Assets fs.FS
	// PreviewDir is a directory containing index.html, app.js, styles.css and
	// fonts/. It is ignored when Assets is set.
	PreviewDir string

	// AgentDir relocates the pi agent configuration directory. It is ignored
	// when Config or ConfigStore is supplied.
	AgentDir string
	// Config is the pi configuration store. ConfigStore is an alias.
	Config      *config.Store
	ConfigStore *config.Store

	// Sessions is the session index. SessionStore is an alias.
	Sessions     *session.Store
	SessionStore *session.Store

	// Memlog optionally overrides the memlog client.
	Memlog *config.Memlog
	// Version is reported by /api/bootstrap.
	Version string
	// Logger defaults to slog.Default().
	Logger *slog.Logger
	// DisableBackgroundScan keeps an injected session store from being
	// started automatically. It has no effect on a store opened by the
	// bridge itself.
	DisableBackgroundScan bool
	// ScanInterval controls the session store polling period when the bridge
	// opens the store itself.
	ScanInterval time.Duration
}

// Server is the local HTTP/SSE bridge.
type Server struct {
	config   *config.Store
	sessions *session.Store
	memlog   *config.Memlog
	assets   fs.FS

	version   string
	logger    *slog.Logger
	startedAt time.Time

	ctx    context.Context
	cancel context.CancelFunc

	mu       sync.Mutex
	handler  http.Handler
	listener net.Listener
	http     *http.Server
	serveErr chan error

	windowMu sync.RWMutex
	window   WindowActions

	piMu      sync.Mutex
	piCache   PiStatus
	piModels  []DiscoveredModel
	piAt      time.Time
	piProbing bool

	initialScanMu      sync.Mutex
	initialScanStarted bool

	chat *chatManager

	ownsSessions bool
	closeOnce    sync.Once
	closeErr     error
}

// PiStatus is the result of probing the local pi CLI.
type PiStatus struct {
	Found   bool   `json:"found"`
	Path    string `json:"path,omitempty"`
	Version string `json:"version,omitempty"`
	Error   string `json:"error,omitempty"`
}

// DiscoveredModel is one row from `pi --list-models`.
type DiscoveredModel struct {
	Provider     string `json:"provider"`
	ID           string `json:"id"`
	ContextLabel string `json:"contextLabel,omitempty"`
	MaxOutLabel  string `json:"maxOutLabel,omitempty"`
	Thinking     bool   `json:"thinking"`
	Images       bool   `json:"images"`
}

// BootstrapCounts summarizes the bootstrap payload.
type BootstrapCounts struct {
	Sessions   int `json:"sessions"`
	Pinned     int `json:"pinned"`
	Unread     int `json:"unread"`
	Projects   int `json:"projects"`
	Models     int `json:"models"`
	MCPServers int `json:"mcpServers"`
	Extensions int `json:"extensions"`
	Skills     int `json:"skills"`
	Discovered int `json:"discoveredModels"`
}

// BootstrapResponse is returned by GET /api/bootstrap. It intentionally
// exposes only real local data: session metadata, projects, desktop settings,
// configured models, MCP servers, extensions, skills and pi detection status.
type BootstrapResponse struct {
	Sessions         []session.Session       `json:"sessions"`
	Projects         []session.Project       `json:"projects"`
	Settings         *config.DesktopSettings `json:"settings"`
	Models           []config.ModelInfo      `json:"models"`
	MCPServers       []config.MCPServerInfo  `json:"mcpServers"`
	Extensions       []config.ExtensionInfo  `json:"extensions"`
	Skills           []config.SkillInfo      `json:"skills"`
	Pi               PiStatus                `json:"pi"`
	DiscoveredModels []DiscoveredModel       `json:"discoveredModels"`
	Counts           BootstrapCounts         `json:"counts"`
	GeneratedAt      time.Time               `json:"generatedAt"`
	Generation       uint64                  `json:"generation"`
	LastScanAt       time.Time               `json:"lastScanAt,omitempty"`
	Errors           map[string]string       `json:"errors,omitempty"`
	Version          string                  `json:"version"`
}

// ChatRequest is shared by the chat endpoints. The endpoint implementations
// accept several common aliases so the frontend can evolve without breaking
// the bridge.
type ChatRequest struct {
	SessionID      string           `json:"sessionId"`
	SessionIDAlt   string           `json:"session_id"`
	Session        string           `json:"session"`
	ConversationID string           `json:"conversationId"`
	SessionPath    string           `json:"sessionPath"`
	SessionPathAlt string           `json:"session_path"`
	ProjectPath    string           `json:"projectPath"`
	ProjectPathAlt string           `json:"project_path"`
	Cwd            string           `json:"cwd"`
	Message        string           `json:"message"`
	Text           string           `json:"text"`
	Prompt         string           `json:"prompt"`
	Model          string           `json:"model"`
	ModelID        string           `json:"modelId"`
	Provider       string           `json:"provider"`
	Thinking       string           `json:"thinking"`
	ThinkingLevel  string           `json:"thinkingLevel"`
	ToolPreset     string           `json:"toolPreset"`
	Codemode       *bool            `json:"codemode"`
	Skills         []string         `json:"skills"`
	SelectedSkills []string         `json:"selectedSkills"`
	Images         []map[string]any `json:"images"`
	// StreamingBehavior is "steer" or "followUp" for /api/chat/send.
	StreamingBehavior string `json:"streamingBehavior"`
	SubmissionID      string `json:"submissionId"`
	EntryID           string `json:"entryId"`
	EntryIDAlt        string `json:"entry_id"`
}

type pathRequest struct {
	Path           string `json:"path"`
	File           string `json:"file"`
	FilePath       string `json:"filePath"`
	FilePathAlt    string `json:"file_path"`
	AbsolutePath   string `json:"absolutePath"`
	AbsoluteAlt    string `json:"absolute_path"`
	ProjectPath    string `json:"projectPath"`
	ProjectPathAlt string `json:"project_path"`
	Folder         string `json:"folder"`
	Dir            string `json:"dir"`
	Directory      string `json:"directory"`
}

func (r pathRequest) value(preferFile bool) string {
	if preferFile {
		return firstNonEmpty(
			r.FilePath,
			r.FilePathAlt,
			r.File,
			r.AbsolutePath,
			r.AbsoluteAlt,
			r.Path,
			r.ProjectPath,
			r.ProjectPathAlt,
			r.Folder,
			r.Dir,
			r.Directory,
		)
	}
	return firstNonEmpty(
		r.ProjectPath,
		r.ProjectPathAlt,
		r.Path,
		r.AbsolutePath,
		r.AbsoluteAlt,
		r.Folder,
		r.Dir,
		r.Directory,
		r.File,
		r.FilePath,
		r.FilePathAlt,
	)
}

func (r ChatRequest) sessionID() string {
	return firstNonEmpty(r.SessionID, r.SessionIDAlt, r.Session, r.ConversationID)
}

func (r ChatRequest) sessionPath() string {
	return firstNonEmpty(r.SessionPath, r.SessionPathAlt)
}

func (r ChatRequest) projectPath() string {
	return firstNonEmpty(r.ProjectPath, r.ProjectPathAlt)
}

func (r ChatRequest) messageText() string {
	for _, value := range []string{r.Message, r.Text, r.Prompt} {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func (r ChatRequest) entryID() string {
	return firstNonEmpty(r.EntryID, r.EntryIDAlt)
}

func (r ChatRequest) modelRef() string {
	if strings.TrimSpace(r.Model) != "" {
		return strings.TrimSpace(r.Model)
	}
	if strings.TrimSpace(r.Provider) != "" && strings.TrimSpace(r.ModelID) != "" {
		return strings.TrimSpace(r.Provider) + "/" + strings.TrimSpace(r.ModelID)
	}
	return strings.TrimSpace(r.ModelID)
}

func (r ChatRequest) modelProviderAndID() (string, string) {
	provider := strings.TrimSpace(r.Provider)
	modelID := strings.TrimSpace(r.ModelID)
	if provider != "" && modelID != "" {
		if idx := strings.Index(modelID, "/"); idx > 0 {
			if strings.EqualFold(modelID[:idx], provider) {
				modelID = modelID[idx+1:]
			}
		}
		return provider, modelID
	}
	ref := strings.TrimSpace(r.Model)
	if ref == "" {
		ref = modelID
	}
	if idx := strings.Index(ref, "/"); idx > 0 {
		if provider == "" {
			provider = strings.TrimSpace(ref[:idx])
		}
		if modelID == "" {
			modelID = strings.TrimSpace(ref[idx+1:])
		}
	} else if modelID == "" {
		modelID = ref
	}
	return provider, modelID
}

func (r ChatRequest) thinkingLevel() string {
	value := strings.ToLower(firstNonEmpty(r.Thinking, r.ThinkingLevel))
	switch value {
	case "ultra":
		return "max"
	case "off", "minimal", "low", "medium", "high", "xhigh", "max":
		return value
	default:
		return value
	}
}

// New creates a bridge server. It opens the real default config/session
// stores unless explicit stores are supplied.
func New(opts Options) (*Server, error) {
	cfg := opts.Config
	if cfg == nil {
		cfg = opts.ConfigStore
	}
	if cfg == nil {
		cfg = config.NewStore(opts.AgentDir)
	}

	sessions := opts.Sessions
	if sessions == nil {
		sessions = opts.SessionStore
	}
	ownsSessions := false
	if sessions == nil {
		store, err := session.NewStore(session.StoreOptions{ScanInterval: opts.ScanInterval})
		if err != nil {
			return nil, fmt.Errorf("open session store: %w", err)
		}
		sessions = store
		ownsSessions = true
	}

	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}
	version := strings.TrimSpace(opts.Version)
	if version == "" {
		version = defaultAppVersion
	}

	assets, err := resolveAssets(opts)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	s := &Server{
		config:       cfg,
		sessions:     sessions,
		memlog:       opts.Memlog,
		assets:       assets,
		version:      version,
		logger:       logger,
		startedAt:    time.Now(),
		ctx:          ctx,
		cancel:       cancel,
		ownsSessions: ownsSessions,
	}
	s.chat = newChatManager(ctx, s)
	s.handler = s.routes()

	if !opts.DisableBackgroundScan || ownsSessions {
		sessions.Start(ctx)
	}
	return s, nil
}

// NewServer is an alias for New.
func NewServer(opts Options) (*Server, error) { return New(opts) }

// Start binds 127.0.0.1:0 and serves the API until Close or Shutdown. It
// returns the base URL that WindowOptions.URL should load.
func (s *Server) Start() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.http != nil {
		return "", errors.New("bridge server already started")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", fmt.Errorf("listen on 127.0.0.1:0: %w", err)
	}
	httpServer := &http.Server{
		Handler:           s.handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	s.listener = listener
	s.http = httpServer
	s.serveErr = make(chan error, 1)
	go func() {
		err := httpServer.Serve(listener)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.logger.Error("bridge http server stopped", "error", err)
			select {
			case s.serveErr <- err:
			default:
			}
		}
	}()
	return "http://" + listener.Addr().String() + "/", nil
}

// StartServer is a convenience constructor that opens and starts a server.
func StartServer(opts Options) (*Server, error) {
	server, err := New(opts)
	if err != nil {
		return nil, err
	}
	if _, err := server.Start(); err != nil {
		_ = server.Close()
		return nil, err
	}
	return server, nil
}

// URL returns the current loopback base URL, including the trailing slash.
func (s *Server) URL() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listener == nil {
		return ""
	}
	return "http://" + s.listener.Addr().String() + "/"
}

// Addr returns the listening TCP address.
func (s *Server) Addr() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listener == nil {
		return ""
	}
	return s.listener.Addr().String()
}

// SetWindowActions injects the native window control callbacks.
func (s *Server) SetWindowActions(actions WindowActions) {
	s.windowMu.Lock()
	s.window = actions
	s.windowMu.Unlock()
}

// SetWindowController is an alias for SetWindowActions.
func (s *Server) SetWindowController(actions WindowActions) { s.SetWindowActions(actions) }

// Handler returns the HTTP handler, useful for httptest-based checks.
func (s *Server) Handler() http.Handler { return s.handler }

// Close stops the HTTP server, the pi child process and an owned session
// store. It is safe to call more than once.
func (s *Server) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	return s.Shutdown(ctx)
}

// Shutdown stops the bridge with a caller-supplied context.
func (s *Server) Shutdown(ctx context.Context) error {
	s.closeOnce.Do(func() {
		s.cancel()
		s.chat.Close()
		s.mu.Lock()
		httpServer := s.http
		s.mu.Unlock()
		if httpServer != nil {
			if err := httpServer.Shutdown(ctx); err != nil && !errors.Is(err, context.Canceled) {
				s.closeErr = err
			}
		}
		if s.ownsSessions {
			if err := s.sessions.Close(); err != nil && s.closeErr == nil {
				s.closeErr = err
			}
		}
	})
	return s.closeErr
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/bootstrap", s.handleBootstrap)
	mux.HandleFunc("GET /api/heatmap", s.handleHeatmap)
	mux.HandleFunc("GET /api/update/check", s.handleUpdateCheck)
	mux.HandleFunc("POST /api/update/download", s.handleUpdateDownload)
	mux.HandleFunc("POST /api/update/install", s.handleUpdateInstall)

	mux.HandleFunc("GET /api/sessions", s.handleSessions)
	mux.HandleFunc("POST /api/sessions/action", s.handleSessionAction)
	mux.HandleFunc("GET /api/sessions/detail", s.handleSessionDetail)
	mux.HandleFunc("POST /api/sessions/summarize", s.handleSessionSummarize)
	mux.HandleFunc("GET /api/workspace/diff", s.handleWorkspaceDiff)
	mux.HandleFunc("GET /api/projects", s.handleProjects)
	mux.HandleFunc("POST /api/projects", s.handleProjectCreate)
	mux.HandleFunc("DELETE /api/projects", s.handleProjectDelete)
	mux.HandleFunc("POST /api/projects/open", s.handleProjectOpen)
	mux.HandleFunc("POST /api/files/reveal", s.handleFileReveal)
	mux.HandleFunc("POST /api/files/open", s.handleFileOpen)
	mux.HandleFunc("POST /api/files/image", s.handleFileImage)
	mux.HandleFunc("POST /api/dialog/folder", s.handleFolderDialog)

	mux.HandleFunc("GET /api/models", s.handleModels)
	mux.HandleFunc("POST /api/models", s.handleModelCreate)
	mux.HandleFunc("DELETE /api/models", s.handleModelDelete)
	mux.HandleFunc("GET /api/mcp", s.handleMCP)
	mux.HandleFunc("POST /api/mcp/test", s.handleMCPTest)
	mux.HandleFunc("POST /api/mcp/login", NewMCPLoginHandler())
	mux.HandleFunc("POST /api/auth/login", NewAuthLoginHandler())
	mux.HandleFunc("GET /api/extensions", s.handleExtensions)
	mux.HandleFunc("GET /api/skills", s.handleSkills)

	mux.HandleFunc("GET /api/settings", s.handleSettingsGet)
	mux.HandleFunc("PUT /api/settings", s.handleSettingsPut)

	mux.HandleFunc("GET /api/memlog/search", s.handleMemlogSearch)
	mux.HandleFunc("POST /api/memlog/sleep", s.handleMemlogSleep)

	mux.HandleFunc("POST /api/chat/send", s.handleChatSend)
	mux.HandleFunc("POST /api/chat/followup", s.handleChatFollowUp)
	mux.HandleFunc("POST /api/chat/steer", s.handleChatSteer)
	mux.HandleFunc("POST /api/chat/queue/clear", s.handleChatQueueClear)
	mux.HandleFunc("POST /api/chat/abort", s.handleChatAbort)
	mux.HandleFunc("POST /api/chat/fork", s.handleChatFork)
	mux.HandleFunc("POST /api/chat/ui/reply", s.handleChatUIReply)
	mux.HandleFunc("GET /api/chat/stream", s.handleChatStream)
	mux.HandleFunc("GET /api/chat/status", s.handleChatStatus)

	mux.HandleFunc("POST /api/window/minimize", s.handleWindowAction("minimize"))
	mux.HandleFunc("POST /api/window/maximize", s.handleWindowAction("maximize"))
	mux.HandleFunc("POST /api/window/restore", s.handleWindowAction("restore"))
	mux.HandleFunc("POST /api/window/close", s.handleWindowAction("close"))

	mux.HandleFunc("/", s.handleStatic)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	status := PiStatus{}
	if executable, err := pi.ResolveExecutable(); err == nil {
		status.Found = true
		status.Path = executable
	} else {
		status.Error = err.Error()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"url":       s.URL(),
		"version":   s.version,
		"startedAt": s.startedAt,
		"pi":        status,
	})
}

func (s *Server) handleBootstrap(w http.ResponseWriter, r *http.Request) {
	s.ensureInitialScan(r.Context())
	snapshot := s.sessions.Snapshot()

	var (
		wg          sync.WaitGroup
		settings    *config.DesktopSettings
		settingsErr error
		models      []config.ModelInfo
		modelsErr   error
		mcpServers  []config.MCPServerInfo
		mcpErr      error
		extensions  []config.ExtensionInfo
		extErr      error
		skills      []config.SkillInfo
		skillsErr   error
	)
	wg.Add(5)
	go func() {
		defer wg.Done()
		settings, settingsErr = s.config.LoadDesktopSettings()
	}()
	go func() {
		defer wg.Done()
		models, modelsErr = s.config.ListModels()
	}()
	go func() {
		defer wg.Done()
		mcpServers, mcpErr = s.config.ListMCPServers()
	}()
	go func() {
		defer wg.Done()
		extensions, extErr = s.config.ListExtensions()
	}()
	go func() {
		defer wg.Done()
		skills, skillsErr = s.config.ListSkills()
	}()

	force := r.URL.Query().Get("refresh") == "1" || strings.EqualFold(r.URL.Query().Get("refresh"), "true")
	piStatus, discovered := s.cachedPi(r.Context(), force)
	wg.Wait()

	if settings == nil {
		settings = config.DefaultDesktopSettings()
	}
	models = nonNil(models)
	mcpServers = nonNil(mcpServers)
	extensions = nonNil(extensions)
	skills = nonNil(skills)
	discovered = nonNil(discovered)

	errs := map[string]string{}
	if settingsErr != nil {
		errs["settings"] = settingsErr.Error()
	}
	if modelsErr != nil {
		errs["models"] = modelsErr.Error()
	}
	if mcpErr != nil {
		errs["mcpServers"] = mcpErr.Error()
	}
	if extErr != nil {
		errs["extensions"] = extErr.Error()
	}
	if skillsErr != nil {
		errs["skills"] = skillsErr.Error()
	}
	if err := s.sessions.LastScanError(); err != nil {
		errs["sessions"] = err.Error()
	}
	if len(errs) == 0 {
		errs = nil
	}

	pinned := 0
	for _, item := range snapshot.Sessions {
		if item.Pinned {
			pinned++
		}
	}
	response := BootstrapResponse{
		Sessions:         snapshot.Sessions,
		Projects:         snapshot.Projects,
		Settings:         settings,
		Models:           models,
		MCPServers:       mcpServers,
		Extensions:       extensions,
		Skills:           skills,
		Pi:               piStatus,
		DiscoveredModels: discovered,
		Counts: BootstrapCounts{
			Sessions:   len(snapshot.Sessions),
			Pinned:     pinned,
			Unread:     s.sessions.UnreadCount(),
			Projects:   len(snapshot.Projects),
			Models:     len(models),
			MCPServers: len(mcpServers),
			Extensions: len(extensions),
			Skills:     len(skills),
			Discovered: len(discovered),
		},
		GeneratedAt: snapshot.GeneratedAt,
		Generation:  snapshot.Generation,
		LastScanAt:  s.sessions.LastScanTime(),
		Errors:      errs,
		Version:     s.version,
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) ensureInitialScan(ctx context.Context) {
	if s == nil || s.sessions == nil {
		return
	}
	if !s.sessions.LastScanTime().IsZero() {
		return
	}
	s.initialScanMu.Lock()
	if s.initialScanStarted || !s.sessions.LastScanTime().IsZero() {
		s.initialScanMu.Unlock()
		return
	}
	s.initialScanStarted = true
	s.initialScanMu.Unlock()

	// Never block the first paint on a cold session index. Large histories can
	// take tens of seconds to scan; the frontend polls /api/sessions while the
	// scan runs in the background.
	base := s.ctx
	if base == nil {
		base = context.Background()
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		scanCtx, cancel := context.WithTimeout(base, 30*time.Second)
		defer cancel()
		if err := s.sessions.Refresh(scanCtx); err != nil {
			s.initialScanMu.Lock()
			s.initialScanStarted = false
			s.initialScanMu.Unlock()
			if s.logger != nil {
				s.logger.Warn("initial session scan failed", "error", err)
			}
			return
		}
		if s.chat != nil {
			s.chat.publishBridge("sessions_updated", map[string]any{
				"generatedAt": s.sessions.Snapshot().GeneratedAt,
				"generation":  s.sessions.Snapshot().Generation,
			})
		}
	}()

	// Give tiny local histories a short grace period so the first response is
	// still useful, but do not make the UI wait for a full 30s crawl.
	timer := time.NewTimer(900 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
	case <-ctx.Done():
	}
}

func (s *Server) handleHeatmap(w http.ResponseWriter, r *http.Request) {
	rangeValue := r.URL.Query().Get("range")
	heatRange, err := session.ParseHeatmapRange(rangeValue)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.sessions.Heatmap(heatRange))
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	s.ensureInitialScan(r.Context())
	snapshot := s.sessions.Snapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"sessions":      nonNil(snapshot.Sessions),
		"projects":      nonNil(snapshot.Projects),
		"generatedAt":   snapshot.GeneratedAt,
		"generation":    snapshot.Generation,
		"unreadCount":   s.sessions.UnreadCount(),
		"lastScanAt":    s.sessions.LastScanTime(),
		"lastScanError": errorString(s.sessions.LastScanError()),
	})
}

// sessionToolCall mirrors the content-block toolCall entries persisted by pi.
type sessionToolCall struct {
	Type      string         `json:"type"`
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

// sessionDetailTurn is one frontend conversation turn reconstructed from a
// session JSONL file. It matches the shape rendered by preview/app.js.
type sessionDetailTurn struct {
	ID               string                `json:"id"`
	EntryID          string                `json:"entryId"`
	AssistantEntryID string                `json:"assistantEntryId"`
	Anchor           string                `json:"anchor"`
	Duration         string                `json:"duration"`
	User             string                `json:"user"`
	Thinking         string                `json:"thinking"`
	Tools            []sessionToolCall     `json:"tools"`
	Reply            string                `json:"reply"`
	Files            []session.ChangedFile `json:"files"`
	Images           []map[string]any      `json:"images"`
	Pending          bool                  `json:"pending"`
}

// sessionDetailResponse is the payload returned by GET /api/sessions/detail.
type sessionDetailResponse struct {
	SessionID      string                `json:"sessionId"`
	Cwd            string                `json:"cwd"`
	Model          string                `json:"model,omitempty"`
	Provider       string                `json:"provider,omitempty"`
	ContextWindow  int64                 `json:"contextWindow"`
	ContextTokens  int64                 `json:"contextTokens"`
	ContextPct     float64               `json:"contextPct"`
	TotalTokens    int64                 `json:"totalTokens"`
	CacheHit       float64               `json:"cacheHit"`
	Turns          []sessionDetailTurn   `json:"turns"`
	Files          []session.ChangedFile `json:"files"`
	HasMore        bool                  `json:"hasMore"`
	NextBefore     string                `json:"nextBefore,omitempty"`
	TotalTurnCount int                   `json:"totalTurnCount"`
}

func (s *Server) handleSessionDetail(w http.ResponseWriter, r *http.Request) {
	s.ensureInitialScan(r.Context())
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	item, ok := s.sessions.Session(id)
	if !ok {
		writeError(w, http.StatusNotFound, "session not found: "+id)
		return
	}
	detail, err := loadSessionDetail(item.FilePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "read session history: "+err.Error())
		return
	}
	allTurns := detail.Turns
	limit := parsePositiveQueryInt(r, "limit", 20, 100)
	before := strings.TrimSpace(r.URL.Query().Get("before"))
	start := 0
	end := len(allTurns)
	if before != "" {
		beforeIndex := -1
		for index, turn := range allTurns {
			if turn.EntryID == before || turn.ID == before || turn.AssistantEntryID == before {
				beforeIndex = index
				break
			}
		}
		switch {
		case beforeIndex < 0:
			writeError(w, http.StatusBadRequest, "before cursor not found: "+before)
			return
		case beforeIndex == 0:
			end = 0
		default:
			end = beforeIndex
			start = maxInt(0, end-limit)
		}
	} else {
		start = maxInt(0, len(allTurns)-limit)
	}
	turns := allTurns[start:end]
	hasMore := start > 0
	nextBefore := ""
	if hasMore && len(turns) > 0 {
		nextBefore = firstNonEmpty(turns[0].EntryID, turns[0].ID)
	}
	turns = truncateSessionDetailTurns(turns)
	cwd := firstNonEmpty(item.Cwd, item.ProjectPath)
	contextWindow := s.resolveSessionContextWindow(detail.Provider, detail.Model)
	var (
		contextPct    float64
		contextTokens int64
		totalTokens   int64
		cacheHit      float64
	)
	if detail.LastAssistantUsage != nil {
		usage := *detail.LastAssistantUsage
		totalTokens = usage.TotalTokens
		contextTokens = usage.InputTokens + usage.CacheReadTokens + usage.CacheWriteTokens
		if contextTokens <= 0 {
			contextTokens = totalTokens
		}
		cacheHit = usage.CacheHitRate()
		if contextWindow > 0 {
			contextPct = roundPercentage(float64(contextTokens) / float64(contextWindow) * 100)
		}
	}
	if len(turns) > 0 && strings.TrimSpace(item.Name) == "" && !item.TitleManual {
		s.maybeGenerateTitle(item.ID, allTurns[0].User, allTurns[0].Reply)
	}
	var files []session.ChangedFile
	if r.URL.Query().Get("includeFiles") == "1" {
		diff, err := workspaceDiff(r.Context(), cwd)
		if err == nil && diff != nil {
			files = diff.Files
		}
	}
	response := sessionDetailResponse{
		SessionID:      item.ID,
		Cwd:            cwd,
		Model:          detail.Model,
		Provider:       detail.Provider,
		ContextWindow:  contextWindow,
		ContextTokens:  contextTokens,
		ContextPct:     contextPct,
		TotalTokens:    totalTokens,
		CacheHit:       cacheHit,
		Turns:          turns,
		Files:          nonNil(files),
		HasMore:        hasMore,
		NextBefore:     nextBefore,
		TotalTurnCount: len(allTurns),
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleSessionSummarize(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SessionID     string `json:"sessionId"`
		User          string `json:"user"`
		Reply         string `json:"reply"`
		UserText      string `json:"userText"`
		Assistant     string `json:"assistant"`
		AssistantText string `json:"assistantText"`
		Model         string `json:"model"`
		ModelID       string `json:"modelId"`
		Provider      string `json:"provider"`
	}
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	sessionID := strings.TrimSpace(req.SessionID)
	if sessionID == "" {
		writeError(w, http.StatusBadRequest, "sessionId is required")
		return
	}
	userText := strings.TrimSpace(firstNonEmpty(req.User, req.UserText))
	assistantText := strings.TrimSpace(firstNonEmpty(req.Reply, req.AssistantText, req.Assistant))

	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	if s.sessions != nil {
		if _, ok := s.sessions.Session(sessionID); !ok && (userText == "" || assistantText == "") {
			s.refreshSessionsBounded(ctx, 1200*time.Millisecond)
		}
		if item, ok := s.sessions.Session(sessionID); ok {
			if userText == "" || assistantText == "" {
				if detail, err := loadSessionDetail(item.FilePath); err == nil {
					for _, turn := range detail.Turns {
						if userText == "" && strings.TrimSpace(turn.User) != "" {
							userText = strings.TrimSpace(turn.User)
						}
						if assistantText == "" && strings.TrimSpace(turn.Reply) != "" {
							assistantText = strings.TrimSpace(turn.Reply)
						}
						if userText != "" && assistantText != "" {
							break
						}
					}
				}
			}
			if userText == "" {
				userText = strings.TrimSpace(item.FirstMessage)
			}
		}
	}

	preferredModel := strings.TrimSpace(req.Model)
	if preferredModel == "" && strings.TrimSpace(req.Provider) != "" && strings.TrimSpace(req.ModelID) != "" {
		preferredModel = strings.TrimSpace(req.Provider) + "/" + strings.TrimSpace(req.ModelID)
	}
	if preferredModel == "" {
		preferredModel = strings.TrimSpace(req.ModelID)
	}
	title := s.summarizeSessionTitleWithModel(ctx, sessionID, userText, assistantText, preferredModel)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"sessionId": sessionID,
		"title":     title,
	})
}

func (s *Server) handleWorkspaceDiff(w http.ResponseWriter, r *http.Request) {
	cwd := strings.TrimSpace(r.URL.Query().Get("cwd"))
	if cwd == "" {
		writeError(w, http.StatusBadRequest, "cwd is required")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	summary, err := workspaceDiff(ctx, cwd)
	if err != nil || summary == nil {
		payload := map[string]any{"files": []map[string]any{}}
		if err != nil {
			payload["error"] = err.Error()
		}
		writeJSON(w, http.StatusOK, payload)
		return
	}
	type workspaceDiffFile struct {
		Path      string `json:"path"`
		Additions int    `json:"additions"`
		Deletions int    `json:"deletions"`
		Diff      string `json:"diff"`
		Status    string `json:"status,omitempty"`
	}
	files := make([]workspaceDiffFile, 0, len(summary.Files))
	for _, f := range summary.Files {
		files = append(files, workspaceDiffFile{
			Path:      f.Path,
			Additions: f.Additions,
			Deletions: f.Deletions,
			Diff:      f.Patch,
			Status:    f.Status,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"files":        files,
		"filesChanged": summary.FilesChanged,
		"additions":    summary.Additions,
		"deletions":    summary.Deletions,
		"repoRoot":     summary.RepoRoot,
	})
}

type sessionAssistantUsage struct {
	Input       int64 `json:"input"`
	Output      int64 `json:"output"`
	CacheRead   int64 `json:"cacheRead"`
	CacheWrite  int64 `json:"cacheWrite"`
	TotalTokens int64 `json:"totalTokens"`
}

func (u sessionAssistantUsage) tokenUsage() session.TokenUsage {
	total := u.TotalTokens
	if total <= 0 {
		total = u.Input + u.Output + u.CacheRead + u.CacheWrite
	}
	return session.TokenUsage{
		InputTokens:      u.Input,
		OutputTokens:     u.Output,
		CacheReadTokens:  u.CacheRead,
		CacheWriteTokens: u.CacheWrite,
		TotalTokens:      total,
	}
}

type loadedSessionDetail struct {
	Turns              []sessionDetailTurn
	LastAssistantUsage *session.TokenUsage
	Model              string
	Provider           string
}

// loadSessionTurns parses the user/assistant history of one session JSONL file
// and converts it into the frontend conversation.turns structure.
func loadSessionTurns(filePath string) ([]sessionDetailTurn, error) {
	detail, err := loadSessionDetail(filePath)
	if err != nil {
		return nil, err
	}
	return detail.Turns, nil
}

func loadSessionDetail(filePath string) (loadedSessionDetail, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return loadedSessionDetail{}, err
	}
	defer file.Close()

	var detail loadedSessionDetail
	current := sessionDetailTurn{}
	haveTurn := false
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var entry struct {
			Type      string `json:"type"`
			ID        string `json:"id"`
			Timestamp string `json:"timestamp"`
			Provider  string `json:"provider"`
			Model     string `json:"model"`
			ModelID   string `json:"modelId"`
			Message   *struct {
				Role      string                 `json:"role"`
				Content   json.RawMessage        `json:"content"`
				Timestamp int64                  `json:"timestamp"`
				Model     string                 `json:"model"`
				Provider  string                 `json:"provider"`
				Usage     *sessionAssistantUsage `json:"usage"`
			} `json:"message"`
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}
		if entry.Type == "session" {
			continue
		}
		if entry.Type == "model_change" {
			if provider := strings.TrimSpace(entry.Provider); provider != "" {
				detail.Provider = provider
			}
			if model := strings.TrimSpace(firstNonEmpty(entry.ModelID, entry.Model)); model != "" {
				detail.Model = model
			}
			continue
		}
		if entry.Type != "message" || entry.Message == nil {
			continue
		}
		role := entry.Message.Role
		if role != "user" && role != "assistant" {
			continue
		}
		text := messageText(entry.Message.Content)
		thinking := messageThinking(entry.Message.Content)
		toolCalls := messageToolCalls(entry.Message.Content)
		switch role {
		case "user":
			if haveTurn {
				detail.Turns = append(detail.Turns, current)
			}
			current = sessionDetailTurn{
				ID:       entry.ID,
				EntryID:  entry.ID,
				Anchor:   text,
				User:     text,
				Thinking: "",
				Tools:    []sessionToolCall{},
				Reply:    "",
				Files:    []session.ChangedFile{},
				Images:   messageImages(entry.Message.Content),
				Pending:  false,
			}
			haveTurn = true
		case "assistant":
			detail.LastAssistantUsage = nil
			if entry.Message.Usage != nil {
				usage := entry.Message.Usage.tokenUsage()
				detail.LastAssistantUsage = &usage
			}
			if provider := strings.TrimSpace(entry.Message.Provider); provider != "" {
				detail.Provider = provider
			}
			if model := strings.TrimSpace(entry.Message.Model); model != "" {
				detail.Model = model
			}
			if !haveTurn {
				current = sessionDetailTurn{
					ID:      entry.ID,
					EntryID: "",
					Anchor:  text,
					User:    "",
					Tools:   []sessionToolCall{},
					Reply:   "",
					Files:   []session.ChangedFile{},
					Images:  []map[string]any{},
					Pending: false,
				}
				haveTurn = true
			}
			current.AssistantEntryID = entry.ID
			current.Thinking += thinking
			current.Tools = append(current.Tools, toolCalls...)
			current.Reply += text
		}
	}
	if haveTurn {
		detail.Turns = append(detail.Turns, current)
	}
	return detail, scanner.Err()
}

func (s *Server) resolveSessionContextWindow(provider, model string) int64 {
	if s == nil || s.config == nil {
		return defaultSessionContextWindow
	}
	models, err := s.config.ListModels()
	if err != nil {
		return defaultSessionContextWindow
	}
	if window := matchingModelContextWindow(models, provider, model); window > 0 {
		return window
	}
	return defaultSessionContextWindow
}

func matchingModelContextWindow(models []config.ModelInfo, provider, model string) int64 {
	provider = strings.TrimSpace(provider)
	model = strings.TrimSpace(model)
	if model == "" {
		return 0
	}
	find := func(wantProvider, wantModel string) int64 {
		for _, item := range models {
			if item.ContextWindow <= 0 {
				continue
			}
			if wantProvider != "" && !strings.EqualFold(item.Provider, wantProvider) {
				continue
			}
			if !strings.EqualFold(strings.TrimSpace(item.ID), wantModel) {
				continue
			}
			return item.ContextWindow
		}
		return 0
	}
	if provider != "" {
		if window := find(provider, model); window > 0 {
			return window
		}
		prefix := provider + "/"
		if strings.HasPrefix(strings.ToLower(model), strings.ToLower(prefix)) {
			if window := find(provider, model[len(prefix):]); window > 0 {
				return window
			}
		}
	}
	if index := strings.Index(model, "/"); index > 0 && index < len(model)-1 {
		if window := find(model[:index], model[index+1:]); window > 0 {
			return window
		}
	}
	if provider == "" {
		return find("", model)
	}
	return 0
}

func roundPercentage(value float64) float64 {
	return math.Round(value*100) / 100
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func parsePositiveQueryInt(r *http.Request, key string, fallback, maxValue int) int {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	if maxValue > 0 && value > maxValue {
		return maxValue
	}
	return value
}

const (
	maxSessionDetailReplyRunes    = 40000
	maxSessionDetailThinkingRunes = 20000
	maxSessionDetailAnchorRunes   = 4000
	maxSessionDetailToolArgBytes  = 8000
	maxSessionDetailImages        = 8
	maxSessionDetailImageURLLen   = 8 * 1024 * 1024
)

func truncateSessionDetailTurns(turns []sessionDetailTurn) []sessionDetailTurn {
	out := make([]sessionDetailTurn, len(turns))
	for index, turn := range turns {
		turn.Reply = truncateString(turn.Reply, maxSessionDetailReplyRunes)
		turn.Thinking = truncateString(turn.Thinking, maxSessionDetailThinkingRunes)
		turn.Anchor = truncateString(turn.Anchor, maxSessionDetailAnchorRunes)
		turn.User = truncateString(turn.User, maxSessionDetailReplyRunes)
		if len(turn.Images) > maxSessionDetailImages {
			turn.Images = turn.Images[:maxSessionDetailImages]
		}
		if len(turn.Images) > 0 {
			images := make([]map[string]any, 0, len(turn.Images))
			for _, image := range turn.Images {
				if rawURL, _ := image["url"].(string); len(rawURL) > maxSessionDetailImageURLLen {
					continue
				}
				images = append(images, image)
			}
			turn.Images = images
		}
		if len(turn.Tools) > 0 {
			tools := make([]sessionToolCall, len(turn.Tools))
			copy(tools, turn.Tools)
			for toolIndex := range tools {
				if data, err := json.Marshal(tools[toolIndex].Arguments); err == nil && len(data) > maxSessionDetailToolArgBytes {
					tools[toolIndex].Arguments = map[string]any{
						"_truncated": true,
						"preview":    truncateString(string(data), maxSessionDetailToolArgBytes),
					}
				}
			}
			turn.Tools = tools
		}
		out[index] = turn
	}
	return out
}

func messageText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return strings.TrimSpace(text)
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
			parts = append(parts, strings.TrimSpace(block.Text))
		}
	}
	return strings.Join(parts, "\n")
}

func messageThinking(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var blocks []struct {
		Type     string `json:"type"`
		Thinking string `json:"thinking"`
		Text     string `json:"text"`
	}
	if err := json.Unmarshal(raw, &blocks); err != nil {
		return ""
	}
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		if block.Type == "thinking" {
			if value := strings.TrimSpace(block.Thinking); value != "" {
				parts = append(parts, value)
			}
		}
	}
	return strings.Join(parts, "\n")
}

func messageToolCalls(raw json.RawMessage) []sessionToolCall {
	if len(raw) == 0 {
		return nil
	}
	var blocks []struct {
		Type       string         `json:"type"`
		ID         string         `json:"id"`
		Name       string         `json:"name"`
		ToolName   string         `json:"toolName"`
		ToolCallID string         `json:"toolCallId"`
		Arguments  map[string]any `json:"arguments"`
	}
	if err := json.Unmarshal(raw, &blocks); err != nil {
		return nil
	}
	calls := make([]sessionToolCall, 0, len(blocks))
	for _, block := range blocks {
		if block.Type != "toolCall" && block.Type != "tool_call" {
			continue
		}
		name := block.Name
		if name == "" {
			name = block.ToolName
		}
		id := block.ID
		if id == "" {
			id = block.ToolCallID
		}
		calls = append(calls, sessionToolCall{
			Type:      "toolCall",
			ID:        id,
			Name:      name,
			Arguments: block.Arguments,
		})
	}
	return calls
}

func (s *Server) handleSessionAction(w http.ResponseWriter, r *http.Request) {
	s.ensureInitialScan(r.Context())
	var req struct {
		Action       string `json:"action"`
		Op           string `json:"op"`
		Type         string `json:"type"`
		SessionID    string `json:"sessionId"`
		SessionID2   string `json:"session_id"`
		ID           string `json:"id"`
		Title        string `json:"title"`
		Name         string `json:"name"`
		Value        string `json:"value"`
		ProjectPath  string `json:"projectPath"`
		ProjectPath2 string `json:"project_path"`
		ProjectID    string `json:"projectId"`
		Pinned       *bool  `json:"pinned"`
		Unread       *bool  `json:"unread"`
		Archived     *bool  `json:"archived"`
	}
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	sessionID := firstNonEmpty(req.SessionID, req.SessionID2, req.ID)
	if sessionID == "" {
		writeError(w, http.StatusBadRequest, "sessionId is required")
		return
	}
	action := strings.ToLower(strings.TrimSpace(firstNonEmpty(req.Action, req.Op, req.Type)))
	if action == "" {
		switch {
		case req.Pinned != nil:
			action = "pin"
		case req.Unread != nil:
			action = "unread"
		case req.Archived != nil:
			action = "archive"
		}
	}
	var err error
	switch action {
	case "pin", "setpinned":
		value := true
		if req.Pinned != nil {
			value = *req.Pinned
		}
		err = s.sessions.SetPinned(sessionID, value)
	case "unpin":
		err = s.sessions.SetPinned(sessionID, false)
	case "unread", "markunread":
		value := true
		if req.Unread != nil {
			value = *req.Unread
		}
		err = s.sessions.SetUnread(sessionID, value)
	case "read", "markread":
		err = s.sessions.SetUnread(sessionID, false)
	case "archive":
		value := true
		if req.Archived != nil {
			value = *req.Archived
		}
		err = s.sessions.SetArchived(sessionID, value)
	case "unarchive":
		err = s.sessions.SetArchived(sessionID, false)
	case "delete", "remove":
		err = s.sessions.DeleteSession(sessionID)
	case "rename", "title":
		title := firstNonEmpty(req.Title, req.Name, req.Value)
		err = s.sessions.RenameSessionManual(sessionID, title)
		if err == nil && strings.TrimSpace(title) != "" {
			titleGenMu.Lock()
			titleAppliedAt[sessionID] = time.Now()
			titleGenMu.Unlock()
		}
	case "assign", "move", "setproject", "move_to_project", "assign_project":
		err = s.sessions.AssignSessionToProject(sessionID, firstNonEmpty(req.ProjectPath, req.ProjectPath2, req.ProjectID))
	default:
		writeError(w, http.StatusBadRequest, fmt.Sprintf("unsupported session action %q", action))
		return
	}
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if action == "delete" || action == "remove" {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": "delete"})
		return
	}
	item, _ := s.sessions.Session(sessionID)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"action":  action,
		"session": item,
	})
}

func (s *Server) handleProjects(w http.ResponseWriter, r *http.Request) {
	mode := session.ProjectSortMode(strings.ToLower(strings.TrimSpace(r.URL.Query().Get("sort"))))
	switch mode {
	case session.ProjectSortManual, session.ProjectSortName, session.ProjectSortRecent:
	default:
		mode = session.ProjectSortManual
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"projects": s.sessions.Projects(mode),
	})
}

func (s *Server) handleProjectCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action  string   `json:"action"`
		Name    string   `json:"name"`
		Path    string   `json:"path"`
		NewName string   `json:"newName"`
		NewPath string   `json:"newPath"`
		Paths   []string `json:"paths"`
	}
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	action := strings.ToLower(strings.TrimSpace(req.Action))
	switch action {
	case "", "create", "add":
		project, err := s.sessions.CreateProject(req.Name, req.Path)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":           true,
			"project":      project,
			"id":           project.ID,
			"name":         project.Name,
			"path":         project.Path,
			"sessionCount": project.SessionCount,
		})
	case "delete", "remove":
		if err := s.sessions.DeleteProject(req.Path); err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": "delete"})
	case "rename":
		name := firstNonEmpty(req.NewName, req.Name)
		if err := s.sessions.RenameProject(req.Path, name); err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": "rename"})
	case "update":
		project, err := s.sessions.UpdateProject(req.Path, firstNonEmpty(req.NewName, req.Name), req.NewPath)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":           true,
			"action":       "update",
			"project":      project,
			"id":           project.ID,
			"name":         project.Name,
			"path":         project.Path,
			"sessionCount": project.SessionCount,
		})
	case "reorder":
		if err := s.sessions.ReorderProjects(req.Paths); err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": "reorder"})
	default:
		writeError(w, http.StatusBadRequest, fmt.Sprintf("unsupported project action %q", action))
	}
}

func (s *Server) handleProjectDelete(w http.ResponseWriter, r *http.Request) {
	projectPath := firstNonEmpty(r.URL.Query().Get("path"), r.URL.Query().Get("projectPath"))
	if projectPath == "" {
		var req struct {
			Path string `json:"path"`
		}
		_ = decodeJSONBody(w, r, &req)
		projectPath = req.Path
	}
	if projectPath == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	if err := s.sessions.DeleteProject(projectPath); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleProjectOpen(w http.ResponseWriter, r *http.Request) {
	pathValue, ok := decodePathRequest(w, r, false)
	if !ok {
		return
	}
	if err := OpenFolderInExplorer(pathValue); err != nil {
		writePathActionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": pathValue})
}

func (s *Server) handleFileReveal(w http.ResponseWriter, r *http.Request) {
	pathValue, ok := decodePathRequest(w, r, true)
	if !ok {
		return
	}
	if err := RevealFileInExplorer(pathValue); err != nil {
		writePathActionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": pathValue})
}

func (s *Server) handleFileOpen(w http.ResponseWriter, r *http.Request) {
	pathValue, ok := decodePathRequest(w, r, true)
	if !ok {
		return
	}
	if err := OpenFileDefault(pathValue); err != nil {
		writePathActionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": pathValue})
}

func (s *Server) handleFolderDialog(w http.ResponseWriter, r *http.Request) {
	var req map[string]json.RawMessage
	if err := decodeJSONBody(w, r, &req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	pathValue, err := PickFolderDialog()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"cancelled": pathValue == "",
		"path":      pathValue,
	})
}

func decodePathRequest(w http.ResponseWriter, r *http.Request, preferFile bool) (string, bool) {
	var req pathRequest
	if err := decodeJSONBody(w, r, &req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return "", false
	}
	value := req.value(preferFile)
	if value == "" {
		value = firstNonEmpty(
			r.URL.Query().Get("filePath"),
			r.URL.Query().Get("file_path"),
			r.URL.Query().Get("absolutePath"),
			r.URL.Query().Get("absolute_path"),
			r.URL.Query().Get("file"),
			r.URL.Query().Get("projectPath"),
			r.URL.Query().Get("folder"),
			r.URL.Query().Get("path"),
		)
	}
	if value == "" {
		writeError(w, http.StatusBadRequest, errPathRequired.Error())
		return "", false
	}
	return value, true
}

func writePathActionError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errPathRequired), errors.Is(err, errNotDirectory), errors.Is(err, errNotFile):
		writeError(w, http.StatusBadRequest, err.Error())
	case isNotExist(err):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

func (s *Server) handleSettingsGet(w http.ResponseWriter, r *http.Request) {
	settings, err := s.config.LoadDesktopSettings()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

func (s *Server) handleSettingsPut(w http.ResponseWriter, r *http.Request) {
	patch, err := readObjectBody(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if nested, ok := patch["settings"]; ok {
		var inner map[string]json.RawMessage
		if err := json.Unmarshal(nested, &inner); err == nil && inner != nil {
			patch = inner
		}
	}
	normalizeSettingsAliases(patch)
	if err := validateSettingsPatch(patch); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	updated, err := s.config.UpdateDesktopSettings(func(current *config.DesktopSettings) error {
		baseBytes, err := json.Marshal(current)
		if err != nil {
			return err
		}
		var merged map[string]json.RawMessage
		if err := json.Unmarshal(baseBytes, &merged); err != nil {
			return err
		}
		if err := mergeSettingsPatch(merged, patch); err != nil {
			return err
		}
		mergedBytes, err := json.Marshal(merged)
		if err != nil {
			return err
		}
		next := &config.DesktopSettings{}
		if err := json.Unmarshal(mergedBytes, next); err != nil {
			return err
		}
		next.Normalize()
		*current = *next
		return nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleModels(w http.ResponseWriter, r *http.Request) {
	models, err := s.config.ListModels()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": nonNil(models)})
}

func (s *Server) handleModelCreate(w http.ResponseWriter, r *http.Request) {
	raw, err := readObjectBody(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	provider := rawStringValue(raw, "provider", "providerId", "provider_id")
	if provider == "" {
		provider = "custom"
	}
	providerName := rawStringValue(raw, "providerName", "provider_name")
	apiKey := rawStringValue(raw, "apiKey", "api_key")
	baseURL := rawStringValue(raw, "baseUrl", "baseURL", "base_url")
	api := rawStringValue(raw, "api")
	nativeThinking := rawBoolValue(raw, "nativeThinking", "native_thinking")

	modelRaw := raw
	if nested, ok := raw["model"]; ok {
		var nestedMap map[string]json.RawMessage
		if err := json.Unmarshal(nested, &nestedMap); err != nil {
			writeError(w, http.StatusBadRequest, "model must be an object")
			return
		}
		modelRaw = nestedMap
	}
	for _, key := range []string{
		"provider", "providerId", "provider_id", "providerName", "provider_name",
		"apiKey", "api_key", "nativeThinking", "native_thinking",
	} {
		delete(modelRaw, key)
	}
	if nested, ok := raw["model"]; ok && len(modelRaw) == 0 {
		_ = nested
	}
	encoded, err := json.Marshal(modelRaw)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var model config.ModelConfig
	if err := json.Unmarshal(encoded, &model); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(model.ID) == "" {
		writeError(w, http.StatusBadRequest, "model id is required")
		return
	}
	if nativeThinking != nil {
		model.Reasoning = *nativeThinking
	}
	defaults := config.ProviderConfig{
		Name:    providerName,
		APIKey:  apiKey,
		BaseURL: baseURL,
		API:     api,
	}
	if err := s.config.AddModel(provider, model, defaults); err != nil {
		writeStoreError(w, err)
		return
	}
	info := s.findModelInfo(provider, model.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"provider": provider,
		"id":       model.ID,
		"model":    info,
	})
}

func (s *Server) handleModelDelete(w http.ResponseWriter, r *http.Request) {
	provider := strings.TrimSpace(r.URL.Query().Get("provider"))
	modelID := firstNonEmpty(r.URL.Query().Get("id"), r.URL.Query().Get("modelId"), r.URL.Query().Get("model"))
	if provider == "" || modelID == "" {
		raw, err := readObjectBody(w, r)
		if err == nil {
			provider = firstNonEmpty(provider, rawStringValue(raw, "provider", "providerId", "provider_id"))
			modelID = firstNonEmpty(modelID, rawStringValue(raw, "id", "modelId", "model_id", "model"))
		}
	}
	if provider == "" && strings.Contains(modelID, "/") {
		provider, modelID = splitModelRef(modelID)
	}
	if provider == "" || modelID == "" {
		writeError(w, http.StatusBadRequest, "provider and model id are required")
		return
	}
	if err := s.config.DeleteModel(provider, modelID); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "provider": provider, "id": modelID})
}

func (s *Server) findModelInfo(provider, modelID string) *config.ModelInfo {
	models, err := s.config.ListModels()
	if err != nil {
		return nil
	}
	for i := range models {
		if models[i].Provider == provider && models[i].ID == modelID {
			return &models[i]
		}
	}
	return nil
}

func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	servers, err := s.config.ListMCPServers()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"mcpServers": nonNil(servers)})
}

func (s *Server) handleExtensions(w http.ResponseWriter, r *http.Request) {
	items, err := s.config.ListExtensions()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"extensions": nonNil(items)})
}

func (s *Server) handleSkills(w http.ResponseWriter, r *http.Request) {
	items, err := s.config.ListSkills()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"skills": nonNil(items)})
}

func (s *Server) handleMCPTest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name             string            `json:"name"`
		Server           string            `json:"server"`
		ID               string            `json:"id"`
		Transport        string            `json:"transport"`
		Command          string            `json:"command"`
		Args             []string          `json:"args"`
		Env              map[string]string `json:"env"`
		Cwd              string            `json:"cwd"`
		URL              string            `json:"url"`
		Headers          map[string]string `json:"headers"`
		Timeout          int               `json:"timeout"`
		RequestTimeoutMs int               `json:"requestTimeoutMs"`
	}
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	name := firstNonEmpty(req.Name, req.Server, req.ID)
	var cfg *config.MCPServerConfig
	if name != "" {
		file, err := s.config.LoadMCP()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if server, ok := file.Servers[name]; ok && server != nil {
			copy := *server
			cfg = &copy
		}
	}
	if cfg == nil {
		if req.Command == "" && req.URL == "" {
			writeError(w, http.StatusNotFound, fmt.Sprintf("MCP server %q not found", name))
			return
		}
		cfg = &config.MCPServerConfig{
			Command:          req.Command,
			Args:             req.Args,
			Env:              req.Env,
			Cwd:              req.Cwd,
			URL:              req.URL,
			Headers:          req.Headers,
			Timeout:          req.Timeout,
			RequestTimeoutMs: req.RequestTimeoutMs,
			Type:             req.Transport,
		}
		if name == "" {
			name = "adhoc"
		}
	}
	started := time.Now()
	result, err := s.testMCPServer(r.Context(), name, cfg)
	result["latencyMs"] = time.Since(started).Milliseconds()
	result["name"] = name
	if err != nil {
		result["ok"] = false
		result["error"] = err.Error()
	} else {
		result["ok"] = true
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) testMCPServer(ctx context.Context, name string, cfg *config.MCPServerConfig) (map[string]any, error) {
	transport := "stdio"
	if strings.TrimSpace(cfg.URL) != "" {
		transport = "http"
	}
	result := map[string]any{"transport": transport}
	timeout := mcpTestTimeout(cfg)
	testCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var serverInfo any
	var err error
	if transport == "http" {
		serverInfo, err = testMCPHTTP(testCtx, cfg)
	} else {
		serverInfo, err = testMCPStdio(testCtx, cfg)
	}
	if serverInfo != nil {
		result["serverInfo"] = serverInfo
	}
	return result, err
}

func mcpTestTimeout(cfg *config.MCPServerConfig) time.Duration {
	var timeout time.Duration
	if cfg.RequestTimeoutMs > 0 {
		timeout = time.Duration(cfg.RequestTimeoutMs) * time.Millisecond
	} else if cfg.Timeout > 0 {
		timeout = time.Duration(cfg.Timeout) * time.Second
	} else {
		timeout = 12 * time.Second
	}
	if timeout > 30*time.Second {
		timeout = 30 * time.Second
	}
	return timeout
}

func testMCPHTTP(ctx context.Context, cfg *config.MCPServerConfig) (any, error) {
	endpoint := strings.TrimSpace(cfg.URL)
	if endpoint == "" {
		return nil, errors.New("MCP URL is empty")
	}
	payload := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{},
			"clientInfo": map[string]any{
				"name":    "pi-desktop",
				"version": defaultAppVersion,
			},
		},
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	for key, value := range cfg.Headers {
		req.Header.Set(key, value)
	}
	client := &http.Client{Timeout: mcpTestTimeout(cfg)}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("connect MCP HTTP endpoint: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := strings.TrimSpace(string(data))
		if len(snippet) > 240 {
			snippet = snippet[:240] + "…"
		}
		return nil, fmt.Errorf("MCP HTTP %s: %s", resp.Status, snippet)
	}
	message, err := parseJSONRPCResponse(resp.Header.Get("Content-Type"), data)
	if err != nil {
		return nil, err
	}
	if rpcErr := jsonRPCError(message); rpcErr != "" {
		return nil, errors.New(rpcErr)
	}
	if result, ok := message["result"]; ok {
		return result, nil
	}
	return map[string]any{"status": resp.Status}, nil
}

func testMCPStdio(ctx context.Context, cfg *config.MCPServerConfig) (any, error) {
	command := strings.TrimSpace(cfg.Command)
	if command == "" {
		return nil, errors.New("MCP command is empty")
	}
	cmd := exec.CommandContext(ctx, command, cfg.Args...)
	if strings.TrimSpace(cfg.Cwd) != "" {
		cmd.Dir = cfg.Cwd
	}
	cmd.Env = mergedEnv(cfg.Env)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &limitedWriter{writer: &stderr, remaining: 64 * 1024}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start MCP command: %w", err)
	}
	defer func() {
		_ = stdin.Close()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}()

	payload := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{},
			"clientInfo": map[string]any{
				"name":    "pi-desktop",
				"version": defaultAppVersion,
			},
		},
	}
	data, _ := json.Marshal(payload)
	if _, err := stdin.Write(append(data, '\n')); err != nil {
		return nil, fmt.Errorf("write MCP initialize: %w", err)
	}

	lines := make(chan []byte, 32)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for scanner.Scan() {
			line := bytes.TrimSpace(scanner.Bytes())
			if len(line) > 0 && (line[0] == '{' || line[0] == '[') {
				lines <- append([]byte(nil), line...)
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			detail := strings.TrimSpace(stderr.String())
			if detail != "" {
				return nil, fmt.Errorf("MCP initialize timed out: %s", detail)
			}
			return nil, errors.New("MCP initialize timed out")
		case line, ok := <-lines:
			if !ok {
				detail := strings.TrimSpace(stderr.String())
				if detail != "" {
					return nil, fmt.Errorf("MCP process exited: %s", detail)
				}
				return nil, errors.New("MCP process exited before initialize response")
			}
			var message map[string]any
			if err := json.Unmarshal(line, &message); err != nil {
				continue
			}
			if rpcErr := jsonRPCError(message); rpcErr != "" {
				return nil, errors.New(rpcErr)
			}
			if result, ok := message["result"]; ok {
				return result, nil
			}
		}
	}
}

func parseJSONRPCResponse(contentType string, data []byte) (map[string]any, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return map[string]any{}, nil
	}
	var message map[string]any
	if json.Unmarshal(trimmed, &message) == nil {
		return message, nil
	}
	if strings.Contains(strings.ToLower(contentType), "text/event-stream") || bytes.Contains(trimmed, []byte("data:")) {
		for _, line := range strings.Split(string(trimmed), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if payload == "" || payload == "[DONE]" {
				continue
			}
			if json.Unmarshal([]byte(payload), &message) == nil {
				return message, nil
			}
		}
	}
	return nil, fmt.Errorf("invalid MCP JSON-RPC response: %s", truncateString(string(trimmed), 240))
}

func jsonRPCError(message map[string]any) string {
	value, ok := message["error"]
	if !ok || value == nil {
		return ""
	}
	if obj, ok := value.(map[string]any); ok {
		if text, ok := obj["message"].(string); ok {
			return text
		}
		encoded, _ := json.Marshal(obj)
		return string(encoded)
	}
	return fmt.Sprint(value)
}

func (s *Server) memlogClient() (*config.Memlog, error) {
	if s.memlog != nil {
		return s.memlog, nil
	}
	client, err := config.MemlogFromStore(s.config)
	if err != nil {
		return nil, err
	}
	return client, nil
}

// memlogUnavailableError explains how to install or point pi-desktop at the
// memlog binary when automatic detection found nothing.
func memlogUnavailableError(client *config.Memlog) string {
	if client != nil && strings.TrimSpace(client.ExePath) != "" {
		return fmt.Sprintf("memlog executable not found: %s", client.ExePath)
	}
	return "memlog is not installed: place memlog.exe next to pi-desktop.exe, add it to PATH, or set memlogExe in Settings"
}

func (s *Server) handleMemlogSearch(w http.ResponseWriter, r *http.Request) {
	query := firstNonEmpty(r.URL.Query().Get("q"), r.URL.Query().Get("query"), r.URL.Query().Get("text"))
	if strings.TrimSpace(query) == "" {
		writeError(w, http.StatusBadRequest, "query is required")
		return
	}
	projectRoot := firstNonEmpty(r.URL.Query().Get("projectRoot"), r.URL.Query().Get("project"), r.URL.Query().Get("projectPath"))
	limit := 10
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	client, err := s.memlogClient()
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "available": false, "error": err.Error()})
		return
	}
	if !client.Available() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok":        false,
			"available": false,
			"error":     memlogUnavailableError(client),
		})
		return
	}
	hits, err := client.Search(query, projectRoot, limit)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "available": true, "error": err.Error()})
		return
	}
	hits = nonNil(hits)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"available":   true,
		"query":       query,
		"projectRoot": projectRoot,
		"limit":       limit,
		"count":       len(hits),
		"hits":        hits,
		"results":     hits,
	})
}

func (s *Server) handleMemlogSleep(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"`
	}
	if err := decodeJSONBody(w, r, &req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	client, err := s.memlogClient()
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "available": false, "error": err.Error()})
		return
	}
	if !client.Available() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok":        false,
			"available": false,
			"error":     memlogUnavailableError(client),
		})
		return
	}
	report, err := client.SleepReport(req.Mode)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "available": true, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"mode":    report.Mode,
		"indexed": report.Indexed,
		"stale":   report.Stale,
		"issues":  report.Issues,
	})
}

func (s *Server) handleChatSend(w http.ResponseWriter, r *http.Request) {
	var req ChatRequest
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	message := req.messageText()
	if strings.TrimSpace(message) == "" && len(req.Images) == 0 {
		writeError(w, http.StatusBadRequest, "message is required")
		return
	}
	behavior := strings.TrimSpace(req.StreamingBehavior)
	switch behavior {
	case "", "steer", "followUp":
	default:
		writeError(w, http.StatusBadRequest, "invalid streamingBehavior: must be 'steer' or 'followUp'")
		return
	}
	client, info, err := s.chat.ClientFor(req)
	if err != nil {
		client, info, err = s.chat.Ensure(req)
		if err != nil {
			writeChatError(w, err)
			return
		}
	}
	unlockSend := s.chat.LockSend(client)
	defer unlockSend()
	payload := map[string]any{"type": "prompt", "message": message}
	if len(req.Images) > 0 {
		payload["images"] = req.Images
	}
	if behavior == "" && s.chat.RunningFor(client) {
		writeError(w, http.StatusConflict, "pi session is already running; specify streamingBehavior 'steer' or 'followUp'")
		return
	}
	if behavior == "" {
		if updated, syncErr := s.chat.SyncModelAndThinking(client, req); syncErr != nil {
			writeChatError(w, syncErr)
			return
		} else {
			info = updated
		}
	}
	if behavior != "" {
		payload["streamingBehavior"] = behavior
	}
	response, err := s.chat.Command(client, payload, 15*time.Second)
	if err != nil {
		writeChatError(w, err)
		return
	}
	disposition := response.Disposition
	if disposition == "" {
		disposition = rawString(response.Raw, "data", "disposition")
	}
	if behavior != "" && disposition != "handled" {
		publishChatSubmission(s.chat, client, info, message, req.Images, behavior, req.SubmissionID)
	}
	// A new conversation has no session id yet, so this is the first prompt.
	// Kick off the real model-generated title immediately; it runs alongside
	// the assistant reply and is pushed to the UI through title_updated.
	newConversation := strings.TrimSpace(req.SessionID) == "" &&
		strings.TrimSpace(req.SessionIDAlt) == "" &&
		strings.TrimSpace(req.Session) == "" &&
		req.sessionPath() == ""
	if behavior == "" && newConversation && strings.TrimSpace(info.SessionID) != "" {
		titleSeed := message
		if strings.TrimSpace(titleSeed) == "" && len(req.Images) > 0 {
			titleSeed = "用户发送了一张图片"
		}
		s.maybeGenerateTitle(info.SessionID, titleSeed, "")
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"accepted":       true,
		"disposition":    disposition,
		"conversationId": info.ConversationID,
		"sessionId":      info.SessionID,
		"sessionPath":    info.SessionPath,
		"running":        s.chat.RunningFor(client),
	})
}

func (s *Server) handleChatFollowUp(w http.ResponseWriter, r *http.Request) {
	var req ChatRequest
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	message := req.messageText()
	if strings.TrimSpace(message) == "" && len(req.Images) == 0 {
		writeError(w, http.StatusBadRequest, "message is required")
		return
	}
	client, info, err := s.chat.ClientFor(req)
	if err != nil {
		client, info, err = s.chat.Ensure(req)
		if err != nil {
			writeChatError(w, err)
			return
		}
	}
	payload := map[string]any{
		"type":              "prompt",
		"message":           message,
		"streamingBehavior": "followUp",
	}
	if len(req.Images) > 0 {
		payload["images"] = req.Images
	}
	response, err := s.chat.Command(client, payload, 15*time.Second)
	if err != nil {
		writeChatError(w, err)
		return
	}
	disposition := firstNonEmpty(response.Disposition, rawString(response.Raw, "data", "disposition"))
	if disposition != "handled" {
		publishChatSubmission(s.chat, client, info, message, req.Images, "followUp", req.SubmissionID)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"accepted":       true,
		"disposition":    disposition,
		"conversationId": info.ConversationID,
		"sessionId":      info.SessionID,
		"sessionPath":    info.SessionPath,
		"running":        s.chat.RunningFor(client),
	})
}

func (s *Server) handleChatSteer(w http.ResponseWriter, r *http.Request) {
	var req ChatRequest
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if req.sessionID() == "" && req.sessionPath() == "" {
		writeError(w, http.StatusBadRequest, "sessionId or sessionPath is required")
		return
	}
	message := req.messageText()
	if strings.TrimSpace(message) == "" && len(req.Images) == 0 {
		writeError(w, http.StatusBadRequest, "message is required")
		return
	}
	client, info, err := s.chat.ClientFor(req)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	payload := map[string]any{"type": "steer", "message": message}
	running := s.chat.RunningFor(client)
	if !running {
		// A standalone steer command only queues a message; it does not start
		// a run when the session is idle. Use prompt semantics instead so the
		// message is never stranded in the queue.
		payload = map[string]any{"type": "prompt", "message": message, "streamingBehavior": "steer"}
	}
	if len(req.Images) > 0 {
		payload["images"] = req.Images
	}
	response, err := s.chat.Command(client, payload, 15*time.Second)
	if err != nil {
		writeChatError(w, err)
		return
	}
	disposition := firstNonEmpty(response.Disposition, rawString(response.Raw, "data", "disposition"))
	if disposition != "handled" {
		publishChatSubmission(s.chat, client, info, message, req.Images, "steer", req.SubmissionID)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"queued":      true,
		"disposition": disposition,
		"running":     s.chat.RunningFor(client),
	})
}

func publishChatSubmission(manager *chatManager, client piRPCClient, info chatSessionInfo, message string, images []map[string]any, behavior, submissionID string) {
	if manager == nil || client == nil {
		return
	}
	kind := behavior
	if kind != "steer" && kind != "followUp" {
		return
	}
	sessionID := info.SessionID
	sessionPath := info.SessionPath
	conversationID := info.ConversationID
	manager.mu.Lock()
	if state := manager.sessionByClientLocked(client); state != nil {
		if sessionID == "" {
			sessionID = state.sessionID
		}
		if sessionPath == "" {
			sessionPath = state.sessionPath
		}
		if conversationID == "" {
			conversationID = state.conversationID
		}
	}
	manager.mu.Unlock()
	payload := map[string]any{
		"type":              "chat_submission",
		"submissionId":      submissionID,
		"kind":              kind,
		"streamingBehavior": behavior,
		"message":           message,
		"conversationId":    conversationID,
		"sessionId":         sessionID,
		"sessionPath":       sessionPath,
		"at":                time.Now(),
	}
	if len(images) > 0 {
		payload["images"] = images
	}
	data, err := json.Marshal(payload)
	if err == nil {
		manager.publish(data)
	}
}

func (s *Server) handleChatQueueClear(w http.ResponseWriter, r *http.Request) {
	var req ChatRequest
	if err := decodeJSONBody(w, r, &req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	client, _, err := s.chat.ClientFor(req)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	response, err := s.chat.Command(client, map[string]any{"type": "clear_queue"}, 15*time.Second)
	if err != nil {
		writeChatError(w, err)
		return
	}
	steering := rawStringSlice(response.Raw, "data", "steering")
	if steering == nil {
		steering = rawStringSlice(response.Raw, "steering")
	}
	followUp := rawStringSlice(response.Raw, "data", "followUp")
	if followUp == nil {
		followUp = rawStringSlice(response.Raw, "followUp")
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"steering": nonNilStrings(steering),
		"followUp": nonNilStrings(followUp),
	})
}

func (s *Server) handleChatAbort(w http.ResponseWriter, r *http.Request) {
	var req ChatRequest
	if err := decodeJSONBody(w, r, &req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if req.sessionID() == "" && req.sessionPath() == "" {
		writeError(w, http.StatusBadRequest, "sessionId or sessionPath is required")
		return
	}
	client, _, err := s.chat.ClientFor(req)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if _, err := s.chat.Command(client, map[string]any{"type": "abort"}, 30*time.Second); err != nil {
		writeChatError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "aborted": true})
}

func (s *Server) handleChatFork(w http.ResponseWriter, r *http.Request) {
	var req ChatRequest
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	entryID := strings.TrimSpace(req.entryID())
	if entryID == "" {
		writeError(w, http.StatusBadRequest, "entryId is required")
		return
	}
	var (
		client piRPCClient
		info   chatSessionInfo
		err    error
	)
	if req.sessionID() == "" && req.sessionPath() == "" {
		client, info, err = s.chat.ClientFor(req)
		if err != nil {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
	} else {
		client, info, err = s.chat.Ensure(req)
		if err != nil {
			writeChatError(w, err)
			return
		}
	}
	response, err := s.chat.Command(client, map[string]any{"type": "fork", "entryId": entryID}, 20*time.Second)
	if err != nil {
		writeChatError(w, err)
		return
	}
	cancelled := rawBool(response.Raw, "data", "cancelled")
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"sessionId":   info.SessionID,
		"sessionPath": info.SessionPath,
		"entryId":     entryID,
		"cancelled":   cancelled,
		"text":        rawString(response.Raw, "data", "text"),
	})
}

func (s *Server) handleChatUIReply(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID             string `json:"id"`
		Value          string `json:"value"`
		Confirmed      *bool  `json:"confirmed"`
		Approved       *bool  `json:"approved"`
		Cancelled      bool   `json:"cancelled"`
		ConversationID string `json:"conversationId"`
		SessionID      string `json:"sessionId"`
		SessionPath    string `json:"sessionPath"`
	}
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if strings.TrimSpace(req.ID) == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	client, _, err := s.chat.ClientFor(ChatRequest{
		ConversationID: req.ConversationID,
		SessionID:      req.SessionID,
		SessionPath:    req.SessionPath,
	})
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	payload := map[string]any{"type": "extension_ui_response", "id": req.ID}
	if req.Cancelled {
		payload["cancelled"] = true
	} else if req.Confirmed != nil {
		payload["confirmed"] = *req.Confirmed
	} else if req.Approved != nil {
		payload["confirmed"] = *req.Approved
	} else {
		payload["value"] = req.Value
	}
	if err := client.SendCommand(payload); err != nil {
		writeChatError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleChatStatus(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	sessionID := firstNonEmpty(query.Get("sessionId"), query.Get("session_id"))
	sessionPath := firstNonEmpty(query.Get("sessionPath"), query.Get("session_path"))
	if sessionID == "" && sessionPath == "" {
		writeJSON(w, http.StatusOK, s.chat.Status())
		return
	}
	writeJSON(w, http.StatusOK, s.chat.StatusFor(sessionID, sessionPath))
}

func (s *Server) handleChatStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming is not supported by this server")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	lastID := uint64(0)
	if value := strings.TrimSpace(r.Header.Get("Last-Event-ID")); value != "" {
		lastID, _ = strconv.ParseUint(value, 10, 64)
	}
	if value := strings.TrimSpace(r.URL.Query().Get("lastEventId")); value != "" {
		if parsed, err := strconv.ParseUint(value, 10, 64); err == nil {
			lastID = parsed
		}
	}
	replay := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("replay")))
	includeAll := replay == "all" || replay == "1" || replay == "true"
	history, events, cancel := s.chat.Attach(lastID, includeAll)
	defer cancel()

	fmt.Fprint(w, "retry: 2000\n\n")
	writeSSE(w, 0, map[string]any{
		"type":   "bridge_ready",
		"status": s.chat.Status(),
		"at":     time.Now(),
	})
	for _, event := range history {
		writeSSE(w, event.ID, json.RawMessage(event.Data))
	}
	flusher.Flush()

	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-s.ctx.Done():
			return
		case event, ok := <-events:
			if !ok {
				return
			}
			writeSSE(w, event.ID, json.RawMessage(event.Data))
			flusher.Flush()
		case <-heartbeat.C:
			fmt.Fprintf(w, ": ping %d\n\n", time.Now().Unix())
			flusher.Flush()
		}
	}
}

func (s *Server) handleWindowAction(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.windowMu.RLock()
		actions := s.window
		s.windowMu.RUnlock()
		var callback func()
		switch action {
		case "minimize":
			callback = actions.Minimize
		case "maximize":
			callback = actions.Maximize
		case "restore":
			callback = actions.Restore
		case "close":
			callback = actions.Close
		}
		if callback == nil {
			writeError(w, http.StatusServiceUnavailable, "window controller is not attached")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": action})
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		callback()
	}
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if s.assets == nil {
		writeError(w, http.StatusNotFound, "preview assets are not configured")
		return
	}
	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "" || name == "." {
		name = "index.html"
	} else if strings.HasSuffix(r.URL.Path, "/") {
		name = path.Join(name, "index.html")
	}
	data, err := fs.ReadFile(s.assets, name)
	if err != nil {
		if path.Ext(name) == "" {
			name = "index.html"
			data, err = fs.ReadFile(s.assets, name)
		}
		if err != nil {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
	}
	if name == "index.html" {
		data = augmentIndexHTML(data)
		w.Header().Set("Cache-Control", "no-cache")
	} else if strings.HasPrefix(name, "fonts/") {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	w.Header().Set("Content-Type", contentTypeFor(name))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	modTime := time.Time{}
	if info, statErr := fs.Stat(s.assets, name); statErr == nil {
		modTime = info.ModTime()
	}
	http.ServeContent(w, r, name, modTime, bytes.NewReader(data))
}

func augmentIndexHTML(data []byte) []byte {
	html := string(data)
	style := `<style id="pi-bridge-chrome">.topbar{--app-region:drag}.topbar button,.topbar input,.topbar select,.topbar a{--app-region:no-drag}</style>`
	script := `<script id="pi-bridge-window">(function(){function post(path){fetch(path,{method:"POST",headers:{"Content-Type":"application/json"},body:"{}"}).catch(function(){});}function wire(){var buttons=document.querySelectorAll(".win-btn");for(var i=0;i<buttons.length;i++){(function(btn){if(btn.id&&btn.id.indexOf("btnWin")===0)return;var title=(btn.getAttribute("title")||"").toLowerCase();btn.addEventListener("click",function(event){event.preventDefault();event.stopPropagation();if(title.indexOf("最小")>=0||title.indexOf("min")>=0){post("/api/window/minimize");}else if(title.indexOf("最大")>=0||title.indexOf("max")>=0){post("/api/window/maximize");}else if(title.indexOf("关闭")>=0||title.indexOf("close")>=0){post("/api/window/close");}});})(buttons[i]);}var topbar=document.querySelector(".topbar");if(topbar){topbar.addEventListener("dblclick",function(event){if(event.target&&event.target.closest&&event.target.closest("button")){return;}post("/api/window/maximize");});}}if(document.readyState==="loading"){document.addEventListener("DOMContentLoaded",wire);}else{wire();}})();</script>`
	if strings.Contains(html, "</head>") {
		html = strings.Replace(html, "</head>", style+"</head>", 1)
	}
	if strings.Contains(html, "</body>") {
		html = strings.Replace(html, "</body>", script+"</body>", 1)
	}
	return []byte(html)
}

func resolveAssets(opts Options) (fs.FS, error) {
	if opts.Assets != nil {
		return opts.Assets, nil
	}
	dir := strings.TrimSpace(opts.PreviewDir)
	if dir == "" {
		dir = findPreviewDir()
	}
	if dir == "" {
		return nil, nil
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve preview directory: %w", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("preview directory %s: %w", abs, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("preview path is not a directory: %s", abs)
	}
	if _, err := os.Stat(filepath.Join(abs, "index.html")); err != nil {
		return nil, fmt.Errorf("preview index.html not found in %s", abs)
	}
	return os.DirFS(abs), nil
}

func findPreviewDir() string {
	var candidates []string
	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(cwd, "preview"))
	}
	if exe, err := os.Executable(); err == nil {
		base := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(base, "preview"),
			filepath.Join(base, "..", "preview"),
		)
	}
	if _, file, _, ok := runtime.Caller(0); ok {
		candidates = append(candidates, filepath.Join(filepath.Dir(file), "..", "..", "preview"))
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(filepath.Join(candidate, "index.html")); err == nil && !info.IsDir() {
			return filepath.Clean(candidate)
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
// pi probing
// ---------------------------------------------------------------------------

func (s *Server) cachedPiStatus(ctx context.Context, force bool) PiStatus {
	status, _ := s.cachedPi(ctx, force)
	return status
}

func (s *Server) cachedPi(ctx context.Context, force bool) (PiStatus, []DiscoveredModel) {
	s.piMu.Lock()
	if !force && !s.piAt.IsZero() && time.Since(s.piAt) < piProbeTTL {
		status := s.piCache
		models := append([]DiscoveredModel(nil), s.piModels...)
		s.piMu.Unlock()
		return status, models
	}
	if s.piProbing {
		status := s.piCache
		models := append([]DiscoveredModel(nil), s.piModels...)
		s.piMu.Unlock()
		return status, models
	}
	exe, err := pi.ResolveExecutable()
	if err != nil {
		status := PiStatus{Error: err.Error()}
		s.piCache = status
		s.piModels = nil
		s.piAt = time.Now()
		s.piMu.Unlock()
		return status, nil
	}
	// Report the executable immediately and probe version/models in the
	// background. `pi --version` and `pi --list-models` can take seconds each
	// on a cold Node startup; the first paint must not wait for them.
	status := PiStatus{Found: true, Path: exe}
	s.piCache = status
	s.piProbing = true
	s.piMu.Unlock()

	go s.probePi(ctx, exe)

	return status, nil
}

func (s *Server) probePi(ctx context.Context, exe string) {
	base := s.ctx
	if base == nil {
		base = context.Background()
	}
	probeCtx, cancel := context.WithTimeout(base, 8*time.Second)
	defer cancel()

	var (
		version    string
		versionErr error
		listOutput string
		listErr    error
		wg         sync.WaitGroup
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		version, versionErr = runPiCommand(probeCtx, exe, "--version")
	}()
	go func() {
		defer wg.Done()
		listOutput, listErr = runPiCommand(probeCtx, exe, "--list-models")
	}()
	wg.Wait()

	status := PiStatus{Found: true, Path: exe}
	var discovered []DiscoveredModel
	if versionErr == nil {
		status.Version = firstLine(version)
	} else {
		status.Error = versionErr.Error()
	}
	if listErr == nil {
		discovered = parseModelList(listOutput)
	}
	s.piMu.Lock()
	s.piCache = status
	s.piModels = discovered
	s.piAt = time.Now()
	s.piProbing = false
	s.piMu.Unlock()
	if s.chat != nil {
		s.chat.publishBridge("pi_status", map[string]any{"pi": status})
	}
}

func runPiCommand(ctx context.Context, executable string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	output, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(output))
	if err != nil {
		if ctx.Err() != nil {
			return text, ctx.Err()
		}
		if text != "" {
			return text, fmt.Errorf("pi %s: %w: %s", strings.Join(args, " "), err, truncateString(text, 300))
		}
		return text, fmt.Errorf("pi %s: %w", strings.Join(args, " "), err)
	}
	return text, nil
}

func parseModelList(output string) []DiscoveredModel {
	var models []DiscoveredModel
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 6 || strings.EqualFold(fields[0], "provider") {
			continue
		}
		model := DiscoveredModel{
			Provider:     fields[0],
			ID:           fields[1],
			ContextLabel: fields[2],
			MaxOutLabel:  fields[3],
			Thinking:     strings.EqualFold(fields[4], "yes"),
			Images:       strings.EqualFold(fields[5], "yes"),
		}
		models = append(models, model)
	}
	sortDiscoveredModels(models)
	return models
}

func sortDiscoveredModels(models []DiscoveredModel) {
	for i := 1; i < len(models); i++ {
		for j := i; j > 0; j-- {
			left := strings.ToLower(models[j-1].Provider + "/" + models[j-1].ID)
			right := strings.ToLower(models[j].Provider + "/" + models[j].ID)
			if left <= right {
				break
			}
			models[j-1], models[j] = models[j], models[j-1]
		}
	}
}

// ---------------------------------------------------------------------------
// chat manager
// ---------------------------------------------------------------------------

type chatSessionInfo struct {
	ConversationID string
	SessionID      string
	SessionPath    string
	Cwd            string
	Model          any
	ThinkingLevel  string
}

// ChatStatus is returned by GET /api/chat/status and the SSE ready event.
type ChatStatus struct {
	Active         bool   `json:"active"`
	Running        bool   `json:"running"`
	ConversationID string `json:"conversationId,omitempty"`
	SessionID      string `json:"sessionId,omitempty"`
	SessionPath    string `json:"sessionPath,omitempty"`
	Cwd            string `json:"cwd,omitempty"`
	Model          any    `json:"model,omitempty"`
	ThinkingLevel  string `json:"thinkingLevel,omitempty"`
	EventID        uint64 `json:"eventId"`
}

// ChatEvent is one event in the SSE fan-out buffer.
type ChatEvent struct {
	ID   uint64
	Data []byte
	At   time.Time
}

type piRPCClient interface {
	SendCommand(any) error
	Events() <-chan pi.RPCEvent
	Close() error
}

type pendingCommand struct {
	response chan pi.RPCEvent
	client   piRPCClient
	runEpoch uint64
}

type chatSessionState struct {
	sendMu         sync.Mutex
	key            string
	conversationID string
	client         piRPCClient
	sessionID      string
	sessionPath    string
	cwd            string
	skills         []string
	model          any
	thinkingLevel  string
	running        bool
	runEpoch       uint64
	workspaceSeq   uint64
	lastActive     time.Time
}

type chatManager struct {
	ctx    context.Context
	server *Server

	lifecycleMu    sync.Mutex
	mu             sync.Mutex
	startRPC       func(context.Context, pi.LaunchOptions) (piRPCClient, error)
	sessions       map[string]*chatSessionState
	focusedKey     string
	eventID        uint64
	history        []ChatEvent
	subs           map[chan ChatEvent]struct{}
	pending        map[string]pendingCommand
	nextCommand    uint64
	nextSessionSeq uint64
}

func newChatManager(ctx context.Context, server *Server) *chatManager {
	return &chatManager{
		ctx:    ctx,
		server: server,
		startRPC: func(ctx context.Context, opts pi.LaunchOptions) (piRPCClient, error) {
			return pi.Start(ctx, opts)
		},
		sessions: make(map[string]*chatSessionState),
		subs:     make(map[chan ChatEvent]struct{}),
		pending:  make(map[string]pendingCommand),
	}
}

func (m *chatManager) ActiveClient() piRPCClient {
	m.mu.Lock()
	defer m.mu.Unlock()
	session := m.focusedSessionLocked()
	if session == nil {
		return nil
	}
	return session.client
}

func (m *chatManager) Running() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	session := m.focusedSessionLocked()
	return session != nil && session.running
}

func (m *chatManager) Status() ChatStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.statusLocked(m.focusedSessionLocked())
}

func (m *chatManager) statusLocked(session *chatSessionState) ChatStatus {
	if session == nil {
		return ChatStatus{EventID: m.eventID}
	}
	return ChatStatus{
		Active:         session.client != nil,
		Running:        session.running,
		ConversationID: session.conversationID,
		SessionID:      session.sessionID,
		SessionPath:    session.sessionPath,
		Cwd:            session.cwd,
		Model:          session.model,
		ThinkingLevel:  session.thinkingLevel,
		EventID:        m.eventID,
	}
}

func (m *chatManager) focusedSessionLocked() *chatSessionState {
	if m.focusedKey != "" {
		if session := m.sessions[m.focusedKey]; session != nil && session.client != nil {
			return session
		}
	}
	var latest *chatSessionState
	for _, session := range m.sessions {
		if session == nil || session.client == nil {
			continue
		}
		if latest == nil || session.lastActive.After(latest.lastActive) {
			latest = session
		}
	}
	if latest != nil {
		m.focusedKey = latest.key
	}
	return latest
}

func (m *chatManager) sessionByClientLocked(client piRPCClient) *chatSessionState {
	if client == nil {
		return nil
	}
	for _, session := range m.sessions {
		if session != nil && session.client == client {
			return session
		}
	}
	return nil
}

func (m *chatManager) findSessionLocked(sessionID, sessionPath string) *chatSessionState {
	sessionID = strings.TrimSpace(sessionID)
	sessionPath = strings.TrimSpace(sessionPath)
	// Never fall back to focusedSessionLocked when no identifier is provided;
	// doing so would route a new or unqualified conversation into an unrelated
	// active pi process.
	if sessionID == "" && sessionPath == "" {
		return nil
	}
	for _, session := range m.sessions {
		if session == nil || session.client == nil {
			continue
		}
		if sessionPath != "" && sameLocalPath(sessionPath, session.sessionPath) {
			return session
		}
		if sessionID != "" && sessionID == session.sessionID {
			return session
		}
		if sessionID != "" {
			normalized := strings.ToLower(sessionID)
			if session.key == "new-id:"+normalized || session.key == "id:"+normalized {
				return session
			}
			if session.conversationID != "" && strings.EqualFold(sessionID, session.conversationID) {
				return session
			}
		}
	}
	return nil
}

func (m *chatManager) findSessionForRequestLocked(req ChatRequest) *chatSessionState {
	if found := m.findSessionLocked(req.sessionID(), req.sessionPath()); found != nil {
		return found
	}
	if convID := strings.TrimSpace(req.ConversationID); convID != "" && convID != strings.TrimSpace(req.sessionID()) {
		return m.findSessionLocked(convID, "")
	}
	return nil
}

func (m *chatManager) StatusFor(sessionID, sessionPath string) ChatStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.statusLocked(m.findSessionLocked(sessionID, sessionPath))
}

func (m *chatManager) ClientFor(req ChatRequest) (piRPCClient, chatSessionInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	session := m.findSessionForRequestLocked(req)
	if session == nil {
		return nil, chatSessionInfo{}, errors.New("no active pi session for this conversation; send a prompt first")
	}
	if convID := strings.TrimSpace(req.ConversationID); convID != "" && session.conversationID == "" {
		session.conversationID = convID
	}
	session.lastActive = time.Now()
	m.focusedKey = session.key
	return session.client, chatSessionInfo{
		ConversationID: session.conversationID,
		SessionID:      session.sessionID,
		SessionPath:    session.sessionPath,
		Cwd:            session.cwd,
		Model:          session.model,
		ThinkingLevel:  session.thinkingLevel,
	}, nil
}

func (m *chatManager) RunningFor(client piRPCClient) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	session := m.sessionByClientLocked(client)
	return session != nil && session.running
}

func (m *chatManager) Ensure(req ChatRequest) (piRPCClient, chatSessionInfo, error) {
	m.lifecycleMu.Lock()
	defer m.lifecycleMu.Unlock()

	info, key, err := m.resolveTarget(req)
	if err != nil {
		return nil, chatSessionInfo{}, err
	}
	convID := strings.TrimSpace(req.ConversationID)
	info.ConversationID = convID
	if info.SessionID == "" && info.SessionPath == "" {
		if temporaryID := firstNonEmpty(convID, strings.TrimSpace(req.sessionID())); temporaryID != "" {
			key = "new-id:" + strings.ToLower(temporaryID)
		} else {
			m.mu.Lock()
			m.nextSessionSeq++
			seq := m.nextSessionSeq
			m.mu.Unlock()
			key = fmt.Sprintf("new-seq:%d", seq)
		}
	}
	skills := req.Skills
	if len(skills) == 0 {
		skills = req.SelectedSkills
	}
	skillPaths := m.server.resolveSkillPaths(cleanStrings(skills), info.Cwd)

	m.mu.Lock()
	var oldClient piRPCClient
	existing := m.sessions[key]
	if existing == nil && (info.SessionID != "" || info.SessionPath != "" || convID != "") {
		existing = m.findSessionForRequestLocked(req)
	}
	if existing != nil && existing.client != nil {
		needRestart := strings.TrimSpace(existing.sessionPath) != "" &&
			len(missingSkillPathsLocked(existing.skills, skillPaths, existing.cwd)) > 0
		if !needRestart || existing.running {
			if convID != "" && existing.conversationID == "" {
				existing.conversationID = convID
			}
			existing.lastActive = time.Now()
			m.focusedKey = existing.key
			current := chatSessionInfo{
				ConversationID: existing.conversationID,
				SessionID:      existing.sessionID,
				SessionPath:    existing.sessionPath,
				Cwd:            existing.cwd,
				Model:          existing.model,
				ThinkingLevel:  existing.thinkingLevel,
			}
			m.mu.Unlock()
			return existing.client, current, nil
		}
		info.SessionID = existing.sessionID
		info.SessionPath = existing.sessionPath
		if info.ConversationID == "" {
			info.ConversationID = existing.conversationID
		}
		if info.Cwd == "" {
			info.Cwd = existing.cwd
		}
		key = sessionKeyFor(info)
		delete(m.sessions, existing.key)
		if m.focusedKey == existing.key {
			m.focusedKey = ""
		}
		oldClient = existing.client
	}
	m.mu.Unlock()
	if oldClient != nil {
		m.failPendingForClient(oldClient, errors.New("pi session reloading skills"))
		_ = oldClient.Close()
	}

	var (
		toolPreset = strings.TrimSpace(req.ToolPreset)
		codemode   = true
	)
	if m.server != nil && m.server.config != nil {
		settings, _ := m.server.config.LoadDesktopSettings()
		if settings != nil {
			if toolPreset == "" {
				toolPreset = settings.ToolPreset
			}
			codemode = settings.Codemode
		}
	}
	if req.Codemode != nil {
		codemode = *req.Codemode
	}
	launch := pi.LaunchOptions{
		Cwd:         info.Cwd,
		SessionPath: info.SessionPath,
		Model:       req.modelRef(),
		Thinking:    req.thinkingLevel(),
		ToolPreset:  toolPreset,
		Codemode:    codemode,
		Skills:      skillPaths,
	}
	client, err := m.startRPC(m.ctx, launch)
	if err != nil {
		return nil, chatSessionInfo{}, err
	}

	m.mu.Lock()
	session := &chatSessionState{
		key:            key,
		conversationID: info.ConversationID,
		client:         client,
		sessionID:      info.SessionID,
		sessionPath:    info.SessionPath,
		cwd:            info.Cwd,
		skills:         append([]string(nil), skillPaths...),
		lastActive:     time.Now(),
	}
	m.sessions[key] = session
	m.focusedKey = key
	m.mu.Unlock()

	go m.consume(client, session, info)
	m.syncPiSessionState(client, key, &info)
	m.publishBridgeForSession(info.ConversationID, info.SessionID, info.SessionPath, info.Cwd, false, "started", map[string]any{
		"conversationId": info.ConversationID,
		"sessionId":      info.SessionID,
		"sessionPath":    info.SessionPath,
		"sessionFile":    info.SessionPath,
		"cwd":            info.Cwd,
		"model":          info.Model,
		"thinkingLevel":  info.ThinkingLevel,
	})
	return client, info, nil
}

func sessionModelProviderAndID(model any) (string, string) {
	switch value := model.(type) {
	case map[string]any:
		return strings.TrimSpace(rawString(value, "provider")), strings.TrimSpace(rawString(value, "id"))
	case string:
		trimmed := strings.TrimSpace(value)
		if idx := strings.Index(trimmed, "/"); idx > 0 {
			return strings.TrimSpace(trimmed[:idx]), strings.TrimSpace(trimmed[idx+1:])
		}
		return "", trimmed
	default:
		return "", ""
	}
}

func (m *chatManager) LockSend(client piRPCClient) func() {
	m.mu.Lock()
	session := m.sessionByClientLocked(client)
	m.mu.Unlock()
	if session == nil {
		return func() {}
	}
	session.sendMu.Lock()
	return session.sendMu.Unlock
}

func (m *chatManager) SyncModelAndThinking(client piRPCClient, req ChatRequest) (chatSessionInfo, error) {
	m.mu.Lock()
	session := m.sessionByClientLocked(client)
	if session == nil {
		m.mu.Unlock()
		return chatSessionInfo{}, errors.New("pi session is no longer active")
	}
	curProvider, curModelID := sessionModelProviderAndID(session.model)
	curThinking := strings.TrimSpace(session.thinkingLevel)
	info := chatSessionInfo{
		ConversationID: session.conversationID,
		SessionID:      session.sessionID,
		SessionPath:    session.sessionPath,
		Cwd:            session.cwd,
		Model:          session.model,
		ThinkingLevel:  session.thinkingLevel,
	}
	m.mu.Unlock()

	reqProvider, reqModelID := req.modelProviderAndID()
	if reqProvider != "" && reqModelID != "" &&
		(!strings.EqualFold(reqProvider, curProvider) || !strings.EqualFold(reqModelID, curModelID)) {
		resp, err := m.Command(client, map[string]any{
			"type":     "set_model",
			"provider": reqProvider,
			"modelId":  reqModelID,
		}, 10*time.Second)
		if err != nil {
			return info, err
		}
		var updatedModel any = map[string]any{"provider": reqProvider, "id": reqModelID}
		if data, ok := resp.Raw["data"]; ok && data != nil {
			updatedModel = data
		}
		m.mu.Lock()
		if s := m.sessionByClientLocked(client); s != nil {
			s.model = updatedModel
			info.Model = updatedModel
		}
		m.mu.Unlock()
	}

	reqThinking := req.thinkingLevel()
	if reqThinking != "" && !strings.EqualFold(reqThinking, curThinking) {
		if _, err := m.Command(client, map[string]any{
			"type":  "set_thinking_level",
			"level": reqThinking,
		}, 10*time.Second); err != nil {
			return info, err
		}
		m.mu.Lock()
		if s := m.sessionByClientLocked(client); s != nil {
			s.thinkingLevel = reqThinking
			info.ThinkingLevel = reqThinking
		}
		m.mu.Unlock()
	}
	return info, nil
}

type rpcSessionState struct {
	SessionFile   string `json:"sessionFile"`
	SessionID     string `json:"sessionId"`
	Model         any    `json:"model"`
	ThinkingLevel string `json:"thinkingLevel"`
}

func (m *chatManager) syncPiSessionState(client piRPCClient, key string, info *chatSessionInfo) {
	response, err := m.Command(client, map[string]any{"type": "get_state"}, piGetStateTimeout)
	if err != nil {
		if m.server != nil && m.server.logger != nil {
			m.server.logger.Warn("pi get_state failed", "error", err)
		}
		return
	}
	state, ok := parseRPCSessionState(response.Raw)
	if !ok {
		if m.server != nil && m.server.logger != nil {
			m.server.logger.Warn("pi get_state returned no data")
		}
		return
	}

	if strings.TrimSpace(info.SessionPath) == "" && strings.TrimSpace(state.SessionFile) != "" {
		info.SessionPath = cleanSessionPath(state.SessionFile)
	}
	if strings.TrimSpace(info.SessionID) == "" {
		info.SessionID = strings.TrimSpace(state.SessionID)
	}
	info.Model = state.Model
	info.ThinkingLevel = strings.TrimSpace(state.ThinkingLevel)

	m.mu.Lock()
	session := m.sessions[key]
	if session != nil && session.client == client {
		if session.sessionPath == "" {
			session.sessionPath = info.SessionPath
		}
		if session.sessionID == "" {
			session.sessionID = info.SessionID
		}
		session.model = info.Model
		session.thinkingLevel = info.ThinkingLevel
		session.lastActive = time.Now()
		canonicalKey := sessionKeyFor(*info)
		if canonicalKey != "" && canonicalKey != key {
			delete(m.sessions, key)
			session.key = canonicalKey
			m.sessions[canonicalKey] = session
			if m.focusedKey == key {
				m.focusedKey = canonicalKey
			}
		}
	}
	m.mu.Unlock()
}

func parseRPCSessionState(raw map[string]any) (rpcSessionState, bool) {
	data, ok := raw["data"].(map[string]any)
	if !ok {
		return rpcSessionState{}, false
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return rpcSessionState{}, false
	}
	var state rpcSessionState
	if err := json.Unmarshal(encoded, &state); err != nil {
		return rpcSessionState{}, false
	}
	return state, true
}

func cleanSessionPath(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if abs, err := filepath.Abs(value); err == nil {
		return filepath.Clean(abs)
	}
	return filepath.Clean(value)
}

func (m *chatManager) resolveTarget(req ChatRequest) (chatSessionInfo, string, error) {
	info := chatSessionInfo{
		SessionID:   strings.TrimSpace(req.sessionID()),
		SessionPath: strings.TrimSpace(req.sessionPath()),
		Cwd:         strings.TrimSpace(req.projectPath()),
	}
	if info.SessionID != "" && info.SessionPath == "" {
		if m.server == nil || m.server.sessions == nil {
			info.SessionID = ""
		} else if item, ok := m.server.sessions.Session(info.SessionID); !ok {
			// Frontend-generated temporary ID for a brand new conversation: start a fresh pi session.
			info.SessionID = ""
		} else {
			info.SessionPath = item.FilePath
			if info.Cwd == "" {
				info.Cwd = firstNonEmpty(item.Cwd, item.ProjectPath)
			}
		}
	}
	if info.SessionPath != "" {
		if abs, err := filepath.Abs(info.SessionPath); err == nil {
			info.SessionPath = filepath.Clean(abs)
		} else {
			info.SessionPath = filepath.Clean(info.SessionPath)
		}
		if m.server != nil && m.server.sessions != nil && (info.SessionID == "" || info.Cwd == "") {
			for _, item := range m.server.sessions.Sessions() {
				if sameLocalPath(item.FilePath, info.SessionPath) {
					if info.SessionID == "" {
						info.SessionID = item.ID
					}
					if info.Cwd == "" {
						info.Cwd = firstNonEmpty(item.Cwd, item.ProjectPath)
					}
					break
				}
			}
		}
		if info.SessionID == "" || info.Cwd == "" {
			headerID, headerCwd := readSessionHeader(info.SessionPath)
			if info.SessionID == "" {
				info.SessionID = headerID
			}
			if info.Cwd == "" {
				info.Cwd = headerCwd
			}
		}
	}
	if info.Cwd == "" {
		info.Cwd = strings.TrimSpace(req.Cwd)
	}
	if info.Cwd == "" {
		if cwd, err := os.Getwd(); err == nil {
			info.Cwd = cwd
		}
	}
	return info, sessionKeyFor(info), nil
}

func sessionKeyFor(info chatSessionInfo) string {
	switch {
	case info.SessionPath != "":
		return "path:" + strings.ToLower(filepath.Clean(info.SessionPath))
	case info.SessionID != "":
		return "id:" + info.SessionID
	default:
		return "new:" + strings.ToLower(filepath.Clean(info.Cwd))
	}
}

func sameLocalPath(left, right string) bool {
	left = strings.TrimSpace(left)
	right = strings.TrimSpace(right)
	if left == "" || right == "" {
		return false
	}
	return strings.EqualFold(filepath.Clean(left), filepath.Clean(right))
}

func readSessionHeader(path string) (string, string) {
	file, err := os.Open(path)
	if err != nil {
		return "", ""
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	if !scanner.Scan() {
		return "", ""
	}
	var header struct {
		Type string `json:"type"`
		ID   string `json:"id"`
		Cwd  string `json:"cwd"`
	}
	if json.Unmarshal(scanner.Bytes(), &header) != nil || header.Type != "session" {
		return "", ""
	}
	return strings.TrimSpace(header.ID), strings.TrimSpace(header.Cwd)
}

func (m *chatManager) Command(client piRPCClient, payload map[string]any, timeout time.Duration) (pi.RPCEvent, error) {
	if client == nil {
		return pi.RPCEvent{}, errors.New("no active pi session")
	}
	m.mu.Lock()
	session := m.sessionByClientLocked(client)
	if session == nil {
		m.mu.Unlock()
		return pi.RPCEvent{}, errors.New("pi session is no longer active")
	}
	m.nextCommand++
	id := fmt.Sprintf("pi-desktop-%d", m.nextCommand)
	responseCh := make(chan pi.RPCEvent, 1)
	m.pending[id] = pendingCommand{
		response: responseCh,
		client:   client,
		runEpoch: session.runEpoch,
	}
	m.mu.Unlock()

	payload["id"] = id
	if err := client.SendCommand(payload); err != nil {
		m.removePending(id)
		return pi.RPCEvent{}, fmt.Errorf("send %s: %w", payload["type"], err)
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case response := <-responseCh:
		m.removePending(id)
		if !response.Success {
			message := strings.TrimSpace(response.ErrorText)
			if message == "" {
				message = "pi command failed"
			}
			return response, errors.New(message)
		}
		return response, nil
	case <-timer.C:
		m.removePending(id)
		return pi.RPCEvent{}, fmt.Errorf("pi %s response timed out after %s", payload["type"], timeout)
	case <-m.ctx.Done():
		m.removePending(id)
		return pi.RPCEvent{}, errors.New("bridge is shutting down")
	}
}

func (m *chatManager) Send(payload map[string]any) error {
	client := m.ActiveClient()
	if client == nil {
		return errors.New("no active pi session")
	}
	return client.SendCommand(payload)
}

func (m *chatManager) removePending(id string) {
	m.mu.Lock()
	delete(m.pending, id)
	m.mu.Unlock()
}

func (m *chatManager) failPendingForClient(client piRPCClient, err error) {
	message := "pi process exited"
	if err != nil {
		message = err.Error()
	}
	m.mu.Lock()
	for id, pending := range m.pending {
		if pending.client != client {
			continue
		}
		delete(m.pending, id)
		select {
		case pending.response <- pi.RPCEvent{
			Type:      "response",
			Success:   false,
			ErrorText: message,
		}:
		default:
		}
	}
	m.mu.Unlock()
}

func (m *chatManager) consume(client piRPCClient, state *chatSessionState, info chatSessionInfo) {
	defer m.failPendingForClient(client, errors.New("pi process exited"))
	for event := range client.Events() {
		m.mu.Lock()
		current := m.sessionByClientLocked(client) == state
		m.mu.Unlock()
		if !current {
			continue
		}
		if event.Type == "response" {
			id := rawString(event.Raw, "id")
			if id != "" {
				m.mu.Lock()
				pending, ok := m.pending[id]
				if ok && event.Command == "prompt" && event.Success &&
					event.Disposition != "handled" && pending.runEpoch == state.runEpoch {
					state.running = true
					state.lastActive = time.Now()
				}
				m.mu.Unlock()
				if ok {
					select {
					case pending.response <- event:
					default:
					}
				}
			}
		}
		var workspaceSeq uint64
		switch event.Type {
		case "agent_start":
			m.setRunningFor(client, true)
		case "agent_settled":
			workspaceSeq = m.settleClient(client)
		}
		m.mu.Lock()
		current = m.sessionByClientLocked(client) == state
		conversationID, sessionID, sessionPath, cwd := state.conversationID, state.sessionID, state.sessionPath, state.cwd
		if current {
			state.lastActive = time.Now()
		}
		m.mu.Unlock()
		if !current {
			continue
		}
		var (
			data []byte
			err  error
		)
		if event.Raw != nil {
			rawEvent := make(map[string]any, len(event.Raw)+3)
			for key, value := range event.Raw {
				rawEvent[key] = value
			}
			if conversationID != "" {
				rawEvent["conversationId"] = conversationID
			}
			if sessionID != "" {
				rawEvent["sessionId"] = sessionID
			}
			if sessionPath != "" {
				rawEvent["sessionPath"] = sessionPath
			}
			data, err = json.Marshal(rawEvent)
		}
		if err != nil || event.Raw == nil {
			data, _ = json.Marshal(event)
		}
		m.publish(data)
		if workspaceSeq > 0 {
			go m.publishWorkspaceDiff(client, state, cwd, workspaceSeq)
		}
	}

	m.mu.Lock()
	current := m.sessionByClientLocked(client) == state
	conversationID, sessionID, sessionPath, cwd := state.conversationID, state.sessionID, state.sessionPath, state.cwd
	if current {
		for key, session := range m.sessions {
			if session == state {
				delete(m.sessions, key)
				if m.focusedKey == key {
					m.focusedKey = ""
				}
				break
			}
		}
		state.running = false
	}
	m.mu.Unlock()
	if current {
		m.publishBridgeForSession(conversationID, sessionID, sessionPath, cwd, false, "exited", nil)
	}
}

func (m *chatManager) setRunningFor(client piRPCClient, value bool) {
	m.mu.Lock()
	if session := m.sessionByClientLocked(client); session != nil {
		session.running = value
		session.lastActive = time.Now()
	}
	m.mu.Unlock()
}

func (m *chatManager) settleClient(client piRPCClient) uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if session := m.sessionByClientLocked(client); session != nil {
		session.running = false
		session.runEpoch++
		session.workspaceSeq++
		session.lastActive = time.Now()
		return session.workspaceSeq
	}
	return 0
}

func (m *chatManager) publishWorkspaceDiff(client piRPCClient, state *chatSessionState, cwd string, seq uint64) {
	ctx, cancel := context.WithTimeout(m.ctx, 15*time.Second)
	defer cancel()
	summary, err := workspaceDiff(ctx, cwd)

	m.mu.Lock()
	current := m.sessionByClientLocked(client) == state && state.workspaceSeq == seq
	status := ChatStatus{
		ConversationID: state.conversationID,
		SessionID:      state.sessionID,
		SessionPath:    state.sessionPath,
		Cwd:            state.cwd,
	}
	m.mu.Unlock()
	if !current {
		return
	}

	payload := map[string]any{
		"type":           "workspace_diff",
		"conversationId": status.ConversationID,
		"sessionId":      status.SessionID,
		"sessionPath":    status.SessionPath,
		"cwd":            status.Cwd,
		"filesChanged": 0,
		"additions":    0,
		"deletions":    0,
		"summary":      "",
		"files":        []session.ChangedFile{},
		"changedFiles": []session.ChangedFile{},
		"fileCount":    0,
		"runId":        seq,
		"at":           time.Now(),
	}
	if err != nil {
		payload["status"] = "unavailable"
		payload["error"] = err.Error()
	} else {
		payload["status"] = "ready"
		payload["repoRoot"] = summary.RepoRoot
		payload["filesChanged"] = summary.FilesChanged
		payload["additions"] = summary.Additions
		payload["deletions"] = summary.Deletions
		payload["summary"] = summary.Summary()
		payload["files"] = nonNil(summary.Files)
		payload["changedFiles"] = nonNil(summary.Files)
		payload["fileCount"] = summary.FilesChanged
	}
	data, marshalErr := json.Marshal(payload)
	if marshalErr == nil {
		m.publish(data)
	}
}

func (m *chatManager) publishBridge(status string, extra map[string]any) {
	statusInfo := m.Status()
	m.publishBridgeForSession(
		statusInfo.ConversationID,
		statusInfo.SessionID,
		statusInfo.SessionPath,
		statusInfo.Cwd,
		statusInfo.Running,
		status,
		extra,
	)
}

func (m *chatManager) publishBridgeForSession(conversationID, sessionID, sessionPath, cwd string, running bool, status string, extra map[string]any) {
	payload := map[string]any{
		"type":           "bridge_status",
		"status":         status,
		"at":             time.Now(),
		"conversationId": conversationID,
		"sessionId":      sessionID,
		"sessionPath":    sessionPath,
		"cwd":            cwd,
		"running":        running,
	}
	for key, value := range extra {
		payload[key] = value
	}
	data, _ := json.Marshal(payload)
	m.publish(data)
}

func (m *chatManager) publish(data []byte) {
	m.mu.Lock()
	m.eventID++
	event := ChatEvent{ID: m.eventID, Data: append([]byte(nil), data...), At: time.Now()}
	m.history = append(m.history, event)
	if len(m.history) > maxSSEHistory {
		m.history = append([]ChatEvent(nil), m.history[len(m.history)-maxSSEHistory:]...)
	}
	for ch := range m.subs {
		select {
		case ch <- event:
		default:
		}
	}
	m.mu.Unlock()
}

func (m *chatManager) Attach(afterID uint64, includeAll bool) ([]ChatEvent, <-chan ChatEvent, func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	channel := make(chan ChatEvent, 512)
	m.subs[channel] = struct{}{}
	var history []ChatEvent
	for _, event := range m.history {
		if includeAll || (afterID > 0 && event.ID > afterID) {
			history = append(history, event)
		}
	}
	cancel := func() {
		m.mu.Lock()
		delete(m.subs, channel)
		m.mu.Unlock()
	}
	return history, channel, cancel
}

func (m *chatManager) Close() {
	m.lifecycleMu.Lock()
	m.mu.Lock()
	clients := make([]piRPCClient, 0, len(m.sessions))
	for key, session := range m.sessions {
		if session != nil && session.client != nil {
			clients = append(clients, session.client)
		}
		delete(m.sessions, key)
	}
	m.focusedKey = ""
	m.mu.Unlock()
	m.lifecycleMu.Unlock()
	for _, client := range clients {
		m.failPendingForClient(client, errors.New("bridge is shutting down"))
		_ = client.Close()
	}
}

// ---------------------------------------------------------------------------
// JSON / HTTP helpers
// ---------------------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		slog.Debug("write json response", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"ok": false, "error": message})
}

func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, session.ErrSessionNotFound), errors.Is(err, session.ErrProjectNotFound),
		errors.Is(err, config.ErrModelNotFound), errors.Is(err, config.ErrProviderNotFound),
		errors.Is(err, config.ErrMCPServerNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, config.ErrModelExists):
		writeError(w, http.StatusConflict, err.Error())
	default:
		message := err.Error()
		if strings.Contains(message, "is required") || strings.Contains(message, "must be absolute") ||
			strings.Contains(message, "invalid") {
			writeError(w, http.StatusBadRequest, message)
			return
		}
		writeError(w, http.StatusInternalServerError, message)
	}
}

func writeChatError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}
	if strings.Contains(err.Error(), "pi CLI not found") {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	if errors.Is(err, session.ErrSessionNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeError(w, http.StatusBadGateway, err.Error())
}

func decodeJSONBody(w http.ResponseWriter, r *http.Request, dst any) error {
	if r.Body == nil {
		return io.EOF
	}
	defer r.Body.Close()
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBody))
	return decoder.Decode(dst)
}

func readObjectBody(w http.ResponseWriter, r *http.Request) (map[string]json.RawMessage, error) {
	var raw map[string]json.RawMessage
	if err := decodeJSONBody(w, r, &raw); err != nil {
		return nil, err
	}
	if raw == nil {
		raw = map[string]json.RawMessage{}
	}
	return raw, nil
}

func normalizeSettingsAliases(patch map[string]json.RawMessage) {
	aliases := map[string]string{
		"codemodeEnabled": "codemode",
		"memlog":          "memlogEnabled",
	}
	for from, to := range aliases {
		if value, ok := patch[from]; ok {
			if _, exists := patch[to]; !exists {
				patch[to] = value
			}
			delete(patch, from)
		}
	}
}

func validateSettingsPatch(patch map[string]json.RawMessage) error {
	if value, ok := patch["theme"]; ok {
		var text string
		if err := json.Unmarshal(value, &text); err != nil || !config.ValidTheme(text) {
			return fmt.Errorf("invalid theme")
		}
	}
	if value, ok := patch["language"]; ok {
		var text string
		if err := json.Unmarshal(value, &text); err != nil || !config.ValidLanguage(text) {
			return fmt.Errorf("invalid language")
		}
	}
	if value, ok := patch["toolPreset"]; ok {
		var text string
		if err := json.Unmarshal(value, &text); err != nil || !config.ValidToolPreset(text) {
			return fmt.Errorf("invalid toolPreset")
		}
	}
	if value, ok := patch["mcpExposure"]; ok {
		var text string
		if err := json.Unmarshal(value, &text); err != nil || !config.ValidMCPExposure(text) {
			return fmt.Errorf("invalid mcpExposure")
		}
	}
	if value, ok := patch["shortcuts"]; ok {
		var shortcuts map[string]string
		if err := json.Unmarshal(value, &shortcuts); err != nil {
			return fmt.Errorf("invalid shortcuts")
		}
	}
	return nil
}

// mergeSettingsPatch merges patch into base. Top-level objects are merged
// key-by-key so partial nested updates (for example a single shortcut) do not
// discard sibling keys from the current settings.
func mergeSettingsPatch(base, patch map[string]json.RawMessage) error {
	for key, value := range patch {
		current, ok := base[key]
		if !ok {
			base[key] = value
			continue
		}
		merged, mergeable, err := mergeJSONObjects(current, value)
		if err != nil {
			return fmt.Errorf("merge %s: %w", key, err)
		}
		if mergeable {
			base[key] = merged
			continue
		}
		base[key] = value
	}
	return nil
}

func mergeJSONObjects(base, patch json.RawMessage) (json.RawMessage, bool, error) {
	var baseObject map[string]json.RawMessage
	if err := json.Unmarshal(base, &baseObject); err != nil || baseObject == nil {
		return nil, false, nil
	}
	var patchObject map[string]json.RawMessage
	if err := json.Unmarshal(patch, &patchObject); err != nil || patchObject == nil {
		return nil, false, nil
	}
	for key, value := range patchObject {
		baseObject[key] = value
	}
	encoded, err := json.Marshal(baseObject)
	if err != nil {
		return nil, false, err
	}
	return encoded, true, nil
}

func rawStringValue(raw map[string]json.RawMessage, keys ...string) string {
	for _, key := range keys {
		value, ok := raw[key]
		if !ok {
			continue
		}
		var text string
		if err := json.Unmarshal(value, &text); err == nil && strings.TrimSpace(text) != "" {
			return strings.TrimSpace(text)
		}
	}
	return ""
}

func rawBoolValue(raw map[string]json.RawMessage, keys ...string) *bool {
	for _, key := range keys {
		value, ok := raw[key]
		if !ok {
			continue
		}
		var flag bool
		if err := json.Unmarshal(value, &flag); err == nil {
			return &flag
		}
	}
	return nil
}

func rawString(raw map[string]any, keys ...string) string {
	current := any(raw)
	for _, key := range keys {
		object, ok := current.(map[string]any)
		if !ok {
			return ""
		}
		current, ok = object[key]
		if !ok {
			return ""
		}
	}
	if text, ok := current.(string); ok {
		return text
	}
	return ""
}

// rawStringSlice reads a string array from a nested raw JSON object. It
// returns nil when the path does not exist so callers can distinguish a
// missing field from an empty queue.
func rawStringSlice(raw map[string]any, keys ...string) []string {
	current := any(raw)
	for _, key := range keys {
		object, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		current, ok = object[key]
		if !ok {
			return nil
		}
	}
	values, ok := current.([]any)
	if !ok {
		if items, ok := current.([]string); ok {
			return append([]string(nil), items...)
		}
		return nil
	}
	result := make([]string, 0, len(values))
	for _, value := range values {
		if text, ok := value.(string); ok {
			result = append(result, text)
		}
	}
	return result
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func rawBool(raw map[string]any, keys ...string) bool {
	current := any(raw)
	for _, key := range keys {
		object, ok := current.(map[string]any)
		if !ok {
			return false
		}
		current, ok = object[key]
		if !ok {
			return false
		}
	}
	flag, _ := current.(bool)
	return flag
}

func splitModelRef(value string) (string, string) {
	value = strings.TrimSpace(value)
	if index := strings.Index(value, "/"); index > 0 && index < len(value)-1 {
		return value[:index], value[index+1:]
	}
	return "", value
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func firstLine(value string) string {
	if index := strings.IndexAny(value, "\r\n"); index >= 0 {
		return strings.TrimSpace(value[:index])
	}
	return strings.TrimSpace(value)
}

func truncateString(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "…"
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func nonNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

func cleanStrings(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			out = append(out, strings.TrimSpace(value))
		}
	}
	return out
}

func cleanSkillPath(value, cwd string) string {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, `"'`)
	if strings.HasPrefix(strings.ToLower(value), "file://") {
		value = value[len("file://"):]
	}
	if value == "~" || strings.HasPrefix(value, "~/") || strings.HasPrefix(value, `~\`) {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			if value == "~" {
				value = home
			} else {
				value = filepath.Join(home, value[2:])
			}
		}
	}
	if value == "" {
		return ""
	}
	if !filepath.IsAbs(value) {
		base := strings.TrimSpace(cwd)
		if base == "" {
			base = "."
		}
		if abs, err := filepath.Abs(filepath.Join(base, value)); err == nil {
			value = abs
		}
	}
	return filepath.Clean(value)
}

func skillTargetForInfo(skill config.SkillInfo) string {
	path := strings.TrimSpace(skill.Path)
	dir := strings.TrimSpace(skill.Dir)
	if strings.EqualFold(filepath.Base(path), "SKILL.md") {
		return firstNonEmpty(dir, filepath.Dir(path))
	}
	if strings.EqualFold(filepath.Ext(path), ".md") {
		return path
	}
	return firstNonEmpty(dir, path)
}

func addProjectSkillsToIndex(cwd string, add func(name, target string)) {
	if strings.TrimSpace(cwd) == "" {
		return
	}
	for _, rel := range []string{filepath.Join(".pi", "skills"), filepath.Join(".agents", "skills")} {
		root := filepath.Join(cwd, rel)
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			full := filepath.Join(root, entry.Name())
			if entry.IsDir() {
				skillFile := filepath.Join(full, "SKILL.md")
				if info, err := os.Stat(skillFile); err == nil && !info.IsDir() {
					name := readSkillFrontmatterName(skillFile)
					if name == "" {
						name = entry.Name()
					}
					add(name, full)
					add(entry.Name(), full)
				}
				continue
			}
			if strings.EqualFold(filepath.Ext(entry.Name()), ".md") {
				name := readSkillFrontmatterName(full)
				if name == "" {
					name = strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
				}
				add(name, full)
				add(strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())), full)
			}
		}
	}
}

func readSkillFrontmatterName(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return ""
	}
	for i := 1; i < len(lines) && i < 64; i++ {
		line := strings.TrimSpace(lines[i])
		if line == "---" || line == "..." {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "name:") {
			value := strings.TrimSpace(line[len("name:"):])
			value = strings.Trim(value, `"'`)
			if value != "" {
				return value
			}
		}
	}
	return ""
}

func (s *Server) resolveSkillPaths(values []string, cwdHint ...string) []string {
	if len(values) == 0 {
		return nil
	}
	cwd := ""
	if len(cwdHint) > 0 {
		cwd = strings.TrimSpace(cwdHint[0])
	}
	byName := make(map[string]string)
	add := func(name, target string) {
		name = strings.ToLower(strings.TrimSpace(name))
		target = cleanSkillPath(target, cwd)
		if name != "" && target != "" {
			byName[name] = target
		}
	}
	if s != nil && s.config != nil {
		if skills, err := s.config.ListSkills(); err == nil {
			for _, skill := range skills {
				target := skillTargetForInfo(skill)
				if target == "" {
					continue
				}
				cleaned := cleanSkillPath(target, cwd)
				key := strings.ToLower(strings.TrimSpace(skill.Name))
				if key != "" {
					if _, exists := byName[key]; !exists {
						byName[key] = cleaned
					}
				}
				baseKey := strings.ToLower(filepath.Base(cleaned))
				if _, exists := byName[baseKey]; !exists {
					byName[baseKey] = cleaned
				}
				base := filepath.Base(skill.Path)
				if !strings.EqualFold(base, "SKILL.md") && strings.EqualFold(filepath.Ext(base), ".md") {
					stem := strings.ToLower(strings.TrimSuffix(base, filepath.Ext(base)))
					if _, exists := byName[stem]; !exists {
						byName[stem] = cleaned
					}
				}
				byName[strings.ToLower(cleaned)] = cleaned
			}
		}
	}
	addProjectSkillsToIndex(cwd, add)

	resolved := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	push := func(path string) {
		if path == "" {
			return
		}
		key := strings.ToLower(filepath.Clean(path))
		if _, exists := seen[key]; exists {
			return
		}
		seen[key] = struct{}{}
		resolved = append(resolved, filepath.Clean(path))
	}
	for _, raw := range values {
		value := strings.TrimSpace(raw)
		if value == "" {
			continue
		}
		trimmed := strings.Trim(value, `"'`)
		isPathLike := filepath.IsAbs(trimmed)
		if !isPathLike {
			if strings.HasPrefix(trimmed, "~") || strings.HasPrefix(strings.ToLower(trimmed), "file://") {
				isPathLike = true
			} else if candidate := cleanSkillPath(trimmed, cwd); candidate != "" {
				if info, err := os.Stat(candidate); err == nil {
					isPathLike = info.IsDir() || strings.EqualFold(filepath.Ext(candidate), ".md")
				}
			}
		}
		if isPathLike {
			push(cleanSkillPath(trimmed, cwd))
			continue
		}
		if mapped := byName[strings.ToLower(trimmed)]; mapped != "" {
			push(mapped)
			continue
		}
		push(cleanSkillPath(trimmed, cwd))
	}
	return resolved
}

func isDefaultDiscoveredSkillPath(path string) bool {
	cleaned := strings.ToLower(filepath.Clean(path))
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return false
	}
	for _, root := range []string{
		filepath.Join(home, ".pi", "agent", "skills"),
		filepath.Join(home, ".agents", "skills"),
	} {
		rel, relErr := filepath.Rel(strings.ToLower(filepath.Clean(root)), cleaned)
		if relErr == nil && (rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))) {
			return true
		}
	}
	return false
}

func missingSkillPathsLocked(current, requested []string, _ string) []string {
	if len(requested) == 0 {
		return nil
	}
	have := make(map[string]struct{}, len(current))
	for _, item := range current {
		if item != "" {
			have[strings.ToLower(filepath.Clean(item))] = struct{}{}
		}
	}
	var missing []string
	for _, item := range requested {
		if item == "" {
			continue
		}
		key := strings.ToLower(filepath.Clean(item))
		if _, ok := have[key]; ok {
			continue
		}
		if isDefaultDiscoveredSkillPath(key) {
			continue
		}
		missing = append(missing, item)
	}
	return missing
}

func mergedEnv(overrides map[string]string) []string {
	env := os.Environ()
	for key, value := range overrides {
		env = append(env, key+"="+value)
	}
	return env
}

func contentTypeFor(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".woff2":
		return "font/woff2"
	case ".woff":
		return "font/woff"
	case ".png":
		return "image/png"
	default:
		if value := mime.TypeByExtension(filepath.Ext(name)); value != "" {
			return value
		}
		return "application/octet-stream"
	}
}

func writeSSE(w io.Writer, id uint64, payload any) {
	if id > 0 {
		fmt.Fprintf(w, "id: %d\n", id)
	}
	data, err := json.Marshal(payload)
	if err != nil {
		data = []byte(`{"type":"bridge_error","error":"encode event"}`)
	}
	fmt.Fprintf(w, "data: %s\n\n", data)
}

type limitedWriter struct {
	writer    io.Writer
	remaining int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.remaining <= 0 {
		return len(p), nil
	}
	if len(p) > w.remaining {
		p = p[:w.remaining]
	}
	n, err := w.writer.Write(p)
	w.remaining -= n
	return n, err
}
