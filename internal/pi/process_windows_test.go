package pi

import (
	"bufio"
	"bytes"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestKillProcessTreeTerminatesDescendant(t *testing.T) {
	script := "$p = Start-Process -FilePath ping.exe -ArgumentList '-n','60','127.0.0.1' -WindowStyle Hidden -PassThru; " +
		"[Console]::Out.WriteLine($p.Id); [Console]::Out.Flush(); while ($true) { Start-Sleep -Seconds 5 }"
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("start parent: %v", err)
	}
	waitDone := make(chan error, 1)
	go func() { waitDone <- cmd.Wait() }()

	pidCh := make(chan int, 1)
	go func() {
		line, readErr := bufio.NewReader(stdout).ReadString('\n')
		if readErr == nil {
			pid, _ := strconv.Atoi(strings.TrimSpace(line))
			pidCh <- pid
		}
	}()

	var childPID int
	select {
	case childPID = <-pidCh:
	case <-time.After(15 * time.Second):
		_ = KillProcessTree(cmd)
		t.Fatalf("descendant pid was not reported in time: %s", stderr.String())
	}
	if childPID == 0 {
		_ = KillProcessTree(cmd)
		t.Fatalf("invalid descendant pid %d: %s", childPID, stderr.String())
	}
	t.Cleanup(func() {
		if processExists(childPID) {
			_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(childPID)).Run()
		}
	})
	if !processExists(childPID) {
		_ = KillProcessTree(cmd)
		t.Fatalf("descendant process %d exited before KillProcessTree", childPID)
	}
	if err := KillProcessTree(cmd); err != nil {
		t.Fatalf("KillProcessTree: %v", err)
	}
	select {
	case <-waitDone:
	case <-time.After(10 * time.Second):
		t.Fatal("parent process did not exit")
	}

	deadline := time.Now().Add(5 * time.Second)
	for processExists(childPID) {
		if time.Now().After(deadline) {
			t.Fatalf("descendant process %d is still alive", childPID)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

var (
	kernel32DLL            = syscall.NewLazyDLL("kernel32.dll")
	openProcessProc        = kernel32DLL.NewProc("OpenProcess")
	getExitCodeProcessProc = kernel32DLL.NewProc("GetExitCodeProcess")
)

func processExists(pid int) bool {
	if pid <= 0 {
		return false
	}
	const processQueryLimitedInformation = 0x1000
	handle, _, _ := openProcessProc.Call(processQueryLimitedInformation, 0, uintptr(pid))
	if handle == 0 {
		return false
	}
	defer syscall.CloseHandle(syscall.Handle(handle))
	var exitCode uint32
	ok, _, _ := getExitCodeProcessProc.Call(handle, uintptr(unsafe.Pointer(&exitCode)))
	const stillActive = 259
	return ok != 0 && exitCode == stillActive
}
