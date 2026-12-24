package bridge

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"github.com/bdprk/pi-desktop/internal/session"
)

const (
	emptyGitTree           = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"
	maxWorkspacePatchBytes = 2 << 20
)

// workspaceDiff returns the staged, unstaged and untracked changes for the
// Git work tree containing workspace. Git subprocesses run without a console
// window on Windows.
func workspaceDiff(ctx context.Context, workspace string) (*session.DiffSummary, error) {
	workspace = strings.TrimSpace(workspace)
	if workspace == "" {
		return nil, errors.New("workspace path is required")
	}
	absolute, err := filepath.Abs(workspace)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w", err)
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return nil, fmt.Errorf("inspect workspace: %w", err)
	}
	if !info.IsDir() {
		absolute = filepath.Dir(absolute)
	}

	rootText, _, err := runGitHidden(ctx, absolute, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	repoRoot := filepath.Clean(filepath.FromSlash(strings.TrimSpace(rootText)))
	base := "HEAD"
	if _, _, err := runGitHidden(ctx, repoRoot, "rev-parse", "--verify", "HEAD"); err != nil {
		base = emptyGitTree
	}

	numstat, _, err := runGitHidden(
		ctx,
		repoRoot,
		"diff",
		"--numstat",
		"-z",
		"--find-renames",
		"--no-ext-diff",
		base,
		"--",
	)
	if err != nil {
		return nil, err
	}
	files := parseGitNumstat(numstat)

	patch, _, patchErr := runGitHidden(
		ctx,
		repoRoot,
		"diff",
		"--no-color",
		"--no-ext-diff",
		"--find-renames",
		"--diff-algorithm=histogram",
		base,
		"--",
	)
	if patchErr == nil && len(patch) <= maxWorkspacePatchBytes {
		chunks := splitGitPatch(patch)
		for index := range files {
			if index < len(chunks) {
				files[index].Patch = chunks[index]
			}
		}
	}

	untracked, _, err := runGitHidden(ctx, repoRoot, "ls-files", "--others", "--exclude-standard", "-z", "--")
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(files))
	for _, file := range files {
		seen[file.Path] = struct{}{}
	}
	for _, path := range strings.Split(untracked, "\x00") {
		if path == "" {
			continue
		}
		if _, exists := seen[path]; exists {
			continue
		}
		file, buildErr := buildUntrackedChange(repoRoot, path)
		if buildErr != nil {
			return nil, buildErr
		}
		files = append(files, file)
		seen[path] = struct{}{}
	}

	sort.SliceStable(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	summary := &session.DiffSummary{
		RepoRoot:     repoRoot,
		FilesChanged: len(files),
		Files:        files,
	}
	var patchBuilder strings.Builder
	for _, file := range files {
		summary.Additions += file.Additions
		summary.Deletions += file.Deletions
		if file.Patch != "" && patchBuilder.Len()+len(file.Patch) <= maxWorkspacePatchBytes {
			if patchBuilder.Len() > 0 && !strings.HasSuffix(patchBuilder.String(), "\n") {
				patchBuilder.WriteByte('\n')
			}
			patchBuilder.WriteString(file.Patch)
		}
	}
	summary.Patch = patchBuilder.String()
	return summary, nil
}

func runGitHidden(ctx context.Context, dir string, args ...string) (string, string, error) {
	command := exec.CommandContext(ctx, "git", args...)
	command.Dir = dir
	command.Env = append(
		os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"LC_ALL=C",
		"LANG=C",
	)
	command.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	if err == nil {
		return stdout.String(), stderr.String(), nil
	}
	message := strings.TrimSpace(stderr.String())
	if message == "" {
		message = strings.TrimSpace(stdout.String())
	}
	if message != "" {
		return stdout.String(), stderr.String(), fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, message)
	}
	return stdout.String(), stderr.String(), fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
}

func parseGitNumstat(output string) []session.ChangedFile {
	tokens := strings.Split(output, "\x00")
	files := make([]session.ChangedFile, 0, len(tokens))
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
		file := session.ChangedFile{
			Path:   parts[2],
			Status: "modified",
		}
		if file.Path == "" && index+1 < len(tokens) {
			file.OldPath = tokens[index]
			file.Path = tokens[index+1]
			index += 2
		}
		if file.Path == "" {
			continue
		}
		if parts[0] == "-" || parts[1] == "-" {
			file.Binary = true
		} else {
			file.Additions, _ = strconv.Atoi(parts[0])
			file.Deletions, _ = strconv.Atoi(parts[1])
		}
		files = append(files, file)
	}
	return files
}

func splitGitPatch(patch string) []string {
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

func buildUntrackedChange(repoRoot, path string) (session.ChangedFile, error) {
	absolute := filepath.Join(repoRoot, filepath.FromSlash(path))
	info, err := os.Stat(absolute)
	if err != nil {
		return session.ChangedFile{}, fmt.Errorf("stat untracked file %s: %w", path, err)
	}
	file := session.ChangedFile{
		Path:   path,
		Status: "untracked",
		Code:   "??",
	}
	if info.IsDir() {
		return file, nil
	}
	if info.Size() > maxWorkspacePatchBytes {
		// Never read a multi-megabyte untracked file into memory just to show a
		// diff. Count text lines by streaming and omit the patch body.
		additions, binary, err := countTextFileLines(absolute)
		if err != nil {
			return session.ChangedFile{}, fmt.Errorf("scan untracked file %s: %w", path, err)
		}
		file.Additions = additions
		file.Binary = binary
		if binary {
			file.Patch = fmt.Sprintf(
				"diff --git a/%s b/%s\nBinary files /dev/null and b/%s differ\n",
				path,
				path,
				path,
			)
		}
		return file, nil
	}
	data, err := os.ReadFile(absolute)
	if err != nil {
		return session.ChangedFile{}, fmt.Errorf("read untracked file %s: %w", path, err)
	}
	if bytes.IndexByte(data[:min(len(data), 8192)], 0) >= 0 {
		file.Binary = true
		file.Patch = fmt.Sprintf(
			"diff --git a/%s b/%s\nBinary files /dev/null and b/%s differ\n",
			path,
			path,
			path,
		)
		return file, nil
	}
	file.Additions = countTextLines(data)
	if len(data) <= maxWorkspacePatchBytes {
		var builder strings.Builder
		builder.WriteString("diff --git a/")
		builder.WriteString(path)
		builder.WriteString(" b/")
		builder.WriteString(path)
		builder.WriteString("\nnew file mode 100644\n--- /dev/null\n+++ b/")
		builder.WriteString(path)
		builder.WriteByte('\n')
		if file.Additions > 0 {
			fmt.Fprintf(&builder, "@@ -0,0 +1,%d @@\n", file.Additions)
		}
		for _, line := range strings.SplitAfter(string(data), "\n") {
			if line == "" {
				continue
			}
			builder.WriteByte('+')
			builder.WriteString(line)
			if !strings.HasSuffix(line, "\n") {
				builder.WriteByte('\n')
			}
		}
		file.Patch = builder.String()
	}
	return file, nil
}

func countTextFileLines(filePath string) (int, bool, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, false, err
	}
	defer file.Close()

	buffer := make([]byte, 64*1024)
	lines := 0
	total := 0
	binary := false
	lastByte := byte(0)
	haveData := false
	for {
		n, readErr := file.Read(buffer)
		if n > 0 {
			chunk := buffer[:n]
			if !binary && total < 8192 {
				probe := chunk
				if remaining := 8192 - total; len(probe) > remaining {
					probe = probe[:remaining]
				}
				if bytes.IndexByte(probe, 0) >= 0 {
					binary = true
				}
			}
			lines += bytes.Count(chunk, []byte{'\n'})
			lastByte = chunk[n-1]
			total += n
			haveData = true
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return 0, false, readErr
		}
	}
	if haveData && lastByte != '\n' {
		lines++
	}
	return lines, binary, nil
}

func countTextLines(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	count := bytes.Count(data, []byte{'\n'})
	if data[len(data)-1] != '\n' {
		count++
	}
	return count
}
