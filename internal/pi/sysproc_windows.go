//go:build windows

package pi

import (
	"os/exec"
	"syscall"
)

// hideWindow keeps pi and its console children completely invisible.
func hideWindow(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}
