//go:build windows

package main

import "syscall"

func init() {
	// Enable Per-Monitor DPI Awareness v2 so Windows renders WebView2 at native physical pixels
	// instead of bitmap-scaling the window on 125%/150%/200% displays.
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("SetProcessDpiAwarenessContext")
	if proc.Find() == nil {
		// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (DPI_AWARENESS_CONTEXT)-4
		const perMonitorAwareV2 = ^uintptr(3)
		_, _, _ = proc.Call(perMonitorAwareV2)
	}
}
