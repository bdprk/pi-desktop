//go:build windows

package update

import (
	"context"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// ghAuthToken reuses the local GitHub CLI session when present. This keeps
// update checks working for private repositories and avoids anonymous API
// rate limits without asking the user to configure another token.
func ghAuthToken() string {
	executable, err := exec.LookPath("gh")
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, executable, "auth", "token")
	command.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000,
	}
	output, err := command.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}
