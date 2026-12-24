//go:build !windows

package bridge

import "errors"

func startUpdateHelper(scriptPath string) error {
	return errors.New("automatic updates are only supported on Windows")
}
