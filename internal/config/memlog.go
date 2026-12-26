package config

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	// MemlogExeEnv overrides the memlog executable path.
	MemlogExeEnv = "MEMLOG_EXE"

	// MemlogExeName is the executable name looked up next to the running
	// pi-desktop binary and on PATH.
	MemlogExeName = "memlog.exe"

	// createNoWindow is the Windows CreateProcess flag that prevents a console
	// window from flashing when a child process starts.
	createNoWindow = 0x08000000
)

// ResolveMemlogExecutable locates the memlog binary without any hardcoded,
// machine-specific paths. Lookup order:
//
//  1. the MEMLOG_EXE environment variable;
//  2. memlog.exe shipped next to the running pi-desktop executable;
//  3. memlog / memlog.exe on PATH.
//
// It returns "" when memlog is not installed; callers then degrade gracefully
// and report the memory feature as unavailable.
func ResolveMemlogExecutable() string {
	if exe := strings.TrimSpace(os.Getenv(MemlogExeEnv)); exe != "" {
		return expandTilde(exe)
	}
	if self, err := os.Executable(); err == nil {
		if candidate := filepath.Join(filepath.Dir(self), MemlogExeName); isRegularFile(candidate) {
			return candidate
		}
	}
	for _, name := range []string{"memlog", MemlogExeName} {
		if path, err := exec.LookPath(name); err == nil && strings.TrimSpace(path) != "" {
			return path
		}
	}
	return ""
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// SearchHit is one memlog search result.
type SearchHit struct {
	EventID      string  `json:"event_id"`
	SessionID    string  `json:"session_id"`
	ProjectRoot  string  `json:"project_root"`
	Timestamp    int64   `json:"timestamp"`
	Score        float64 `json:"score"`
	Stale        bool    `json:"stale"`
	Snippet      string  `json:"snippet"`
	TouchedFiles string  `json:"touched_files"`
}

// SearchResult is an alias for SearchHit.
type SearchResult = SearchHit

// SleepReport summarizes one memlog sleep pass.
type SleepReport struct {
	Mode    string `json:"mode"`
	Indexed int64  `json:"indexed"`
	Stale   int64  `json:"stale"`
	Issues  int64  `json:"issues"`
}

// Memlog wraps the memlog.exe CLI. Every call starts a real child process with
// CREATE_NO_WINDOW, so the desktop UI never flashes a console window.
type Memlog struct {
	ExePath string
	DataDir string
	Timeout time.Duration
}

// NewMemlog creates a memlog client for dataDir. The executable is resolved
// via ResolveMemlogExecutable (MEMLOG_EXE env, next to this binary, PATH).
func NewMemlog(dataDir string) *Memlog {
	return &Memlog{
		ExePath: ResolveMemlogExecutable(),
		DataDir: strings.TrimSpace(dataDir),
		Timeout: 5 * time.Minute,
	}
}

// NewMemlogWithExecutable creates a memlog client with an explicit executable.
func NewMemlogWithExecutable(exePath, dataDir string) *Memlog {
	m := NewMemlog(dataDir)
	if strings.TrimSpace(exePath) != "" {
		m.ExePath = expandTilde(strings.TrimSpace(exePath))
	}
	return m
}

// DefaultMemlog creates a client using the default agent directory's memlog
// data directory.
func DefaultMemlog() *Memlog {
	if store, err := DefaultStore(); err == nil {
		return NewMemlog(store.MemlogDataDir())
	}
	return NewMemlog("")
}

// MemlogFromStore uses the memlogDataDir, memlogExe and enabled flag from
// desktop settings. An explicit memlogExe in settings wins over the automatic
// lookup performed by NewMemlog.
func MemlogFromStore(store *Store) (*Memlog, error) {
	settings, err := store.LoadDesktopSettings()
	if err != nil {
		return nil, err
	}
	dataDir := settings.MemlogDataDir
	if strings.TrimSpace(dataDir) == "" {
		dataDir = store.MemlogDataDir()
	}
	client := NewMemlog(dataDir)
	if exe := strings.TrimSpace(settings.MemlogExe); exe != "" {
		client.ExePath = expandTilde(exe)
	}
	return client, nil
}

// Available reports whether the configured memlog executable exists.
func (m *Memlog) Available() bool {
	if m == nil || strings.TrimSpace(m.ExePath) == "" {
		return false
	}
	info, err := os.Stat(m.ExePath)
	return err == nil && !info.IsDir()
}

func (m *Memlog) executable() (string, error) {
	if m == nil {
		return "", errors.New("memlog client is nil")
	}
	exe := strings.TrimSpace(m.ExePath)
	if exe == "" {
		return "", errors.New("memlog executable path is empty")
	}
	if info, err := os.Stat(exe); err != nil {
		return "", fmt.Errorf("memlog executable not found at %s: %w", exe, err)
	} else if info.IsDir() {
		return "", fmt.Errorf("memlog executable path is a directory: %s", exe)
	}
	return exe, nil
}

func (m *Memlog) dataDirArg() (string, error) {
	if m == nil || strings.TrimSpace(m.DataDir) == "" {
		return "", nil
	}
	dir := expandTilde(strings.TrimSpace(m.DataDir))
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create memlog data directory %s: %w", dir, err)
	}
	return dir, nil
}

func (m *Memlog) run(args ...string) (string, string, error) {
	exe, err := m.executable()
	if err != nil {
		return "", "", err
	}
	dataDir, err := m.dataDirArg()
	if err != nil {
		return "", "", err
	}
	if dataDir != "" {
		args = append(args, "--data-dir", dataDir)
	}
	timeout := m.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return "", "", fmt.Errorf("memlog %s timed out after %s", strings.Join(args, " "), timeout)
	}
	if runErr != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = strings.TrimSpace(stdout.String())
		}
		if detail != "" {
			return "", "", fmt.Errorf("memlog %s: %w: %s", args[0], runErr, detail)
		}
		return "", "", fmt.Errorf("memlog %s: %w", args[0], runErr)
	}
	return stdout.String(), stderr.String(), nil
}

// Init creates the memlog data directory layout. It is idempotent.
func (m *Memlog) Init() error {
	_, _, err := m.run("init")
	return err
}

// Search runs a BM25 search over the L2 event log. limit <= 0 uses memlog's
// default of 10. projectRoot may be empty to search every project.
func (m *Memlog) Search(query, projectRoot string, limit int) ([]SearchHit, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errors.New("memlog search query is required")
	}
	if limit <= 0 {
		limit = 10
	}
	args := []string{"search", "--query", query, "--limit", strconv.Itoa(limit), "--json"}
	if root := strings.TrimSpace(projectRoot); root != "" {
		args = append(args, "--project-root", root)
	}
	stdout, _, err := m.run(args...)
	if err != nil {
		return nil, err
	}
	payload := bytes.TrimPrefix([]byte(stdout), []byte{0xEF, 0xBB, 0xBF})
	payload = bytes.TrimSpace(payload)
	if len(payload) == 0 {
		return []SearchHit{}, nil
	}
	var hits []SearchHit
	if err := json.Unmarshal(payload, &hits); err != nil {
		return nil, fmt.Errorf("parse memlog search JSON: %w", err)
	}
	if hits == nil {
		hits = []SearchHit{}
	}
	return hits, nil
}

var sleepShallowPattern = regexp.MustCompile(`indexed=(\d+)\s+stale=(\d+)`)
var sleepDeepPattern = regexp.MustCompile(`indexed=(\d+)\s+stale=(\d+)\s+issues=(\d+)`)
var ingestCountPattern = regexp.MustCompile(`ingested\s+(\d+)\s+event`)

// Sleep runs a shallow or deep memory consolidation pass. mode accepts
// "shallow", "light", "deep", or "" (shallow).
func (m *Memlog) Sleep(mode string) error {
	_, err := m.SleepReport(mode)
	return err
}

// sleepJSON is the structured output of `memlog sleep --json` (memlog >= the
// 2026-12 engine). Counters are also parsed from plain text as a fallback for
// older builds.
type sleepJSON struct {
	Mode    string `json:"mode"`
	Indexed int64  `json:"indexed"`
	Stale   int64  `json:"stale"`
	Issues  int64  `json:"issues"`
}

func parseSleepJSON(stdout string) (sleepJSON, bool) {
	payload := bytes.TrimPrefix([]byte(strings.TrimSpace(stdout)), []byte{0xEF, 0xBB, 0xBF})
	var parsed sleepJSON
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return sleepJSON{}, false
	}
	return parsed, true
}

// SleepReport runs a sleep pass and returns its parsed counters.
func (m *Memlog) SleepReport(mode string) (SleepReport, error) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	switch mode {
	case "", "shallow", "light", "quick":
		mode = "shallow"
	case "deep", "full":
		mode = "deep"
	default:
		return SleepReport{}, fmt.Errorf("invalid memlog sleep mode %q (want shallow or deep)", mode)
	}
	// Sleep takes locks inside the l1/l2 layout; make sure a freshly created
	// data directory is initialized first (init is idempotent).
	if err := m.Init(); err != nil {
		return SleepReport{}, err
	}
	args := []string{"sleep", "--json"}
	if mode == "deep" {
		args = append(args, "--deep")
	}
	stdout, _, err := m.run(args...)
	if err != nil {
		return SleepReport{}, err
	}
	if parsed, ok := parseSleepJSON(stdout); ok {
		report := SleepReport{Mode: mode, Indexed: parsed.Indexed, Stale: parsed.Stale, Issues: parsed.Issues}
		if strings.TrimSpace(parsed.Mode) != "" {
			report.Mode = strings.TrimSpace(parsed.Mode)
		}
		return report, nil
	}
	// Fallback: older memlog builds print plain text counters.
	report := SleepReport{Mode: mode}
	text := strings.TrimSpace(stdout)
	if mode == "deep" {
		if parts := sleepDeepPattern.FindStringSubmatch(text); len(parts) == 4 {
			report.Indexed, _ = strconv.ParseInt(parts[1], 10, 64)
			report.Stale, _ = strconv.ParseInt(parts[2], 10, 64)
			report.Issues, _ = strconv.ParseInt(parts[3], 10, 64)
		}
	} else if parts := sleepShallowPattern.FindStringSubmatch(text); len(parts) == 3 {
		report.Indexed, _ = strconv.ParseInt(parts[1], 10, 64)
		report.Stale, _ = strconv.ParseInt(parts[2], 10, 64)
	}
	return report, nil
}

// Ingest incrementally imports a pi sessions directory (or one JSONL file).
func (m *Memlog) Ingest(sessionsDir string) error {
	_, err := m.IngestCount(sessionsDir)
	return err
}

// IngestCount ingests pi sessions and returns the number of imported events.
func (m *Memlog) IngestCount(sessionsDir string) (int64, error) {
	source := strings.TrimSpace(sessionsDir)
	if source == "" {
		return 0, errors.New("memlog ingest source is required")
	}
	source = expandTilde(source)
	if abs, err := filepath.Abs(source); err == nil {
		source = abs
	}
	if _, err := os.Stat(source); err != nil {
		return 0, fmt.Errorf("memlog ingest source not found: %s: %w", source, err)
	}
	// Ingest acquires locks inside the data directory layout; initialize a
	// fresh directory first (init is idempotent) or the lock file is missing.
	if err := m.Init(); err != nil {
		return 0, err
	}
	stdout, _, err := m.run("ingest", "--source", source)
	if err != nil {
		return 0, err
	}
	if parts := ingestCountPattern.FindStringSubmatch(stdout); len(parts) == 2 {
		count, _ := strconv.ParseInt(parts[1], 10, 64)
		return count, nil
	}
	return 0, nil
}
