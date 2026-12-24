package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// GitHubAPIBase can be overridden by tests.
var GitHubAPIBase = "https://api.github.com"

// Asset is one downloadable file attached to a GitHub release.
type Asset struct {
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Digest             string `json:"digest"`
}

// Release is the subset of GitHub release metadata used by the desktop app.
type Release struct {
	TagName     string    `json:"tag_name"`
	Name        string    `json:"name"`
	Body        string    `json:"body"`
	HTMLURL     string    `json:"html_url"`
	PublishedAt time.Time `json:"published_at"`
	Assets      []Asset   `json:"assets"`
}

// Client queries the GitHub release API.
type Client struct {
	HTTP    *http.Client
	BaseURL string
	Repo    string
	Token   string
}

// DefaultRepo returns the release repository, overridable for forks.
func DefaultRepo() string {
	if repo := strings.TrimSpace(os.Getenv("PI_DESKTOP_UPDATE_REPO")); repo != "" {
		return repo
	}
	return "bdprk/pi-desktop"
}

// NewClient builds a client with sane timeouts.
func NewClient() *Client {
	return &Client{
		HTTP:    &http.Client{Timeout: 10 * time.Second},
		BaseURL: GitHubAPIBase,
		Repo:    DefaultRepo(),
		Token:   defaultToken(),
	}
}

// LatestRelease fetches the latest published release.
func (c *Client) LatestRelease(ctx context.Context) (*Release, error) {
	if c == nil {
		return nil, errors.New("nil update client")
	}
	base := strings.TrimRight(strings.TrimSpace(c.BaseURL), "/")
	if base == "" {
		base = GitHubAPIBase
	}
	repo := strings.TrimSpace(c.Repo)
	if repo == "" {
		repo = DefaultRepo()
	}
	url := fmt.Sprintf("%s/repos/%s/releases/latest", base, repo)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "pi-desktop-updater")
	if token := strings.TrimSpace(c.Token); token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := c.httpClient().Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		message := strings.TrimSpace(string(body))
		if len(message) > 300 {
			message = message[:300]
		}
		return nil, fmt.Errorf("github api returned %s: %s", response.Status, message)
	}
	var release Release
	if err := json.Unmarshal(body, &release); err != nil {
		return nil, fmt.Errorf("decode release: %w", err)
	}
	if strings.TrimSpace(release.TagName) == "" {
		return nil, errors.New("release has no tag_name")
	}
	return &release, nil
}

func defaultToken() string {
	for _, name := range []string{"PI_DESKTOP_GITHUB_TOKEN", "GITHUB_TOKEN", "GH_TOKEN"} {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return ghAuthToken()
}

func (c *Client) httpClient() *http.Client {
	if c != nil && c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 10 * time.Second}
}

// SelectWindowsAsset chooses the executable asset for this platform.
func SelectWindowsAsset(assets []Asset, requested string) (Asset, error) {
	requested = strings.TrimSpace(requested)
	if requested != "" && filepathBase(requested) != requested {
		return Asset{}, fmt.Errorf("invalid asset name %q", requested)
	}
	normalized := func(value string) string { return strings.ToLower(strings.TrimSpace(value)) }
	if requested != "" {
		for _, asset := range assets {
			if normalized(asset.Name) == normalized(requested) && asset.BrowserDownloadURL != "" {
				return asset, nil
			}
		}
		return Asset{}, fmt.Errorf("release asset %q was not found", requested)
	}
	preferred := []string{
		"pi-desktop.exe",
		"pidesktop.exe",
		"pi-desktop-windows-amd64.exe",
		"pi-desktop-windows-x64.exe",
	}
	for _, name := range preferred {
		for _, asset := range assets {
			if normalized(asset.Name) == name && asset.BrowserDownloadURL != "" {
				return asset, nil
			}
		}
	}
	for _, asset := range assets {
		name := normalized(asset.Name)
		if strings.HasSuffix(name, ".exe") && !strings.Contains(name, ".sha") && asset.BrowserDownloadURL != "" {
			return asset, nil
		}
	}
	return Asset{}, errors.New("release has no Windows executable asset")
}

func filepathBase(value string) string {
	value = strings.ReplaceAll(value, "\\", "/")
	if index := strings.LastIndexByte(value, '/'); index >= 0 {
		return value[index+1:]
	}
	return value
}
