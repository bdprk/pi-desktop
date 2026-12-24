package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLatestReleaseAndAssetSelection(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/bdprk/pi-desktop/releases/latest" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if r.Header.Get("User-Agent") == "" {
			t.Fatal("missing user agent")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"tag_name":"v1.2.3",
			"name":"Pi Desktop 1.2.3",
			"body":"notes",
			"html_url":"https://example.test/release",
			"published_at":"2026-12-24T10:00:00Z",
			"assets":[
				{"name":"checksums.txt","size":10,"browser_download_url":"https://example.test/checksums.txt"},
				{"name":"Pi-Desktop.EXE","size":123,"browser_download_url":"https://example.test/pi-desktop.exe"}
			]
		}`))
	}))
	defer server.Close()

	client := &Client{HTTP: server.Client(), BaseURL: server.URL, Repo: "bdprk/pi-desktop"}
	release, err := client.LatestRelease(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if release.TagName != "v1.2.3" || len(release.Assets) != 2 {
		t.Fatalf("unexpected release: %+v", release)
	}
	asset, err := SelectWindowsAsset(release.Assets, "")
	if err != nil {
		t.Fatal(err)
	}
	if asset.Name != "Pi-Desktop.EXE" {
		t.Fatalf("asset=%q", asset.Name)
	}
	if _, err := SelectWindowsAsset(release.Assets, "../evil.exe"); err == nil {
		t.Fatal("path traversal asset must be rejected")
	}
}
