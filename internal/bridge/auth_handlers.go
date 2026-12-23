package bridge

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"syscall"

	"github.com/bdprk/pi-desktop/internal/pi"
)

// AuthLoginRequest triggers `pi auth login <provider>`.
type AuthLoginRequest struct {
	Provider string `json:"provider"`
}

// MCPLoginRequest triggers `pi mcp login <server>`.
type MCPLoginRequest struct {
	Server string `json:"server"`
}

// authCommandResult is the structured status returned by the login handlers.
type authCommandResult struct {
	OK       bool     `json:"ok"`
	Command  string   `json:"command"`
	Args     []string `json:"args"`
	Output   string   `json:"output"`
	Stderr   string   `json:"stderr"`
	ExitCode int      `json:"exitCode"`
	Error    string   `json:"error,omitempty"`
}

// NewAuthLoginHandler returns an http.HandlerFunc that runs the local
// `pi auth login <provider>` subcommand without flashing a console window and
// returns a structured JSON status.
func NewAuthLoginHandler() http.HandlerFunc {
	return newAuthLoginHandler(pi.ResolveExecutable)
}

func newAuthLoginHandler(resolve func() (string, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req AuthLoginRequest
		if err := decodeJSONBody(w, r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
			return
		}
		provider := strings.TrimSpace(req.Provider)
		if provider == "" {
			writeError(w, http.StatusBadRequest, "provider is required")
			return
		}
		args := []string{"auth", "login", provider}
		executable, err := resolve()
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, authCommandResult{
				OK:      false,
				Command: "pi",
				Args:    args,
				Error:   err.Error(),
			})
			return
		}
		writeJSON(w, http.StatusOK, runPiAuthCommand(r.Context(), executable, args))
	}
}

// NewMCPLoginHandler returns an http.HandlerFunc that runs the local
// `pi mcp login <server>` subcommand without flashing a console window and
// returns a structured JSON status.
func NewMCPLoginHandler() http.HandlerFunc {
	return newMCPLoginHandler(pi.ResolveExecutable)
}

func newMCPLoginHandler(resolve func() (string, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req MCPLoginRequest
		if err := decodeJSONBody(w, r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
			return
		}
		server := strings.TrimSpace(req.Server)
		if server == "" {
			writeError(w, http.StatusBadRequest, "server is required")
			return
		}
		args := []string{"mcp", "login", server}
		executable, err := resolve()
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, authCommandResult{
				OK:      false,
				Command: "pi",
				Args:    args,
				Error:   err.Error(),
			})
			return
		}
		writeJSON(w, http.StatusOK, runPiAuthCommand(r.Context(), executable, args))
	}
}

// runPiAuthCommand runs a pi subcommand without a console window and returns
// a structured status describing the command, its output and exit code.
func runPiAuthCommand(ctx context.Context, executable string, args []string) authCommandResult {
	result := authCommandResult{
		Command:  "pi",
		Args:     args,
		ExitCode: 0,
	}
	if strings.TrimSpace(executable) == "" {
		result.Error = "pi executable is empty"
		return result
	}
	cmd := exec.CommandContext(ctx, executable, args...)
	if runtime.GOOS == "windows" {
		// CREATE_NO_WINDOW + HideWindow keeps the child console hidden on Windows.
		cmd.SysProcAttr = &syscall.SysProcAttr{
			HideWindow:    true,
			CreationFlags: createNoWindow,
		}
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			result.ExitCode = exitErr.ExitCode()
			result.Error = fmt.Sprintf("pi %s exited with status %d", strings.Join(args, " "), exitErr.ExitCode())
		} else {
			result.ExitCode = -1
			result.Error = err.Error()
		}
		return result
	}
	result.Output = strings.TrimSpace(stdout.String())
	result.Stderr = strings.TrimSpace(stderr.String())
	result.OK = true
	return result
}
