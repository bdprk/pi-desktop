//go:build windows

package bridge

import (
	"os"
	"testing"
)

// tempDir isolating a test from ambient PI settings and from concurrent session
// scans. On Windows, background title generation can still open a session file
// briefly after a test finishes; removing the directory with a short retry
// keeps TempDir cleanup from failing spuriously.
func testTempDir(t *testing.T) string {
	t.Helper()
	t.Setenv("PI_CODING_AGENT_DIR", t.TempDir())
	t.Setenv("PI_CODING_AGENT_SESSION_DIR", "")
	t.Setenv("PI_OFFLINE", "1")
	return t.TempDir()
}

func cleanupTempDir(t *testing.T, dir string) {
	t.Helper()
	_ = os.RemoveAll(dir)
}
