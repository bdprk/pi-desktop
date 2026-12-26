package session

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var testLocation = time.FixedZone("CST", 8*60*60)

func fixedNow() time.Time {
	return time.Date(2026, 12, 23, 12, 0, 0, 0, testLocation)
}

func TestDefaultSessionsDirHonorsAgentDirEnvironment(t *testing.T) {
	home := t.TempDir()
	agent := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PI_CODING_AGENT_DIR", agent)
	t.Setenv("PI_AGENT_DIR", filepath.Join(home, "ignored"))

	got, err := DefaultSessionsDir()
	if err != nil {
		t.Fatalf("DefaultSessionsDir: %v", err)
	}
	want := filepath.Join(agent, "sessions")
	if filepath.Clean(got) != filepath.Clean(want) {
		t.Fatalf("DefaultSessionsDir = %q, want %q", got, want)
	}
}

func TestDefaultSessionsDirFallsBackToAgentDirAlias(t *testing.T) {
	agent := t.TempDir()
	t.Setenv("PI_CODING_AGENT_DIR", "")
	t.Setenv("PI_AGENT_DIR", agent)

	got, err := DefaultSessionsDir()
	if err != nil {
		t.Fatalf("DefaultSessionsDir: %v", err)
	}
	want := filepath.Join(agent, "sessions")
	if filepath.Clean(got) != filepath.Clean(want) {
		t.Fatalf("DefaultSessionsDir = %q, want %q", got, want)
	}
}

func TestDefaultSessionsDirFallsBackToHomeAgentDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PI_CODING_AGENT_DIR", "")
	t.Setenv("PI_AGENT_DIR", "")

	got, err := DefaultSessionsDir()
	if err != nil {
		t.Fatalf("DefaultSessionsDir: %v", err)
	}
	want := filepath.Join(home, ".pi", "agent", "sessions")
	if filepath.Clean(got) != filepath.Clean(want) {
		t.Fatalf("DefaultSessionsDir = %q, want %q", got, want)
	}
}

func TestDefaultSessionsDirExpandsTildeInAgentDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PI_CODING_AGENT_DIR", "~/custom-agent")
	t.Setenv("PI_AGENT_DIR", "")

	got, err := DefaultSessionsDir()
	if err != nil {
		t.Fatalf("DefaultSessionsDir: %v", err)
	}
	want := filepath.Join(home, "custom-agent", "sessions")
	if filepath.Clean(got) != filepath.Clean(want) {
		t.Fatalf("DefaultSessionsDir = %q, want %q", got, want)
	}
}

func TestStoreScansSessionsAndProjects(t *testing.T) {
	root := t.TempDir()
	sessionsDir := filepath.Join(root, "sessions")
	alpha := filepath.Join(root, "Alpha Project")
	beta := filepath.Join(root, "Beta")
	mustMkdirAll(t, alpha)
	mustMkdirAll(t, beta)

	id1 := "01a29459-77ea-7194-89ea-116a82d68bf2"
	id2 := "01a2945a-1111-7222-8333-944455556666"
	id3 := "01a2945b-aaaa-7bbb-8ccc-ddddeeeeffff"

	file1 := filepath.Join(sessionsDir, projectFolder(alpha), "2026-12-20T10-00-00-000Z_"+id1+".jsonl")
	file2 := filepath.Join(sessionsDir, projectFolder(alpha), "2026-12-20T11-00-00-000Z_"+id2+".jsonl")
	file3 := filepath.Join(sessionsDir, projectFolder(beta), "2026-12-21T09-00-00-000Z_"+id3+".jsonl")

	at1 := time.Date(2026, 12, 20, 10, 0, 0, 0, testLocation)
	at2 := time.Date(2026, 12, 20, 11, 0, 0, 0, testLocation)
	at3 := time.Date(2026, 12, 21, 9, 0, 0, 0, testLocation)

	writeJSONLines(t, file1,
		headerLine(id1, alpha, at1),
		messageLine("m1", id1, "system", "", at1.Add(time.Second), nil),
		messageLine("m2", "m1", "user", "First alpha task", at1.Add(5*time.Second), nil),
		messageLine("m3", "m2", "assistant", "done", at1.Add(10*time.Second), testUsageMap(100, 50, 900, 10)),
		sessionInfoLine("m4", "m3", "Named Alpha", at1.Add(20*time.Second)),
	)
	writeJSONLines(t, file2,
		headerLine(id2, alpha, at2),
		messageLine("n1", id2, "user", "Second alpha task", at2.Add(time.Second), nil),
		messageLine("n2", "n1", "assistant", "ok", at2.Add(2*time.Second), testUsageMap(20, 10, 80, 0)),
	)
	writeJSONLines(t, file3,
		headerLine(id3, beta, at3),
		messageLine("p1", id3, "user", []map[string]any{
			{"type": "text", "text": "Beta task line 1"},
			{"type": "text", "text": "line 2"},
		}, at3.Add(time.Second), nil),
	)

	store, err := NewStore(StoreOptions{
		SessionsDir:  sessionsDir,
		Location:     testLocation,
		Now:          fixedNow,
		ScanInterval: time.Hour,
	})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer store.Close()
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}

	sessions := store.Sessions()
	if len(sessions) != 3 {
		t.Fatalf("expected 3 sessions, got %d: %#v", len(sessions), sessions)
	}
	if sessions[0].ID != id3 || sessions[1].ID != id2 || sessions[2].ID != id1 {
		t.Fatalf("unexpected recent order: %s, %s, %s", sessions[0].ID, sessions[1].ID, sessions[2].ID)
	}

	session1 := mustSession(t, store, id1)
	if session1.Title != "Named Alpha" {
		t.Fatalf("title = %q, want Named Alpha", session1.Title)
	}
	if session1.Name != "Named Alpha" {
		t.Fatalf("name = %q, want Named Alpha", session1.Name)
	}
	if session1.ProjectPath != alpha {
		t.Fatalf("project path = %q, want %q", session1.ProjectPath, alpha)
	}
	if session1.Pinned || session1.Unread || session1.Archived {
		t.Fatalf("new session flags should default false: %#v", session1)
	}
	if session1.MessageCount != 3 {
		t.Fatalf("message count = %d, want 3", session1.MessageCount)
	}
	wantUsage := TokenUsage{InputTokens: 100, OutputTokens: 50, CacheReadTokens: 900, CacheWriteTokens: 10, TotalTokens: 1060}
	if session1.Usage != wantUsage {
		t.Fatalf("usage = %#v, want %#v", session1.Usage, wantUsage)
	}
	if rate := session1.Usage.CacheHitRate(); rate != 89.11 {
		t.Fatalf("cache hit rate = %v, want 89.11", rate)
	}

	session3 := mustSession(t, store, id3)
	if session3.Title != "Beta task line 1 line 2" {
		t.Fatalf("content-block title = %q", session3.Title)
	}

	projects := store.Projects(ProjectSortManual)
	if len(projects) != 2 {
		t.Fatalf("expected 2 projects, got %d: %#v", len(projects), projects)
	}
	if projects[0].Name != "Alpha Project" || projects[0].Path != alpha {
		t.Fatalf("first project = %#v", projects[0])
	}
	if projects[0].SessionCount != 2 || len(projects[0].SessionIDs) != 2 {
		t.Fatalf("alpha membership = %#v", projects[0])
	}
	if projects[1].Name != "Beta" || projects[1].SessionCount != 1 {
		t.Fatalf("second project = %#v", projects[1])
	}
	nameSorted := store.Projects(ProjectSortName)
	if nameSorted[0].Name != "Alpha Project" || nameSorted[1].Name != "Beta" {
		t.Fatalf("name sort = %#v", nameSorted)
	}

	snapshot := store.Snapshot()
	if len(snapshot.Sessions) != 3 || len(snapshot.Projects) != 2 {
		t.Fatalf("snapshot = %#v", snapshot)
	}
}

func TestStorePersistsMetadataAndProjectOrdering(t *testing.T) {
	root := t.TempDir()
	sessionsDir := filepath.Join(root, "sessions")
	alpha := filepath.Join(root, "Alpha")
	beta := filepath.Join(root, "Beta")
	gamma := filepath.Join(root, "Gamma")
	for _, path := range []string{alpha, beta, gamma} {
		mustMkdirAll(t, path)
	}

	id1 := "11111111-1111-7111-8111-111111111111"
	id2 := "22222222-2222-7222-8222-222222222222"
	at := time.Date(2026, 12, 20, 8, 0, 0, 0, testLocation)
	writeJSONLines(t, filepath.Join(sessionsDir, projectFolder(alpha), "a.jsonl"),
		headerLine(id1, alpha, at),
		messageLine("a1", id1, "user", "Alpha session", at.Add(time.Second), nil),
	)
	writeJSONLines(t, filepath.Join(sessionsDir, projectFolder(beta), "b.jsonl"),
		headerLine(id2, beta, at.Add(time.Hour)),
		messageLine("b1", id2, "user", "Beta session", at.Add(time.Hour+time.Second), nil),
	)

	opts := StoreOptions{SessionsDir: sessionsDir, Location: testLocation, Now: fixedNow, ScanInterval: time.Hour}
	store, err := NewStore(opts)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if err := store.RenameSessionManual(id1, "Renamed Alpha"); err != nil {
		t.Fatalf("RenameSessionManual: %v", err)
	}
	if err := store.SetPinned(id1, true); err != nil {
		t.Fatalf("SetPinned: %v", err)
	}
	if err := store.SetArchived(id2, true); err != nil {
		t.Fatalf("SetArchived: %v", err)
	}
	if err := store.SetUnread(id2, true); err != nil {
		t.Fatalf("SetUnread: %v", err)
	}
	if _, err := store.CreateProject("Gamma Project", gamma); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	if err := store.AssignSessionToProject(id2, gamma); err != nil {
		t.Fatalf("AssignSessionToProject: %v", err)
	}
	if err := store.ReorderProjects([]string{beta, gamma, alpha}); err != nil {
		t.Fatalf("ReorderProjects: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := NewStore(opts)
	if err != nil {
		t.Fatalf("reopen NewStore: %v", err)
	}
	defer reopened.Close()

	// The cache should be available before the background scan starts.
	cached := reopened.Sessions()
	if len(cached) != 2 {
		t.Fatalf("cached sessions = %d, want 2", len(cached))
	}
	cached1 := mustSession(t, reopened, id1)
	if !cached1.Pinned || cached1.Title != "Renamed Alpha" || !cached1.TitleManual {
		t.Fatalf("cached session 1 = %#v", cached1)
	}
	cached2 := mustSession(t, reopened, id2)
	if !cached2.Archived || !cached2.Unread {
		t.Fatalf("cached session 2 = %#v", cached2)
	}
	if cached2.ProjectPath != gamma {
		t.Fatalf("cached project = %q, want %q", cached2.ProjectPath, gamma)
	}

	if err := reopened.Refresh(context.Background()); err != nil {
		t.Fatalf("reopened Refresh: %v", err)
	}
	manual := reopened.Projects(ProjectSortManual)
	if len(manual) != 3 {
		t.Fatalf("projects = %#v", manual)
	}
	if manual[0].Name != "Beta" || manual[1].Name != "Gamma Project" || manual[2].Name != "Alpha" {
		t.Fatalf("manual order = %s, %s, %s", manual[0].Name, manual[1].Name, manual[2].Name)
	}
	if manual[1].SessionCount != 1 || manual[1].SessionIDs[0] != id2 {
		t.Fatalf("gamma membership = %#v", manual[1])
	}
	byName := reopened.Projects(ProjectSortName)
	if byName[0].Name != "Alpha" || byName[1].Name != "Beta" || byName[2].Name != "Gamma Project" {
		t.Fatalf("name order = %s, %s, %s", byName[0].Name, byName[1].Name, byName[2].Name)
	}
}

func TestStoreIncrementalAppendAndPartialLines(t *testing.T) {
	root := t.TempDir()
	sessionsDir := filepath.Join(root, "sessions")
	project := filepath.Join(root, "Project")
	mustMkdirAll(t, project)
	id := "33333333-3333-7333-8333-333333333333"
	path := filepath.Join(sessionsDir, projectFolder(project), "session.jsonl")
	at := time.Date(2026, 12, 20, 9, 0, 0, 0, testLocation)

	writeJSONLines(t, path,
		headerLine(id, project, at),
		messageLine("u1", id, "user", "Initial message", at.Add(time.Second), nil),
		messageLine("a1", "u1", "assistant", "first answer", at.Add(2*time.Second), testUsageMap(100, 50, 900, 0)),
	)

	store, err := NewStore(StoreOptions{SessionsDir: sessionsDir, Location: testLocation, Now: fixedNow, ScanInterval: time.Hour})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer store.Close()
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	initial := mustSession(t, store, id)
	if initial.Usage.TotalTokens != 1050 || initial.MessageCount != 2 {
		t.Fatalf("initial session = %#v", initial)
	}

	appendJSONLines(t, path,
		messageLine("a2", "a1", "assistant", "second answer", at.Add(24*time.Hour), testUsageMap(200, 100, 700, 0)),
		sessionInfoLine("a3", "a2", "Fresh Name", at.Add(24*time.Hour+time.Minute)),
	)

	// Write a partial JSON line without the terminating newline. It must not be
	// parsed or counted until a later append completes it.
	partial := messageLine("a4", "a3", "assistant", "partial answer", at.Add(48*time.Hour), testUsageMap(50, 25, 25, 0))
	split := len(partial) / 2
	appendRaw(t, path, partial[:split])

	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh after append: %v", err)
	}
	afterAppend := mustSession(t, store, id)
	if afterAppend.Title != "Fresh Name" {
		t.Fatalf("title after append = %q", afterAppend.Title)
	}
	if afterAppend.MessageCount != 3 {
		t.Fatalf("message count after partial = %d, want 3", afterAppend.MessageCount)
	}
	if afterAppend.Usage.TotalTokens != 2050 {
		t.Fatalf("usage after partial = %d, want 2050", afterAppend.Usage.TotalTokens)
	}

	appendRaw(t, path, partial[split:]+"\n")
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh after completing partial: %v", err)
	}
	completed := mustSession(t, store, id)
	if completed.MessageCount != 4 {
		t.Fatalf("message count after completion = %d, want 4", completed.MessageCount)
	}
	if completed.Usage.TotalTokens != 2150 {
		t.Fatalf("usage after completion = %d, want 2150", completed.Usage.TotalTokens)
	}
	if !completed.UpdatedAt.Equal(at.Add(48 * time.Hour)) {
		t.Fatalf("updatedAt = %s, want %s", completed.UpdatedAt, at.Add(48*time.Hour))
	}
}

func TestStoreHeatmapRangesAndCacheHitRate(t *testing.T) {
	root := t.TempDir()
	sessionsDir := filepath.Join(root, "sessions")
	projectA := filepath.Join(root, "A")
	projectB := filepath.Join(root, "B")
	mustMkdirAll(t, projectA)
	mustMkdirAll(t, projectB)

	writeUsageSession(t, filepath.Join(sessionsDir, projectFolder(projectA), "a.jsonl"), "aaaaaaaa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", projectA,
		time.Date(2026, 12, 23, 1, 0, 0, 0, time.UTC), 100, 50, 850, 50)
	writeUsageSession(t, filepath.Join(sessionsDir, projectFolder(projectA), "a2.jsonl"), "bbbbbbbb-bbbb-7bbb-8bbb-bbbbbbbbbbbb", projectA,
		time.Date(2026, 12, 21, 1, 0, 0, 0, time.UTC), 200, 100, 700, 100)
	writeUsageSession(t, filepath.Join(sessionsDir, projectFolder(projectB), "b.jsonl"), "cccccccc-cccc-7ccc-8ccc-cccccccccccc", projectB,
		time.Date(2026, 10, 1, 2, 0, 0, 0, time.UTC), 300, 150, 500, 50)
	writeUsageSession(t, filepath.Join(sessionsDir, projectFolder(projectB), "c.jsonl"), "dddddddd-dddd-7ddd-8ddd-dddddddddddd", projectB,
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), 10, 5, 20, 0)

	store, err := NewStore(StoreOptions{SessionsDir: sessionsDir, Location: testLocation, Now: fixedNow, ScanInterval: time.Hour})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer store.Close()
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}

	heat7 := store.Heatmap(Range7Days)
	if len(heat7.Days) != 7 || heat7.Start != "2026-12-17" || heat7.End != "2026-12-23" {
		t.Fatalf("7-day range = %#v", heat7)
	}
	day23 := findDay(t, heat7.Days, "2026-12-23")
	if day23.InputTokens != 100 || day23.OutputTokens != 50 || day23.CacheReadTokens != 850 || day23.CacheWriteTokens != 50 || day23.TotalTokens != 1050 {
		t.Fatalf("day 23 = %#v", day23)
	}
	if day23.CacheHitRate != 85 {
		t.Fatalf("day 23 cache rate = %v, want 85", day23.CacheHitRate)
	}
	if day23.CacheTokens != 900 {
		t.Fatalf("day 23 cache tokens = %d, want 900", day23.CacheTokens)
	}
	day22 := findDay(t, heat7.Days, "2026-12-22")
	if day22.TotalTokens != 0 || day22.Level != 0 {
		t.Fatalf("zero-filled day = %#v", day22)
	}
	if heat7.Totals.TotalTokens != 2150 || heat7.CacheHitRate != 77.5 {
		t.Fatalf("7-day totals = %#v rate=%v", heat7.Totals, heat7.CacheHitRate)
	}

	heat30 := store.Heatmap(Range30Days)
	if len(heat30.Days) != 30 || heat30.Start != "2026-11-24" || heat30.End != "2026-12-23" {
		t.Fatalf("30-day range = %#v", heat30)
	}
	heat90 := store.Heatmap(Range90Days)
	if len(heat90.Days) != 90 || heat90.Start != "2026-09-25" {
		t.Fatalf("90-day range = %#v", heat90)
	}
	if heat90.Totals.TotalTokens != 3150 {
		t.Fatalf("90-day totals = %#v", heat90.Totals)
	}
	heatAll := store.Heatmap(RangeTotal)
	if len(heatAll.Days) != 357 || heatAll.Start != "2026-01-01" || heatAll.End != "2026-12-23" {
		t.Fatalf("total range length=%d start=%s end=%s", len(heatAll.Days), heatAll.Start, heatAll.End)
	}
	if heatAll.Totals.TotalTokens != 3185 {
		t.Fatalf("total tokens = %d, want 3185", heatAll.Totals.TotalTokens)
	}
	if heatAll.CacheHitRate != 71.88 {
		t.Fatalf("total cache rate = %v, want 71.88", heatAll.CacheHitRate)
	}
	if parsed, err := ParseHeatmapRange("90"); err != nil || parsed != Range90Days {
		t.Fatalf("ParseHeatmapRange: %v %v", parsed, err)
	}
}

func TestStoreHandlesMalformedAndTruncatedFiles(t *testing.T) {
	root := t.TempDir()
	sessionsDir := filepath.Join(root, "sessions")
	project := filepath.Join(root, "Project")
	mustMkdirAll(t, project)
	id1 := "eeeeeeee-eeee-7eee-8eee-eeeeeeeeeeee"
	id2 := "ffffffff-ffff-7fff-8fff-ffffffffffff"
	at := time.Date(2026, 12, 20, 9, 0, 0, 0, testLocation)
	path := filepath.Join(sessionsDir, projectFolder(project), "replace.jsonl")

	writeJSONLines(t, path,
		"this is not json",
		headerLine(id1, project, at),
		messageLine("u1", id1, "user", "Original title", at.Add(time.Second), nil),
	)
	invalidPath := filepath.Join(sessionsDir, projectFolder(project), "invalid.jsonl")
	writeJSONLines(t, invalidPath,
		messageLine("bad", "", "user", "not a session header", at, nil),
	)

	store, err := NewStore(StoreOptions{SessionsDir: sessionsDir, Location: testLocation, Now: fixedNow, ScanInterval: time.Hour})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer store.Close()
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if _, ok := store.Session(id1); !ok {
		t.Fatalf("valid session after garbage line was not indexed")
	}
	if len(store.Sessions()) != 1 {
		t.Fatalf("expected only one valid session, got %#v", store.Sessions())
	}

	// Rewrite the file shorter. Size < previous offset forces a full rescan
	// rather than resuming from a stale byte position.
	writeJSONLines(t, path,
		headerLine(id2, project, at.Add(time.Hour)),
		messageLine("v1", id2, "user", "Replacement", at.Add(time.Hour+time.Second), nil),
	)
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh after truncate: %v", err)
	}
	if _, ok := store.Session(id1); ok {
		t.Fatalf("old session id should be gone after truncation")
	}
	replacement, ok := store.Session(id2)
	if !ok || replacement.Title != "Replacement" {
		t.Fatalf("replacement = %#v ok=%v", replacement, ok)
	}
}

func TestWorktreeLifecycleAndWorkspaceDiff(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	mustMkdirAll(t, repo)
	runTestGit(t, repo, "init", "-b", "main")
	runTestGit(t, repo, "config", "user.email", "agents@example.invalid")
	runTestGit(t, repo, "config", "user.name", "Pi Desktop Test")
	runTestGit(t, repo, "config", "core.autocrlf", "false")
	writeFile(t, filepath.Join(repo, "app.txt"), "one\ntwo\n")
	runTestGit(t, repo, "add", ".")
	runTestGit(t, repo, "commit", "-m", "initial")

	if !IsGitRepo(repo) {
		t.Fatalf("expected %s to be a git repo", repo)
	}
	notRepo := filepath.Join(root, "not-repo")
	mustMkdirAll(t, notRepo)
	if IsGitRepo(notRepo) {
		t.Fatalf("expected %s not to be a git repo", notRepo)
	}
	nested := filepath.Join(repo, "nested")
	mustMkdirAll(t, nested)
	detected, err := DetectGitRepo(nested)
	if err != nil {
		t.Fatalf("DetectGitRepo nested: %v", err)
	}
	if !sameFileSystemPath(t, detected.Root, repo) {
		t.Fatalf("root = %q, want %q", detected.Root, repo)
	}
	if detected.Branch != "main" {
		t.Fatalf("branch = %q, want main", detected.Branch)
	}

	writeFile(t, filepath.Join(repo, "app.txt"), "one\nTWO\nthree\n")
	writeFile(t, filepath.Join(repo, "new.txt"), "alpha\nbeta\n")
	diff, err := WorkspaceDiff(context.Background(), nested)
	if err != nil {
		t.Fatalf("WorkspaceDiff: %v", err)
	}
	if diff.FilesChanged != 2 || diff.Additions != 4 || diff.Deletions != 1 {
		t.Fatalf("diff summary = %#v", diff)
	}
	if diff.Summary() != "2 files changed +4 -1" {
		t.Fatalf("summary string = %q", diff.Summary())
	}
	app := findChangedFile(t, diff.Files, "app.txt")
	if app.Status != "modified" || app.Additions != 2 || app.Deletions != 1 {
		t.Fatalf("app change = %#v", app)
	}
	added := findChangedFile(t, diff.Files, "new.txt")
	if added.Status != "untracked" || added.Additions != 2 || added.Deletions != 0 {
		t.Fatalf("untracked change = %#v", added)
	}
	if !strings.Contains(diff.Patch, "+TWO") || !strings.Contains(diff.Patch, "+alpha") {
		t.Fatalf("patch missing expected lines:\n%s", diff.Patch)
	}

	worktreePath := filepath.Join(root, "worktree")
	worktree, err := CreateWorktree(context.Background(), WorktreeOptions{
		RepoPath:  repo,
		SessionID: "integration-session",
		BaseRef:   "HEAD",
		Path:      worktreePath,
	})
	if err != nil {
		t.Fatalf("CreateWorktree: %v", err)
	}
	if worktree.Branch != "pi-desktop/integration-session" {
		t.Fatalf("branch = %q", worktree.Branch)
	}
	if content := readFile(t, filepath.Join(worktreePath, "app.txt")); content != "one\ntwo\n" {
		t.Fatalf("worktree initial content = %q", content)
	}
	reused, err := CreateWorktree(context.Background(), WorktreeOptions{
		RepoPath:  repo,
		SessionID: "integration-session",
		BaseRef:   "HEAD",
		Path:      worktreePath,
	})
	if err != nil {
		t.Fatalf("CreateWorktree reuse: %v", err)
	}
	if !sameFileSystemPath(t, reused.Path, worktreePath) {
		t.Fatalf("reused path = %q, want %q", reused.Path, worktreePath)
	}

	writeFile(t, filepath.Join(worktreePath, "app.txt"), "one\ntwo\nthree\n")
	writeFile(t, filepath.Join(worktreePath, "wt-new.txt"), "hello\n")
	worktreeDiff, err := WorkspaceDiff(context.Background(), worktreePath)
	if err != nil {
		t.Fatalf("WorkspaceDiff worktree: %v", err)
	}
	if worktreeDiff.FilesChanged != 2 || worktreeDiff.Additions != 2 || worktreeDiff.Deletions != 0 {
		t.Fatalf("worktree diff = %#v", worktreeDiff)
	}
	worktrees, err := ListWorktrees(context.Background(), repo)
	if err != nil {
		t.Fatalf("ListWorktrees: %v", err)
	}
	if len(worktrees) < 2 {
		t.Fatalf("expected main + isolated worktree, got %#v", worktrees)
	}

	if err := CleanupWorktree(context.Background(), worktree); err != nil {
		t.Fatalf("CleanupWorktree: %v", err)
	}
	if pathExists(worktreePath) {
		t.Fatalf("worktree path still exists after cleanup")
	}
	branches := runTestGit(t, repo, "branch", "--list", "pi-desktop/integration-session")
	if strings.TrimSpace(branches) != "" {
		t.Fatalf("branch still exists: %q", branches)
	}
}

// sameFileSystemPath resolves symlinks and Windows 8.3 short names before
// comparing. Git reports canonical long paths, while t.TempDir may hand back
// the short form (for example RUNNER~1) on GitHub-hosted Windows runners.
func sameFileSystemPath(t *testing.T, left, right string) bool {
	t.Helper()
	leftResolved, err := filepath.EvalSymlinks(left)
	if err != nil {
		t.Fatalf("resolve path %q: %v", left, err)
	}
	rightResolved, err := filepath.EvalSymlinks(right)
	if err != nil {
		t.Fatalf("resolve path %q: %v", right, err)
	}
	return pathsEqual(leftResolved, rightResolved)
}

func writeUsageSession(t *testing.T, path, id, cwd string, at time.Time, input, output, cacheRead, cacheWrite int64) {
	t.Helper()
	writeJSONLines(t, path,
		headerLine(id, cwd, at),
		messageLine("u1", id, "user", "usage session", at.Add(time.Second), nil),
		usageLine("x1", "u1", testUsageMap(input, output, cacheRead, cacheWrite), at.Add(2*time.Second)),
	)
}

func headerLine(id, cwd string, at time.Time) string {
	return marshalLine(map[string]any{
		"type":      "session",
		"version":   3,
		"id":        id,
		"timestamp": at.UTC().Format(time.RFC3339Nano),
		"cwd":       cwd,
	})
}

func messageLine(id, parent, role string, content any, at time.Time, usage map[string]any) string {
	message := map[string]any{
		"role":      role,
		"content":   content,
		"timestamp": at.UnixMilli(),
	}
	if usage != nil {
		message["usage"] = usage
	}
	return marshalLine(map[string]any{
		"type":      "message",
		"id":        id,
		"parentId":  parent,
		"timestamp": at.UTC().Format(time.RFC3339Nano),
		"message":   message,
	})
}

func sessionInfoLine(id, parent, name string, at time.Time) string {
	return marshalLine(map[string]any{
		"type":      "session_info",
		"id":        id,
		"parentId":  parent,
		"timestamp": at.UTC().Format(time.RFC3339Nano),
		"name":      name,
	})
}

func usageLine(id, parent string, usage map[string]any, at time.Time) string {
	return marshalLine(map[string]any{
		"type":      "usage",
		"id":        id,
		"parentId":  parent,
		"timestamp": at.UTC().Format(time.RFC3339Nano),
		"kind":      "cache_warm",
		"usage":     usage,
	})
}

func testUsageMap(input, output, cacheRead, cacheWrite int64) map[string]any {
	return map[string]any{
		"input":       input,
		"output":      output,
		"cacheRead":   cacheRead,
		"cacheWrite":  cacheWrite,
		"reasoning":   int64(0),
		"totalTokens": input + output + cacheRead + cacheWrite,
	}
}

func marshalLine(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func writeJSONLines(t *testing.T, path string, lines ...string) {
	t.Helper()
	mustMkdirAll(t, filepath.Dir(path))
	content := strings.Join(lines, "\n")
	if content != "" {
		content += "\n"
	}
	writeFile(t, path, content)
}

func appendJSONLines(t *testing.T, path string, lines ...string) {
	t.Helper()
	for _, line := range lines {
		appendRaw(t, path, line+"\n")
	}
}

func appendRaw(t *testing.T, path, data string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer file.Close()
	if _, err := file.WriteString(data); err != nil {
		t.Fatalf("append %s: %v", path, err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	mustMkdirAll(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func mustMkdirAll(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}

func projectFolder(path string) string {
	value := filepath.Clean(path)
	value = strings.ReplaceAll(value, ":", "-")
	value = strings.ReplaceAll(value, "\\", "--")
	value = strings.ReplaceAll(value, "/", "--")
	return "--" + strings.Trim(value, "-") + "--"
}

func mustSession(t *testing.T, store *Store, id string) Session {
	t.Helper()
	session, ok := store.Session(id)
	if !ok {
		t.Fatalf("session %s not found in %#v", id, store.Sessions())
	}
	return session
}

func findDay(t *testing.T, days []DailyTokenUsage, date string) DailyTokenUsage {
	t.Helper()
	for _, day := range days {
		if day.Date == date {
			return day
		}
	}
	t.Fatalf("day %s not found in %#v", date, days)
	return DailyTokenUsage{}
}

func findChangedFile(t *testing.T, files []ChangedFile, path string) ChangedFile {
	t.Helper()
	for _, file := range files {
		if file.Path == path {
			return file
		}
	}
	t.Fatalf("changed file %s not found in %#v", path, files)
	return ChangedFile{}
}

func runTestGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	command := exec.Command("git", args...)
	command.Dir = dir
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, output)
	}
	return string(output)
}

func TestProjectFolderHelper(t *testing.T) {
	got := projectFolder(`D:\demo\app`)
	if !strings.HasPrefix(got, "--") || !strings.HasSuffix(got, "--") {
		t.Fatalf("projectFolder = %q", got)
	}
	if strings.ContainsAny(got, ":\\/") {
		t.Fatalf("projectFolder contains separator: %q", got)
	}
}

func TestUpdateProjectRenamesMovesAndGuards(t *testing.T) {
	root := t.TempDir()
	sessionsDir := filepath.Join(root, "sessions")
	if err := os.MkdirAll(sessionsDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	first := filepath.Join(root, "first")
	second := filepath.Join(root, "second")
	third := filepath.Join(root, "third")

	at := fixedNow()
	writeJSONLines(t, filepath.Join(sessionsDir, "s1.jsonl"),
		headerLine("upd-session", first, at),
		messageLine("m1", "upd-session", "user", "hello", at.Add(time.Second), nil),
	)

	store, err := NewStore(StoreOptions{
		SessionsDir:  sessionsDir,
		Location:     testLocation,
		Now:          fixedNow,
		ScanInterval: time.Hour,
	})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer store.Close()
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}

	if _, err := store.CreateProject("alpha", first); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}

	updated, err := store.UpdateProject(first, "beta", second)
	if err != nil {
		t.Fatalf("UpdateProject move: %v", err)
	}
	if updated.Name != "beta" || pathKey(updated.Path) != pathKey(second) {
		t.Fatalf("updated = %#v", updated)
	}
	projects := store.Projects(ProjectSortManual)
	if len(projects) != 1 || pathKey(projects[0].Path) != pathKey(second) {
		t.Fatalf("projects after move = %#v", projects)
	}

	// Session assignments follow the project to its new path.
	sessions := store.Sessions()
	if len(sessions) != 1 || pathKey(sessions[0].ProjectPath) != pathKey(second) {
		t.Fatalf("sessions after move = %#v", sessions)
	}

	// The old path is gone; updating it must fail.
	if _, err := store.UpdateProject(first, "ghost", ""); !errors.Is(err, ErrProjectNotFound) {
		t.Fatalf("UpdateProject(old path) err = %v, want ErrProjectNotFound", err)
	}

	// Moving onto another project's path is rejected.
	if _, err := store.CreateProject("gamma", first); err != nil {
		t.Fatalf("CreateProject gamma: %v", err)
	}
	if _, err := store.UpdateProject(second, "delta", first); err == nil {
		t.Fatal("UpdateProject onto an existing project was accepted")
	}

	// An empty name keeps the current name while the path still moves.
	kept, err := store.UpdateProject(second, "", third)
	if err != nil {
		t.Fatalf("UpdateProject keep name: %v", err)
	}
	if kept.Name != "beta" || pathKey(kept.Path) != pathKey(third) {
		t.Fatalf("kept = %#v", kept)
	}
}

func TestDeleteProjectHidesDerivedProject(t *testing.T) {
	root := t.TempDir()
	sessionsDir := filepath.Join(root, "sessions")
	if err := os.MkdirAll(sessionsDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	projectDir := filepath.Join(root, "derived")

	at := fixedNow()
	writeJSONLines(t, filepath.Join(sessionsDir, "s1.jsonl"),
		headerLine("derive-session", projectDir, at),
		messageLine("m1", "derive-session", "user", "hello", at.Add(time.Second), nil),
	)

	store, err := NewStore(StoreOptions{
		SessionsDir:  sessionsDir,
		Location:     testLocation,
		Now:          fixedNow,
		ScanInterval: time.Hour,
	})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer store.Close()
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}

	// The project is derived from the session cwd even without an explicit entry.
	if projects := store.Projects(ProjectSortManual); len(projects) != 1 {
		t.Fatalf("derived projects = %#v, want 1", projects)
	}

	if err := store.DeleteProject(projectDir); err != nil {
		t.Fatalf("DeleteProject: %v", err)
	}
	if projects := store.Projects(ProjectSortManual); len(projects) != 0 {
		t.Fatalf("projects after delete = %#v, want none (derived project must not resurrect)", projects)
	}

	// Re-creating the same path brings it back.
	if _, err := store.CreateProject("again", projectDir); err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	projects := store.Projects(ProjectSortManual)
	if len(projects) != 1 || projects[0].Name != "again" {
		t.Fatalf("projects after recreate = %#v", projects)
	}
}

func TestDeleteSessionRemovesFileAndMetadata(t *testing.T) {
	root := t.TempDir()
	sessionsDir := filepath.Join(root, "sessions")
	alpha := filepath.Join(root, "Alpha")
	mustMkdirAll(t, alpha)

	id1 := "01a29459-77ea-7194-89ea-116a82d68bf2"
	id2 := "01a2945a-1111-7222-8333-944455556666"
	at1 := time.Date(2026, 12, 20, 10, 0, 0, 0, testLocation)
	at2 := time.Date(2026, 12, 20, 11, 0, 0, 0, testLocation)
	file1 := filepath.Join(sessionsDir, projectFolder(alpha), "2026-12-20T10-00-00-000Z_"+id1+".jsonl")
	file2 := filepath.Join(sessionsDir, projectFolder(alpha), "2026-12-20T11-00-00-000Z_"+id2+".jsonl")

	writeJSONLines(t, file1,
		headerLine(id1, alpha, at1),
		messageLine("m1", id1, "user", "Delete me", at1.Add(time.Second), nil),
	)
	writeJSONLines(t, file2,
		headerLine(id2, alpha, at2),
		messageLine("n1", id2, "user", "Keep me", at2.Add(time.Second), nil),
	)

	store, err := NewStore(StoreOptions{
		SessionsDir:  sessionsDir,
		Location:     testLocation,
		Now:          fixedNow,
		ScanInterval: time.Hour,
	})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer store.Close()
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if err := store.SetPinned(id1, true); err != nil {
		t.Fatalf("SetPinned: %v", err)
	}

	if err := store.DeleteSession(id1); err != nil {
		t.Fatalf("DeleteSession: %v", err)
	}
	if _, err := os.Stat(file1); !os.IsNotExist(err) {
		t.Fatalf("session file still present after delete: %v", err)
	}
	if sessions := store.Sessions(); len(sessions) != 1 || sessions[0].ID != id2 {
		t.Fatalf("sessions after delete = %#v, want only %s", sessions, id2)
	}
	if _, ok := store.Session(id1); ok {
		t.Fatal("deleted session still resolvable via Session()")
	}

	// The delete must survive a restart: no file, no cached metadata.
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	reopened, err := NewStore(StoreOptions{
		SessionsDir:  sessionsDir,
		Location:     testLocation,
		Now:          fixedNow,
		ScanInterval: time.Hour,
	})
	if err != nil {
		t.Fatalf("reopen NewStore: %v", err)
	}
	defer reopened.Close()
	if err := reopened.Refresh(context.Background()); err != nil {
		t.Fatalf("reopen Refresh: %v", err)
	}
	if _, ok := reopened.Session(id1); ok {
		t.Fatal("deleted session resurrected after reopen")
	}
	kept := mustSession(t, reopened, id2)
	if kept.Pinned {
		t.Fatal("unrelated session metadata leaked onto kept session")
	}

	if err := reopened.DeleteSession("00000000-0000-0000-0000-000000000000"); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("DeleteSession missing id err = %v, want ErrSessionNotFound", err)
	}
	if err := reopened.DeleteSession(""); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("DeleteSession empty id err = %v, want ErrSessionNotFound", err)
	}
}
