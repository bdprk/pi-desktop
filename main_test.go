package main

import "testing"

type fakeRestoreWindow struct {
	minimized   bool
	restored    int
	unmaximized int
}

func (w *fakeRestoreWindow) IsMinimized() bool { return w.minimized }
func (w *fakeRestoreWindow) Restore()          { w.restored++ }
func (w *fakeRestoreWindow) Unmaximize()       { w.unmaximized++ }

func TestRestoreWindowUsesNativeRestoreWhenMinimized(t *testing.T) {
	window := &fakeRestoreWindow{minimized: true}

	restoreWindow(window)

	if window.restored != 1 {
		t.Fatalf("Restore calls=%d, want 1", window.restored)
	}
	if window.unmaximized != 0 {
		t.Fatalf("Unmaximize calls=%d, want 0", window.unmaximized)
	}
}

func TestRestoreWindowUnmaximizesWhenNotMinimized(t *testing.T) {
	window := &fakeRestoreWindow{}

	restoreWindow(window)

	if window.restored != 0 {
		t.Fatalf("Restore calls=%d, want 0", window.restored)
	}
	if window.unmaximized != 1 {
		t.Fatalf("Unmaximize calls=%d, want 1", window.unmaximized)
	}
}
