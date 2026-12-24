//go:build !windows

package session

import "os/exec"

func hideChildWindow(cmd *exec.Cmd) {}
