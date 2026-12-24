package bridge

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkspaceDiffAggregatesTrackedAndUntrackedChanges(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	repo := testTempDir(t)
	runTestGit(t, repo, "init")
	runTestGit(t, repo, "config", "user.email", "bridge-test@example.invalid")
	runTestGit(t, repo, "config", "user.name", "Bridge Test")
	runTestGit(t, repo, "config", "core.autocrlf", "false")
	runTestGit(t, repo, "config", "commit.gpgsign", "false")
	if err := os.WriteFile(filepath.Join(repo, "app.txt"), []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, repo, "add", "app.txt")
	runTestGit(t, repo, "commit", "-m", "initial")

	if err := os.WriteFile(filepath.Join(repo, "app.txt"), []byte("one\nthree\nfour\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "new.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	summary, err := workspaceDiff(context.Background(), filepath.Join(repo))
	if err != nil {
		t.Fatalf("workspaceDiff: %v", err)
	}
	if summary.FilesChanged != 2 || summary.Additions != 3 || summary.Deletions != 1 {
		t.Fatalf(
			"summary = %d files +%d -%d, want 2 files +3 -1",
			summary.FilesChanged,
			summary.Additions,
			summary.Deletions,
		)
	}
	if got := summary.Summary(); got != "2 files changed +3 -1" {
		t.Fatalf("Summary() = %q", got)
	}
	if len(summary.Files) != 2 || summary.Files[0].Path != "app.txt" || summary.Files[1].Path != "new.txt" {
		t.Fatalf("files = %#v", summary.Files)
	}
	if summary.Files[0].Additions != 2 || summary.Files[0].Deletions != 1 {
		t.Fatalf("app.txt stats = +%d -%d", summary.Files[0].Additions, summary.Files[0].Deletions)
	}
	if summary.Files[1].Additions != 1 || summary.Files[1].Status != "untracked" {
		t.Fatalf("new.txt = %#v", summary.Files[1])
	}
	if !strings.Contains(summary.Files[0].Patch, "+three") || !strings.Contains(summary.Files[1].Patch, "+hello") {
		t.Fatalf("patches were not attached to changed files")
	}
	if !strings.Contains(summary.Files[1].Patch, "@@ -0,0 +1,1 @@") {
		t.Fatalf("untracked patch is missing a hunk header: %q", summary.Files[1].Patch)
	}
}

func TestWorkspaceDiffRejectsNonGitDirectory(t *testing.T) {
	if _, err := workspaceDiff(context.Background(), testTempDir(t)); err == nil {
		t.Fatal("workspaceDiff succeeded for a non-Git directory")
	}
}

func TestBuildUntrackedChangeSkipsPatchForLargeFile(t *testing.T) {
	repo := testTempDir(t)
	path := "huge.txt"
	content := strings.Repeat("line\n", maxWorkspacePatchBytes/4)
	if err := os.WriteFile(filepath.Join(repo, path), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	change, err := buildUntrackedChange(repo, path)
	if err != nil {
		t.Fatalf("buildUntrackedChange: %v", err)
	}
	if change.Patch != "" {
		t.Fatalf("large untracked file should not produce a patch, got %d bytes", len(change.Patch))
	}
	if change.Additions != maxWorkspacePatchBytes/4 {
		t.Fatalf("additions = %d, want %d", change.Additions, maxWorkspacePatchBytes/4)
	}
}

func runTestGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", dir}, args...)...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, output)
	}
}
