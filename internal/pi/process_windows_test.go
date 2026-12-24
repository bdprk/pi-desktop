package pi

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestKillProcessTreeTerminatesDescendant(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "child.pid")
	script := `$p = Start-Process -FilePath "$env:SystemRoot\System32\PING.EXE" -ArgumentList "-n","30","127.0.0.1" -WindowStyle Hidden -PassThru; Set-Content -LiteralPath $env:PID_FILE -Value $p.Id; Wait-Process -Id $p.Id`
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Env = append(os.Environ(), "PID_FILE="+pidFile)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start parent: %v", err)
	}
	waitDone := make(chan error, 1)
	go func() { waitDone <- cmd.Wait() }()

	var childPID int
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(pidFile)
		if err == nil {
			if parsed, parseErr := strconv.Atoi(strings.TrimSpace(string(data))); parseErr == nil && parsed > 0 {
				childPID = parsed
				break
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	if childPID == 0 {
		_ = KillProcessTree(cmd)
		t.Fatal("descendant pid was not written")
	}
	if err := KillProcessTree(cmd); err != nil {
		t.Fatalf("KillProcessTree: %v", err)
	}
	select {
	case <-waitDone:
	case <-time.After(5 * time.Second):
		t.Fatal("parent process did not exit")
	}

	deadline = time.Now().Add(5 * time.Second)
	for processExists(childPID) {
		if time.Now().After(deadline) {
			t.Fatalf("descendant process %d is still alive", childPID)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func processExists(pid int) bool {
	check := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "Get-Process -Id $env:TARGET_PID -ErrorAction Stop | Out-Null")
	check.Env = append(os.Environ(), "TARGET_PID="+strconv.Itoa(pid))
	return check.Run() == nil
}
