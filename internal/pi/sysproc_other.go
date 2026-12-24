//go:build !windows

package pi

import "os/exec"

func hideWindow(cmd *exec.Cmd) {}
