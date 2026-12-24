package session

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
)

// GitRepo describes a work tree discovered by git rev-parse.
type GitRepo struct {
	Root   string `json:"root"`
	GitDir string `json:"gitDir"`
	Branch string `json:"branch,omitempty"`
}

// DetectGitRepo finds the repository containing path. path may point at a
// subdirectory (or file) inside the work tree.
func DetectGitRepo(path string) (*GitRepo, error) {
	absolute, err := filepath.Abs(strings.TrimSpace(path))
	if err != nil {
		return nil, fmt.Errorf("resolve git path: %w", err)
	}
	if info, statErr := os.Stat(absolute); statErr == nil && !info.IsDir() {
		absolute = filepath.Dir(absolute)
	}

	ctx := context.Background()
	inside, _, err := runGit(ctx, absolute, "rev-parse", "--is-inside-work-tree")
	if err != nil || strings.TrimSpace(inside) != "true" {
		return nil, fmt.Errorf("not a git working tree: %s", absolute)
	}
	topLevel, _, err := runGit(ctx, absolute, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	root := filepath.Clean(filepath.FromSlash(strings.TrimSpace(topLevel)))
	gitDirRaw, _, gitDirErr := runGit(ctx, absolute, "rev-parse", "--absolute-git-dir")
	gitDir := ""
	if gitDirErr == nil {
		gitDir = filepath.Clean(filepath.FromSlash(strings.TrimSpace(gitDirRaw)))
	}

	branch := ""
	if name, _, branchErr := runGit(ctx, root, "symbolic-ref", "--quiet", "--short", "HEAD"); branchErr == nil {
		branch = strings.TrimSpace(name)
	} else if commit, _, commitErr := runGit(ctx, root, "rev-parse", "--short", "HEAD"); commitErr == nil {
		branch = strings.TrimSpace(commit)
	}
	return &GitRepo{Root: root, GitDir: gitDir, Branch: branch}, nil
}

// IsGitRepo reports whether path is inside a Git working tree.
func IsGitRepo(path string) bool {
	_, err := DetectGitRepo(path)
	return err == nil
}

// IsGitRepository is an alias for IsGitRepo.
func IsGitRepository(path string) bool {
	return IsGitRepo(path)
}

// WorktreeOptions configures CreateWorktree.
type WorktreeOptions struct {
	RepoPath string
	// SessionID is used to generate a stable branch name when Branch is empty.
	SessionID string
	// Branch overrides the generated pi-desktop/<session> branch name.
	Branch string
	// BaseRef is the commit/branch to start from. Default: HEAD.
	BaseRef string
	// Path overrides the default cache location for the worktree.
	Path string
}

// Worktree is one isolated branch checkout.
type Worktree struct {
	RepoPath string `json:"repoPath"`
	Path     string `json:"path"`
	Branch   string `json:"branch"`
	BaseRef  string `json:"baseRef"`
}

// CreateWorktree creates (or reuses) a Git worktree with an isolated branch.
// Re-running with the same session ID returns the already registered worktree.
func CreateWorktree(ctx context.Context, opts WorktreeOptions) (*Worktree, error) {
	repo, err := DetectGitRepo(opts.RepoPath)
	if err != nil {
		return nil, err
	}
	baseRef := strings.TrimSpace(opts.BaseRef)
	if baseRef == "" {
		baseRef = "HEAD"
	}
	branch := strings.TrimSpace(opts.Branch)
	if branch == "" {
		slug := strings.TrimSpace(opts.SessionID)
		if slug == "" {
			slug = time.Now().Format("20060102-150405")
		}
		branch = "pi-desktop/" + sanitizeRefComponent(slug)
	}
	if _, _, err := runGit(ctx, repo.Root, "check-ref-format", "--branch", branch); err != nil {
		return nil, fmt.Errorf("invalid worktree branch %q: %w", branch, err)
	}

	if existing, listErr := findWorktreeByBranch(ctx, repo.Root, branch); listErr == nil && existing != nil {
		existing.BaseRef = baseRef
		return existing, nil
	}

	worktreePath := strings.TrimSpace(opts.Path)
	if worktreePath == "" {
		worktreePath, err = DefaultWorktreePath(repo.Root, branch)
		if err != nil {
			return nil, err
		}
	} else {
		worktreePath, err = filepath.Abs(worktreePath)
		if err != nil {
			return nil, fmt.Errorf("resolve worktree path: %w", err)
		}
		worktreePath = filepath.Clean(worktreePath)
	}
	if pathExists(worktreePath) {
		entries, readErr := os.ReadDir(worktreePath)
		if readErr != nil {
			return nil, fmt.Errorf("inspect worktree path: %w", readErr)
		}
		if len(entries) > 0 {
			return nil, fmt.Errorf("worktree path already exists and is not registered: %s", worktreePath)
		}
	}
	if err := os.MkdirAll(filepath.Dir(worktreePath), 0o755); err != nil {
		return nil, fmt.Errorf("create worktree parent: %w", err)
	}

	_, _, addErr := runGit(ctx, repo.Root, "worktree", "add", "-b", branch, worktreePath, baseRef)
	if addErr != nil {
		// The branch may already exist from a previously removed worktree.
		if _, _, retryErr := runGit(ctx, repo.Root, "worktree", "add", worktreePath, branch); retryErr != nil {
			return nil, fmt.Errorf("git worktree add: %w (retry: %v)", addErr, retryErr)
		}
	}
	if !pathExists(worktreePath) {
		return nil, fmt.Errorf("git reported success but worktree path is missing: %s", worktreePath)
	}
	return &Worktree{
		RepoPath: repo.Root,
		Path:     worktreePath,
		Branch:   branch,
		BaseRef:  baseRef,
	}, nil
}

// CreateIsolatedWorktree is a convenience wrapper for a session-scoped branch.
func CreateIsolatedWorktree(ctx context.Context, repoPath, sessionID string) (*Worktree, error) {
	return CreateWorktree(ctx, WorktreeOptions{RepoPath: repoPath, SessionID: sessionID})
}

// RemoveWorktreeOptions controls cleanup destructiveness.
type RemoveWorktreeOptions struct {
	Force        bool
	DeleteBranch bool
}

// RemoveWorktree removes a worktree and optionally its isolated branch. Only
// pi-desktop/* and pi/* branches may be deleted by this helper.
func RemoveWorktree(ctx context.Context, worktree *Worktree, opts RemoveWorktreeOptions) error {
	if worktree == nil {
		return errors.New("worktree is required")
	}
	if strings.TrimSpace(worktree.RepoPath) == "" || strings.TrimSpace(worktree.Path) == "" {
		return errors.New("worktree repository and path are required")
	}
	repo, err := DetectGitRepo(worktree.RepoPath)
	if err != nil {
		return err
	}
	target, err := filepath.Abs(worktree.Path)
	if err != nil {
		return fmt.Errorf("resolve worktree path: %w", err)
	}
	target = filepath.Clean(target)
	if pathsEqual(target, repo.Root) {
		return errors.New("refusing to remove the repository root as a worktree")
	}

	args := []string{"worktree", "remove"}
	if opts.Force {
		args = append(args, "--force")
	}
	args = append(args, target)
	if _, stderr, removeErr := runGit(ctx, repo.Root, args...); removeErr != nil {
		lower := strings.ToLower(stderr)
		if !strings.Contains(lower, "is not a working tree") && !strings.Contains(lower, "does not exist") {
			return fmt.Errorf("git worktree remove: %w", removeErr)
		}
	}
	_, _, _ = runGit(ctx, repo.Root, "worktree", "prune")

	if opts.DeleteBranch {
		if !isManagedWorktreeBranch(worktree.Branch) {
			return fmt.Errorf("refusing to delete non-managed branch %q", worktree.Branch)
		}
		if _, _, existsErr := runGit(ctx, repo.Root, "show-ref", "--verify", "--quiet", "refs/heads/"+worktree.Branch); existsErr == nil {
			if _, _, deleteErr := runGit(ctx, repo.Root, "branch", "-D", worktree.Branch); deleteErr != nil {
				return fmt.Errorf("delete worktree branch: %w", deleteErr)
			}
		}
	}
	return nil
}

// CleanupWorktree force-removes a worktree and its pi-desktop/* or pi/* branch.
// Call this only after the user has explicitly confirmed the destructive action.
func CleanupWorktree(ctx context.Context, worktree *Worktree) error {
	return RemoveWorktree(ctx, worktree, RemoveWorktreeOptions{Force: true, DeleteBranch: true})
}

// DefaultWorktreePath returns a stable cache path for an isolated worktree.
func DefaultWorktreePath(repoRoot, branch string) (string, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil || strings.TrimSpace(cacheDir) == "" {
		cacheDir = os.TempDir()
	}
	repoName := sanitizePathComponent(filepath.Base(filepath.Clean(repoRoot)))
	if repoName == "" {
		repoName = "repository"
	}
	sum := sha1.Sum([]byte(pathKey(repoRoot)))
	hash := hex.EncodeToString(sum[:])[:10]
	branchPart := sanitizePathComponent(strings.ReplaceAll(branch, "/", "-"))
	if branchPart == "" {
		branchPart = "worktree"
	}
	return filepath.Join(cacheDir, "pi-desktop", "worktrees", repoName+"-"+hash, branchPart), nil
}

// ChangedFile is one file in WorkspaceDiff.
type ChangedFile struct {
	Path      string `json:"path"`
	OldPath   string `json:"oldPath,omitempty"`
	Status    string `json:"status"`
	Code      string `json:"code,omitempty"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
	Binary    bool   `json:"binary,omitempty"`
	Patch     string `json:"patch,omitempty"`
}

// DiffSummary is the current workspace change set.
type DiffSummary struct {
	RepoRoot     string        `json:"repoRoot"`
	FilesChanged int           `json:"filesChanged"`
	Additions    int           `json:"additions"`
	Deletions    int           `json:"deletions"`
	Files        []ChangedFile `json:"files"`
	Patch        string        `json:"patch,omitempty"`
}

// WorkspaceChanges is an alias for DiffSummary.
type WorkspaceChanges = DiffSummary

// Summary formats the compact "N files changed +X -Y" label used by the UI.
func (d DiffSummary) Summary() string {
	return fmt.Sprintf("%d files changed +%d -%d", d.FilesChanged, d.Additions, d.Deletions)
}

// StatLine is an alias for Summary.
func (d DiffSummary) StatLine() string {
	return d.Summary()
}

// WorkspaceDiff returns tracked (staged + unstaged) and untracked changes for
// the working tree containing path.
func WorkspaceDiff(ctx context.Context, path string) (*DiffSummary, error) {
	repo, err := DetectGitRepo(path)
	if err != nil {
		return nil, err
	}
	base, err := diffBaseTree(ctx, repo.Root)
	if err != nil {
		return nil, err
	}

	statuses, err := readStatuses(ctx, repo.Root)
	if err != nil {
		return nil, err
	}
	tracked, err := readNumstat(ctx, repo.Root, base)
	if err != nil {
		return nil, err
	}
	patch, err := readDiffPatch(ctx, repo.Root, base)
	if err != nil {
		return nil, err
	}
	chunks := splitDiffChunks(patch)
	for index := range tracked {
		if index < len(chunks) {
			tracked[index].Patch = chunks[index]
		}
	}

	files := make([]ChangedFile, 0, len(tracked)+4)
	byPath := make(map[string]int, len(tracked)+4)
	for _, file := range tracked {
		if status, ok := statuses[file.Path]; ok {
			file.Status = statusLabel(status.Code)
			file.Code = status.Code
			if status.OldPath != "" {
				file.OldPath = status.OldPath
			}
		} else if file.Status == "" {
			file.Status = "modified"
		}
		byPath[file.Path] = len(files)
		files = append(files, file)
	}

	untracked, err := readUntrackedFiles(ctx, repo.Root)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(untracked, func(i, j int) bool { return untracked[i].Path < untracked[j].Path })
	for _, file := range untracked {
		if _, exists := byPath[file.Path]; exists {
			continue
		}
		byPath[file.Path] = len(files)
		files = append(files, file)
	}

	sort.SliceStable(files, func(i, j int) bool { return files[i].Path < files[j].Path })

	summary := &DiffSummary{RepoRoot: repo.Root, Files: files}
	var patchBuilder strings.Builder
	for _, file := range files {
		summary.Additions += file.Additions
		summary.Deletions += file.Deletions
		if file.Patch != "" {
			if patchBuilder.Len() > 0 && !strings.HasSuffix(patchBuilder.String(), "\n") {
				patchBuilder.WriteByte('\n')
			}
			patchBuilder.WriteString(file.Patch)
		}
	}
	summary.FilesChanged = len(files)
	summary.Patch = patchBuilder.String()
	return summary, nil
}

// DiffWorkspace is an alias for WorkspaceDiff.
func DiffWorkspace(ctx context.Context, path string) (*DiffSummary, error) {
	return WorkspaceDiff(ctx, path)
}

func diffBaseTree(ctx context.Context, repoRoot string) (string, error) {
	if _, _, err := runGit(ctx, repoRoot, "rev-parse", "--verify", "HEAD"); err == nil {
		return "HEAD", nil
	}
	// Git's well-known empty tree object hash, used for a repository with no commits.
	return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
}

type statusFile struct {
	Path    string
	OldPath string
	Code    string
}

func readStatuses(ctx context.Context, repoRoot string) (map[string]statusFile, error) {
	out, _, err := runGit(ctx, repoRoot, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignore-submodules=none")
	if err != nil {
		return nil, err
	}
	tokens := strings.Split(out, "\x00")
	result := make(map[string]statusFile, len(tokens))
	for index := 0; index < len(tokens); index++ {
		token := tokens[index]
		if len(token) < 3 {
			continue
		}
		code := token[:2]
		path := token[3:]
		entry := statusFile{Path: path, Code: code}
		if code[0] == 'R' || code[0] == 'C' {
			entry.OldPath = path
			if index+1 < len(tokens) {
				index++
				entry.Path = tokens[index]
			}
		}
		if entry.Path == "" {
			continue
		}
		result[entry.Path] = entry
	}
	return result, nil
}

func statusLabel(code string) string {
	switch {
	case code == "??" || strings.Contains(code, "?"):
		return "untracked"
	case strings.ContainsAny(code, "U"), code == "AA", code == "DD":
		return "conflicted"
	case strings.HasPrefix(code, "R"):
		return "renamed"
	case strings.HasPrefix(code, "C"):
		return "copied"
	case strings.HasPrefix(code, "A"):
		return "added"
	case strings.HasPrefix(code, "D"):
		return "deleted"
	default:
		return "modified"
	}
}

func readNumstat(ctx context.Context, repoRoot, base string) ([]ChangedFile, error) {
	out, _, err := runGit(ctx, repoRoot, "diff", "--numstat", "-z", "--find-renames", "--no-ext-diff", base, "--")
	if err != nil {
		return nil, err
	}
	tokens := strings.Split(out, "\x00")
	files := make([]ChangedFile, 0, len(tokens))
	for index := 0; index < len(tokens); {
		record := tokens[index]
		index++
		if record == "" {
			continue
		}
		parts := strings.SplitN(record, "\t", 3)
		if len(parts) != 3 {
			continue
		}
		file := ChangedFile{}
		file.Binary = parts[0] == "-" || parts[1] == "-"
		if !file.Binary {
			file.Additions = parseCount(parts[0])
			file.Deletions = parseCount(parts[1])
		}
		path := parts[2]
		if path == "" && index+1 < len(tokens) {
			file.OldPath = tokens[index]
			path = tokens[index+1]
			index += 2
		}
		if path == "" {
			continue
		}
		file.Path = path
		file.Status = "modified"
		files = append(files, file)
	}
	return files, nil
}

func readDiffPatch(ctx context.Context, repoRoot, base string) (string, error) {
	out, _, err := runGit(ctx, repoRoot, "diff", "--no-color", "--no-ext-diff", "--find-renames", "--diff-algorithm=histogram", base, "--")
	if err != nil {
		return "", err
	}
	return out, nil
}

func readUntrackedFiles(ctx context.Context, repoRoot string) ([]ChangedFile, error) {
	out, _, err := runGit(ctx, repoRoot, "ls-files", "--others", "--exclude-standard", "-z", "--")
	if err != nil {
		return nil, err
	}
	paths := strings.Split(out, "\x00")
	files := make([]ChangedFile, 0, len(paths))
	for _, path := range paths {
		if path == "" {
			continue
		}
		file, buildErr := buildUntrackedFile(repoRoot, path)
		if buildErr != nil {
			return nil, buildErr
		}
		files = append(files, file)
	}
	return files, nil
}

func buildUntrackedFile(repoRoot, path string) (ChangedFile, error) {
	absolute := filepath.Join(repoRoot, filepath.FromSlash(path))
	info, err := os.Stat(absolute)
	if err != nil {
		return ChangedFile{}, fmt.Errorf("stat untracked file %s: %w", path, err)
	}
	if info.IsDir() {
		return ChangedFile{Path: path, Status: "untracked"}, nil
	}

	data, err := os.ReadFile(absolute)
	if err != nil {
		return ChangedFile{}, fmt.Errorf("read untracked file %s: %w", path, err)
	}
	file := ChangedFile{Path: path, Status: "untracked", Code: "??"}
	if bytes.IndexByte(data[:minInt(len(data), 8192)], 0) >= 0 {
		file.Binary = true
		file.Patch = fmt.Sprintf("diff --git a/%s b/%s\nBinary files /dev/null and b/%s differ\n", path, path, path)
		return file, nil
	}
	file.Additions = countLines(data)
	file.Patch = newFilePatch(path, data, info.Mode())
	return file, nil
}

func newFilePatch(path string, data []byte, mode os.FileMode) string {
	var builder strings.Builder
	builder.WriteString("diff --git a/")
	builder.WriteString(path)
	builder.WriteString(" b/")
	builder.WriteString(path)
	builder.WriteString("\nnew file mode ")
	if mode&0o111 != 0 {
		builder.WriteString("100755")
	} else {
		builder.WriteString("100644")
	}
	builder.WriteString("\n--- /dev/null\n+++ b/")
	builder.WriteString(path)
	builder.WriteString("\n")
	if len(data) == 0 {
		return builder.String()
	}
	builder.WriteString(fmt.Sprintf("@@ -0,0 +1,%d @@\n", countLines(data)))
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for scanner.Scan() {
		builder.WriteString("+")
		builder.WriteString(scanner.Text())
		builder.WriteString("\n")
	}
	return builder.String()
}

func countLines(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	count := bytes.Count(data, []byte{'\n'})
	if data[len(data)-1] != '\n' {
		count++
	}
	return count
}

func parseCount(value string) int {
	if value == "-" || value == "" {
		return 0
	}
	result := 0
	for _, character := range value {
		if character < '0' || character > '9' {
			return 0
		}
		result = result*10 + int(character-'0')
	}
	return result
}

func splitDiffChunks(patch string) []string {
	if strings.TrimSpace(patch) == "" {
		return nil
	}
	var chunks []string
	var builder strings.Builder
	for _, line := range strings.SplitAfter(patch, "\n") {
		if strings.HasPrefix(line, "diff --git ") && builder.Len() > 0 {
			chunks = append(chunks, builder.String())
			builder.Reset()
		}
		builder.WriteString(line)
	}
	if builder.Len() > 0 {
		chunks = append(chunks, builder.String())
	}
	return chunks
}

func findWorktreeByBranch(ctx context.Context, repoRoot, branch string) (*Worktree, error) {
	worktrees, err := listWorktrees(ctx, repoRoot)
	if err != nil {
		return nil, err
	}
	for _, worktree := range worktrees {
		if worktree.Branch == branch {
			copy := worktree
			return &copy, nil
		}
	}
	return nil, nil
}

// ListWorktrees returns all worktrees registered for the repository.
func ListWorktrees(ctx context.Context, repoPath string) ([]Worktree, error) {
	repo, err := DetectGitRepo(repoPath)
	if err != nil {
		return nil, err
	}
	return listWorktrees(ctx, repo.Root)
}

func listWorktrees(ctx context.Context, repoRoot string) ([]Worktree, error) {
	out, _, err := runGit(ctx, repoRoot, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	records := strings.Split(strings.TrimSpace(out), "\n\n")
	worktrees := make([]Worktree, 0, len(records))
	for _, record := range records {
		if strings.TrimSpace(record) == "" {
			continue
		}
		worktree := Worktree{RepoPath: repoRoot}
		for _, line := range strings.Split(record, "\n") {
			switch {
			case strings.HasPrefix(line, "worktree "):
				worktree.Path = filepath.Clean(filepath.FromSlash(strings.TrimPrefix(line, "worktree ")))
			case strings.HasPrefix(line, "branch refs/heads/"):
				worktree.Branch = strings.TrimPrefix(line, "branch refs/heads/")
			case line == "detached":
				worktree.Branch = "(detached)"
			}
		}
		if worktree.Path != "" {
			worktrees = append(worktrees, worktree)
		}
	}
	return worktrees, nil
}

func runGit(ctx context.Context, dir string, args ...string) (stdout string, stderr string, err error) {
	command := exec.CommandContext(ctx, "git", args...)
	command.Dir = dir
	hideChildWindow(command)
	command.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"LC_ALL=C",
		"LANG=C",
	)
	var outBuffer bytes.Buffer
	var errBuffer bytes.Buffer
	command.Stdout = &outBuffer
	command.Stderr = &errBuffer
	err = command.Run()
	stdout = outBuffer.String()
	stderr = errBuffer.String()
	if err != nil {
		message := strings.TrimSpace(stderr)
		if message == "" {
			message = strings.TrimSpace(stdout)
		}
		if message != "" {
			return stdout, stderr, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, message)
		}
		return stdout, stderr, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return stdout, stderr, nil
}

func isManagedWorktreeBranch(branch string) bool {
	return strings.HasPrefix(branch, "pi-desktop/") || strings.HasPrefix(branch, "pi/")
}

func sanitizeRefComponent(value string) string {
	var builder strings.Builder
	lastDash := false
	for _, character := range strings.ToLower(strings.TrimSpace(value)) {
		switch {
		case character >= 'a' && character <= 'z':
			builder.WriteRune(character)
			lastDash = false
		case character >= '0' && character <= '9':
			builder.WriteRune(character)
			lastDash = false
		case character == '-' || character == '_' || character == '.':
			if !lastDash {
				builder.WriteRune(character)
				lastDash = character == '-'
			}
		case unicode.IsLetter(character) || unicode.IsDigit(character):
			builder.WriteRune(character)
			lastDash = false
		default:
			if !lastDash {
				builder.WriteByte('-')
				lastDash = true
			}
		}
	}
	result := strings.Trim(builder.String(), "-._")
	if result == "" {
		return "session"
	}
	return result
}

func sanitizePathComponent(value string) string {
	var builder strings.Builder
	for _, character := range strings.TrimSpace(value) {
		switch {
		case (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z') || (character >= '0' && character <= '9'):
			builder.WriteRune(character)
		case character == '-' || character == '_' || character == '.':
			builder.WriteRune(character)
		case character == ' ':
			builder.WriteByte('-')
		}
	}
	return strings.Trim(builder.String(), "-._")
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func pathsEqual(left, right string) bool {
	return pathKey(left) == pathKey(right)
}

func minInt(left, right int) int {
	if left < right {
		return left
	}
	return right
}
