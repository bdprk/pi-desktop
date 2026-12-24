package bridge

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveExistingPathValidation(t *testing.T) {
	root := testTempDir(t)
	filePath := filepath.Join(root, "file.txt")
	if err := os.WriteFile(filePath, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := resolveExistingPath("", true); !errors.Is(err, errPathRequired) {
		t.Fatalf("empty path error = %v, want errPathRequired", err)
	}
	if _, err := resolveExistingPath(filePath, true); !errors.Is(err, errNotDirectory) {
		t.Fatalf("directory validation error = %v, want errNotDirectory", err)
	}
	if _, err := resolveExistingPath(root, false); !errors.Is(err, errNotFile) {
		t.Fatalf("file validation error = %v, want errNotFile", err)
	}
	if _, err := resolveExistingPath(filepath.Join(root, "missing"), false); !isNotExist(err) {
		t.Fatalf("missing path error = %v, want os.ErrNotExist", err)
	}
	resolved, err := resolveExistingPath(root, true)
	if err != nil {
		t.Fatalf("resolve directory: %v", err)
	}
	if resolved != root {
		t.Fatalf("resolved = %q, want %q", resolved, root)
	}
}

func TestSystemRoutesValidatePathsWithoutOpeningShell(t *testing.T) {
	handler := (&Server{}).routes()
	root := testTempDir(t)
	filePath := filepath.Join(root, "file.txt")
	if err := os.WriteFile(filePath, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		want   int
	}{
		{
			name:   "project missing",
			method: http.MethodPost,
			path:   "/api/projects/open",
			body:   `{"path":` + quoteJSON(filepath.Join(root, "missing")) + `}`,
			want:   http.StatusNotFound,
		},
		{
			name:   "project is file",
			method: http.MethodPost,
			path:   "/api/projects/open",
			body:   `{"path":` + quoteJSON(filePath) + `}`,
			want:   http.StatusBadRequest,
		},
		{
			name:   "reveal accepts absolutePath alias",
			method: http.MethodPost,
			path:   "/api/files/reveal",
			body:   `{"absolutePath":` + quoteJSON(filepath.Join(root, "missing")) + `}`,
			want:   http.StatusNotFound,
		},
		{
			name:   "open directory rejected",
			method: http.MethodPost,
			path:   "/api/files/open",
			body:   `{"filePath":` + quoteJSON(root) + `}`,
			want:   http.StatusBadRequest,
		},
		{
			name:   "empty file path",
			method: http.MethodPost,
			path:   "/api/files/open",
			body:   `{}`,
			want:   http.StatusBadRequest,
		},
		{
			name:   "folder dialog validates JSON before opening native UI",
			method: http.MethodPost,
			path:   "/api/dialog/folder",
			body:   `{`,
			want:   http.StatusBadRequest,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			req.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, req)
			if recorder.Code != test.want {
				t.Fatalf("status = %d, want %d; body=%s", recorder.Code, test.want, recorder.Body.String())
			}
		})
	}
}

func quoteJSON(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	return `"` + value + `"`
}
