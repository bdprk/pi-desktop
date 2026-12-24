package bridge

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/bdprk/pi-desktop/internal/update"
)

const maxUpdateDownloadBytes int64 = 200 << 20

var updateClientFactory = func() *update.Client {
	return update.NewClient()
}

type updateAssetInfo struct {
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	BrowserDownloadURL string `json:"browserDownloadUrl"`
}

type updateCheckResponse struct {
	CurrentVersion  string            `json:"currentVersion"`
	LatestVersion   string            `json:"latestVersion"`
	UpdateAvailable bool              `json:"updateAvailable"`
	ReleaseURL      string            `json:"releaseUrl"`
	Name            string            `json:"name"`
	Body            string            `json:"body"`
	PublishedAt     time.Time         `json:"publishedAt"`
	Assets          []updateAssetInfo `json:"assets"`
}

func (s *Server) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	release, err := updateClientFactory().LatestRelease(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, "检查更新失败: "+err.Error())
		return
	}
	latest := strings.TrimSpace(release.TagName)
	result := updateCheckResponse{
		CurrentVersion:  s.version,
		LatestVersion:   latest,
		UpdateAvailable: update.IsNewer(s.version, latest),
		ReleaseURL:      release.HTMLURL,
		Name:            release.Name,
		Body:            release.Body,
		PublishedAt:     release.PublishedAt,
		Assets:          make([]updateAssetInfo, 0, len(release.Assets)),
	}
	for _, asset := range release.Assets {
		result.Assets = append(result.Assets, updateAssetInfo{
			Name:               asset.Name,
			Size:               asset.Size,
			BrowserDownloadURL: asset.BrowserDownloadURL,
		})
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleUpdateDownload(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Asset string `json:"asset"`
	}
	if err := decodeJSONBody(w, r, &req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	release, err := updateClientFactory().LatestRelease(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, "检查更新失败: "+err.Error())
		return
	}
	asset, err := update.SelectWindowsAsset(release.Assets, req.Asset)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if asset.Size > maxUpdateDownloadBytes {
		writeError(w, http.StatusBadRequest, "更新包超过大小限制")
		return
	}
	url := strings.TrimSpace(asset.BrowserDownloadURL)
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
		writeError(w, http.StatusBadGateway, "更新包下载地址无效")
		return
	}
	dir, err := updateCacheDir()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	target := filepath.Join(dir, "pi-desktop-"+sanitizeUpdateVersion(release.TagName)+".exe")
	partial := target + ".part"
	_ = os.Remove(partial)

	client := &http.Client{Timeout: 120 * time.Second}
	request, err := http.NewRequestWithContext(r.Context(), http.MethodGet, url, nil)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	request.Header.Set("User-Agent", "pi-desktop-updater")
	response, err := client.Do(request)
	if err != nil {
		writeError(w, http.StatusBadGateway, "下载更新失败: "+err.Error())
		return
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("下载更新失败: %s", response.Status))
		return
	}
	file, err := os.OpenFile(partial, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	written, copyErr := io.Copy(file, io.LimitReader(response.Body, maxUpdateDownloadBytes+1))
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(partial)
		writeError(w, http.StatusBadGateway, "写入更新包失败")
		return
	}
	if written <= 0 || written > maxUpdateDownloadBytes {
		_ = os.Remove(partial)
		writeError(w, http.StatusBadGateway, "更新包大小无效")
		return
	}
	if asset.Size > 0 && written != asset.Size {
		_ = os.Remove(partial)
		writeError(w, http.StatusBadGateway, "更新包大小与发布信息不一致")
		return
	}
	if isHTMLErrorPage(partial) {
		_ = os.Remove(partial)
		writeError(w, http.StatusBadGateway, "下载到的不是有效的 Windows 可执行文件")
		return
	}
	if err := verifyAssetDigest(partial, asset.Digest); err != nil {
		_ = os.Remove(partial)
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	_ = os.Remove(target)
	if err := os.Rename(partial, target); err != nil {
		_ = os.Remove(partial)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"path":    target,
		"version": strings.TrimSpace(release.TagName),
		"size":    written,
	})
}

func (s *Server) handleUpdateInstall(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	newExe, err := validateUpdateExecutable(req.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	targetExe, err := os.Executable()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "无法定位当前程序: "+err.Error())
		return
	}
	targetExe, err = filepath.Abs(targetExe)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if samePath(targetExe, newExe) {
		writeError(w, http.StatusBadRequest, "更新文件与当前程序相同")
		return
	}
	dir, err := updateCacheDir()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	scriptPath := filepath.Join(dir, fmt.Sprintf("apply-update-%d.ps1", time.Now().UnixNano()))
	script := buildUpdateScript(targetExe, newExe, os.Getpid())
	if err := os.WriteFile(scriptPath, []byte("\ufeff"+script), 0o644); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := startUpdateHelper(scriptPath); err != nil {
		_ = os.Remove(scriptPath)
		writeError(w, http.StatusInternalServerError, "启动更新程序失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"restarting": true,
		"path":       newExe,
	})
}

func updateCacheDir() (string, error) {
	base := strings.TrimSpace(os.Getenv("LOCALAPPDATA"))
	if base == "" {
		cache, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		base = cache
	}
	return filepath.Join(base, "pi-desktop", "updates"), nil
}

var updateVersionPattern = regexp.MustCompile(`[^0-9A-Za-z._-]+`)

func sanitizeUpdateVersion(version string) string {
	clean := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(version, "v"), "V"))
	clean = updateVersionPattern.ReplaceAllString(clean, "_")
	clean = strings.Trim(clean, "._-")
	if clean == "" {
		return "latest"
	}
	if len(clean) > 64 {
		clean = clean[:64]
	}
	return clean
}

func validateUpdateExecutable(path string) (string, error) {
	value := strings.TrimSpace(path)
	if value == "" {
		return "", errors.New("更新文件路径不能为空")
	}
	absolute, err := filepath.Abs(value)
	if err != nil {
		return "", err
	}
	dir, err := updateCacheDir()
	if err != nil {
		return "", err
	}
	dir, err = filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(dir, absolute)
	if err != nil || relative == "." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) || relative == ".." || filepath.IsAbs(relative) {
		return "", errors.New("更新文件必须位于更新缓存目录中")
	}
	base := strings.ToLower(filepath.Base(absolute))
	if !strings.HasPrefix(base, "pi-desktop-") || !strings.HasSuffix(base, ".exe") {
		return "", errors.New("更新文件名称无效")
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return "", errors.New("更新文件不存在")
	}
	if info.IsDir() || info.Size() <= 0 {
		return "", errors.New("更新文件无效")
	}
	return absolute, nil
}

func samePath(left, right string) bool {
	left = filepath.Clean(left)
	right = filepath.Clean(right)
	if strings.EqualFold(left, right) {
		return true
	}
	return strings.EqualFold(strings.ToLower(left), strings.ToLower(right))
}

func buildUpdateScript(targetExe, newExe string, processID int) string {
	quote := func(value string) string {
		return "'" + strings.ReplaceAll(value, "'", "''") + "'"
	}
	return fmt.Sprintf(`$ErrorActionPreference = 'SilentlyContinue'
$target = %s
$newFile = %s
$processId = %d
for ($i = 0; $i -lt 120; $i++) {
    $running = Get-Process -Id $processId -ErrorAction SilentlyContinue
    if (-not $running) { break }
    Start-Sleep -Milliseconds 500
}
Start-Sleep -Milliseconds 400
if (Test-Path -LiteralPath $target) {
    Copy-Item -LiteralPath $target -Destination ($target + '.old') -Force
}
Copy-Item -LiteralPath $newFile -Destination $target -Force
Start-Process -FilePath $target -WindowStyle Normal
Remove-Item -LiteralPath $newFile -Force
Remove-Item -LiteralPath ($target + '.old') -Force
Remove-Item -LiteralPath $MyInvocation.MyCommand.Path -Force
`, quote(targetExe), quote(newExe), processID)
}

func isHTMLErrorPage(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	head := make([]byte, 512)
	count, _ := file.Read(head)
	value := strings.ToLower(strings.TrimSpace(string(head[:count])))
	return strings.HasPrefix(value, "<!doctype") || strings.HasPrefix(value, "<html") || strings.HasPrefix(value, "<?xml")
}

func verifyAssetDigest(path, digest string) error {
	digest = strings.TrimSpace(strings.ToLower(digest))
	if digest == "" {
		return nil
	}
	if !strings.HasPrefix(digest, "sha256:") {
		return nil
	}
	want := strings.TrimPrefix(digest, "sha256:")
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return err
	}
	got := hex.EncodeToString(hash.Sum(nil))
	if !strings.EqualFold(got, want) {
		return errors.New("更新包校验失败，文件可能不完整")
	}
	return nil
}
