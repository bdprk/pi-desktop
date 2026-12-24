package bridge

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bdprk/pi-desktop/internal/update"
)

func withUpdateClient(t *testing.T, baseURL string) {
	t.Helper()
	original := updateClientFactory
	updateClientFactory = func() *update.Client {
		return &update.Client{
			HTTP:    http.DefaultClient,
			BaseURL: baseURL,
			Repo:    "bdprk/pi-desktop",
		}
	}
	t.Cleanup(func() { updateClientFactory = original })
}

func TestHandleUpdateCheck(t *testing.T) {
	releaseServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/bdprk/pi-desktop/releases/latest" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"tag_name":"v1.2.3",
			"name":"Pi Desktop 1.2.3",
			"body":"release notes",
			"html_url":"https://example.test/release",
			"published_at":"2026-12-24T10:00:00Z",
			"assets":[{"name":"pi-desktop.exe","size":12,"browser_download_url":"https://example.test/pi-desktop.exe"}]
		}`))
	}))
	defer releaseServer.Close()
	withUpdateClient(t, releaseServer.URL)

	server := &Server{version: "1.0.0"}
	recorder := httptest.NewRecorder()
	server.handleUpdateCheck(recorder, httptest.NewRequest(http.MethodGet, "/api/update/check", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var result updateCheckResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.CurrentVersion != "1.0.0" || result.LatestVersion != "v1.2.3" || !result.UpdateAvailable {
		t.Fatalf("unexpected result: %+v", result)
	}
	if len(result.Assets) != 1 || result.Assets[0].Name != "pi-desktop.exe" {
		t.Fatalf("unexpected assets: %+v", result.Assets)
	}
}

func TestHandleUpdateDownload(t *testing.T) {
	t.Setenv("LOCALAPPDATA", testTempDir(t))
	downloadServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/bdprk/pi-desktop/releases/latest":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"tag_name":"v1.2.3",
				"assets":[{"name":"pi-desktop.exe","size":13,"browser_download_url":"` + "http://" + r.Host + `/download"}]
			}`))
		case "/download":
			_, _ = w.Write([]byte("MZfake-binary"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer downloadServer.Close()
	withUpdateClient(t, downloadServer.URL)

	server := &Server{version: "1.0.0"}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/update/download", bytes.NewBufferString(`{}`))
	server.handleUpdateDownload(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var result struct {
		Path    string `json:"path"`
		Version string `json:"version"`
		Size    int64  `json:"size"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Size != int64(len("MZfake-binary")) {
		t.Fatalf("size=%d", result.Size)
	}
	data, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "MZfake-binary" {
		t.Fatalf("downloaded=%q", data)
	}
	if !strings.Contains(result.Path, filepath.Join("pi-desktop", "updates")) {
		t.Fatalf("unexpected path %s", result.Path)
	}
}

func TestValidateUpdateExecutable(t *testing.T) {
	root := testTempDir(t)
	t.Setenv("LOCALAPPDATA", root)
	dir := filepath.Join(root, "pi-desktop", "updates")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	valid := filepath.Join(dir, "pi-desktop-1.2.3.exe")
	if err := os.WriteFile(valid, []byte("MZ"), 0o644); err != nil {
		t.Fatal(err)
	}
	if resolved, err := validateUpdateExecutable(valid); err != nil || resolved == "" {
		t.Fatalf("valid path rejected: %v", err)
	}
	outside := filepath.Join(root, "pi-desktop-1.2.3.exe")
	if err := os.WriteFile(outside, []byte("MZ"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := validateUpdateExecutable(outside); err == nil {
		t.Fatal("outside path accepted")
	}
	if _, err := validateUpdateExecutable(filepath.Join(dir, "evil.exe")); err == nil {
		t.Fatal("invalid name accepted")
	}
}

func TestBuildUpdateScript(t *testing.T) {
	script := buildUpdateScript(`C:\Users\O'Brien\pi desktop.exe`, `C:\cache\pi-desktop-1.2.3.exe`, 4321)
	for _, want := range []string{
		`'C:\Users\O''Brien\pi desktop.exe'`,
		`'C:\cache\pi-desktop-1.2.3.exe'`,
		"$processId = 4321",
		"Start-Process -FilePath $target",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("script missing %q:\n%s", want, script)
		}
	}
}

func TestSanitizeUpdateVersion(t *testing.T) {
	if got := sanitizeUpdateVersion("v1.2.3-beta/../../x"); strings.ContainsAny(got, `/\`) {
		t.Fatalf("unsafe version %q", got)
	}
	if got := sanitizeUpdateVersion(""); got != "latest" {
		t.Fatalf("empty version=%q", got)
	}
}

func TestVerifyAssetDigest(t *testing.T) {
	path := filepath.Join(testTempDir(t), "asset.exe")
	data := []byte("MZdigest-check")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	if err := verifyAssetDigest(path, "sha256:"+fmt.Sprintf("%x", sum)); err != nil {
		t.Fatalf("valid digest rejected: %v", err)
	}
	if err := verifyAssetDigest(path, "sha256:deadbeef"); err == nil {
		t.Fatal("invalid digest accepted")
	}
}
