package pi

import (
	"bytes"
	"errors"
	"fmt"
	"os"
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
	var stderr bytes.Buffer
	killer.Stderr = &stderr
	if err := killer.Run(); err != nil {
		killErr := cmd.Process.Kill()
		const errorInvalidParameter syscall.Errno = 87
		if killErr != nil && !errors.Is(killErr, os.ErrProcessDone) && !errors.Is(killErr, syscall.EINVAL) && !errors.Is(killErr, errorInvalidParameter) && !errors.Is(killErr, syscall.ERROR_ACCESS_DENIED) {
			return fmt.Errorf("taskkill pid %d: %w (%s); kill fallback: %w", cmd.Process.Pid, err, bytes.TrimSpace(stderr.Bytes()), killErr)
		}
	}
	return nil
}
