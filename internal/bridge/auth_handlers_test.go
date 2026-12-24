package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeScript writes a tiny executable that echoes its arguments and exits with
// the supplied status, so the handlers can be exercised without the real pi
// CLI being installed.
func fakeScript(t *testing.T, content string) string {
	t.Helper()
	dir := testTempDir(t)
	name := "fakepi"
	if runtime.GOOS == "windows" {
		name += ".cmd"
	}
	path := filepath.Join(dir, name)
	body := strings.ReplaceAll(content, "%ARGS%", "%*")
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestAuthLoginHandlerRunsCommand(t *testing.T) {
	script := fakeScript(t, "@echo off\r\necho ran %ARGS%\r\nexit /b 0\r\n")
	executable := func() (string, error) { return script, nil }

	recorder := httptest.NewRecorder()
	handler := newAuthLoginHandler(executable)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"provider":"openai"}`))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var result authCommandResult
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode body: %v; body=%s", err, recorder.Body.String())
	}
	if !result.OK {
		t.Fatalf("ok = false; result=%#v", result)
	}
	if result.Command != "pi" {
		t.Fatalf("command = %q, want pi", result.Command)
	}
	if strings.Join(result.Args, " ") != "auth login openai" {
		t.Fatalf("args = %#v, want auth login openai", result.Args)
	}
	if !strings.Contains(result.Output, "openai") {
		t.Fatalf("output = %q, want it to mention the provider", result.Output)
	}
}

func TestAuthLoginHandlerRejectsMissingProvider(t *testing.T) {
	recorder := httptest.NewRecorder()
	handler := newAuthLoginHandler(func() (string, error) { return "pi", nil })
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
}

func TestAuthLoginHandlerRejectsInvalidJSON(t *testing.T) {
	recorder := httptest.NewRecorder()
	handler := newAuthLoginHandler(func() (string, error) { return "pi", nil })
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{`))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestAuthLoginHandlerReportsMissingPi(t *testing.T) {
	recorder := httptest.NewRecorder()
	handler := newAuthLoginHandler(func() (string, error) {
		return "", errors.New("pi CLI not found in PATH")
	})
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"provider":"openai"}`))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusServiceUnavailable, recorder.Body.String())
	}
	var result authCommandResult
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode body: %v; body=%s", err, recorder.Body.String())
	}
	if result.OK || result.Error == "" {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestMCPLoginHandlerRunsCommand(t *testing.T) {
	script := fakeScript(t, "@echo off\r\necho logged-in %ARGS%\r\nexit /b 0\r\n")
	executable := func() (string, error) { return script, nil }

	recorder := httptest.NewRecorder()
	handler := newMCPLoginHandler(executable)
	req := httptest.NewRequest(http.MethodPost, "/api/mcp/login", strings.NewReader(`{"server":"sentry"}`))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var result authCommandResult
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode body: %v; body=%s", err, recorder.Body.String())
	}
	if !result.OK {
		t.Fatalf("ok = false; result=%#v", result)
	}
	if strings.Join(result.Args, " ") != "mcp login sentry" {
		t.Fatalf("args = %#v, want mcp login sentry", result.Args)
	}
	if !strings.Contains(result.Output, "sentry") {
		t.Fatalf("output = %q, want it to mention the server", result.Output)
	}
}

func TestMCPLoginHandlerRejectsMissingServer(t *testing.T) {
	recorder := httptest.NewRecorder()
	handler := newMCPLoginHandler(func() (string, error) { return "pi", nil })
	req := httptest.NewRequest(http.MethodPost, "/api/mcp/login", strings.NewReader(`{"server":"  "}`))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
}

func TestRunPiAuthCommandReportsExitCode(t *testing.T) {
	script := fakeScript(t, "@echo off\r\necho failing\r\nexit /b 3\r\n")
	result := runPiAuthCommand(context.Background(), script, []string{"auth", "login", "openai"})

	if result.OK {
		t.Fatalf("ok = true, want false; result=%#v", result)
	}
	if result.ExitCode != 3 {
		t.Fatalf("exitCode = %d, want 3; result=%#v", result.ExitCode, result)
	}
	if !strings.Contains(result.Error, "status 3") {
		t.Fatalf("error = %q, want it to mention exit status 3", result.Error)
	}
}

func TestRunPiAuthCommandEmptyExecutable(t *testing.T) {
	result := runPiAuthCommand(context.Background(), "  ", []string{"auth", "login", "openai"})

	if result.OK {
		t.Fatalf("ok = true, want false; result=%#v", result)
	}
	if result.Error == "" {
		t.Fatalf("error = %q, want a reason", result.Error)
	}
}
