package session

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestAssignSessionToProjectPersistsCwd(t *testing.T) {
	root := t.TempDir()
	sessionsDir := filepath.Join(root, "sessions")
	alpha := filepath.Join(root, "alpha")
	gamma := filepath.Join(root, "gamma")
	for _, path := range []string{alpha, gamma} {
		mustMkdirAll(t, path)
	}

	id := "33333333-3333-7333-8333-333333333333"
	at := time.Date(2026, 12, 23, 9, 0, 0, 0, testLocation)
	writeJSONLines(t, filepath.Join(sessionsDir, projectFolder(alpha), "a.jsonl"),
		headerLine(id, alpha, at),
		messageLine("m1", id, "user", "move me", at.Add(time.Second), nil),
	)

	opts := StoreOptions{
		SessionsDir:  sessionsDir,
		Location:     testLocation,
		Now:          fixedNow,
		ScanInterval: time.Hour,
	}
	store, err := NewStore(opts)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if err := store.AssignSessionToProject(id, gamma); err != nil {
		t.Fatalf("AssignSessionToProject: %v", err)
	}
	moved := mustSession(t, store, id)
	if moved.ProjectPath != gamma || moved.Cwd != gamma {
		t.Fatalf("moved session projectPath=%q cwd=%q, want %q", moved.ProjectPath, moved.Cwd, gamma)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := NewStore(opts)
	if err != nil {
		t.Fatalf("reopen NewStore: %v", err)
	}
	defer reopened.Close()

	cached := mustSession(t, reopened, id)
	if cached.ProjectPath != gamma || cached.Cwd != gamma {
		t.Fatalf("cached session projectPath=%q cwd=%q, want %q", cached.ProjectPath, cached.Cwd, gamma)
	}
	if err := reopened.Refresh(context.Background()); err != nil {
		t.Fatalf("reopened Refresh: %v", err)
	}
	refreshed := mustSession(t, reopened, id)
	if refreshed.ProjectPath != gamma || refreshed.Cwd != gamma {
		t.Fatalf("refreshed session projectPath=%q cwd=%q, want %q", refreshed.ProjectPath, refreshed.Cwd, gamma)
	}

	if err := reopened.AssignSessionToProject(id, ""); err != nil {
		t.Fatalf("clear project assignment: %v", err)
	}
	restored := mustSession(t, reopened, id)
	if restored.ProjectPath != alpha || restored.Cwd != alpha {
		t.Fatalf("restored session projectPath=%q cwd=%q, want %q", restored.ProjectPath, restored.Cwd, alpha)
	}
}
