//go:build !windows

package bridge

import "testing"

func testTempDir(t *testing.T) string {
	t.Helper()
	t.Setenv("PI_CODING_AGENT_DIR", t.TempDir())
	t.Setenv("PI_CODING_AGENT_SESSION_DIR", "")
	t.Setenv("PI_OFFLINE", "1")
	return t.TempDir()
}

func cleanupTempDir(t *testing.T, dir string) {
	t.Helper()
}
