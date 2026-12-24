package pi

import (
	"os/exec"
	"strconv"
	"syscall"
)

const createNoWindow = 0x08000000

// KillProcessTree terminates the full Windows process tree rooted at cmd.
// pi.cmd launches a node.exe child, so killing only the wrapper would leave the
// real agent process running.
func KillProcessTree(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	killer := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid))
	killer.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	if err := killer.Run(); err == nil {
		return nil
	}
	return cmd.Process.Kill()
}
