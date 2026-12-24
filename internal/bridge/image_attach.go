package bridge

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const maxImageAttachmentBytes int64 = 20 * 1024 * 1024

type imageAttachmentRequest struct {
	Path string `json:"path"`
	URL  string `json:"url"`
}

type imageContentSource struct {
	Type         string `json:"type"`
	MediaType    string `json:"media_type"`
	MediaTypeAlt string `json:"mediaType"`
	MimeType     string `json:"mimeType"`
	Data         string `json:"data"`
	URL          string `json:"url"`
}

type imageContentBlock struct {
	Type     string              `json:"type"`
	Data     string              `json:"data"`
	MimeType string              `json:"mimeType"`
	URL      string              `json:"url"`
	Source   *imageContentSource `json:"source"`
}

// messageImages extracts displayable image attachments from a pi message
// content payload. Pi stores user images either as flat blocks
// ({type:"image", data, mimeType}) or provider-shaped blocks
// ({type:"image", source:{type:"base64", media_type, data}}).
func messageImages(raw json.RawMessage) []map[string]any {
	out := []map[string]any{}
	if len(raw) == 0 {
		return out
	}
	var blocks []imageContentBlock
	if err := json.Unmarshal(raw, &blocks); err != nil {
		return out
	}
	index := 0
	for _, block := range blocks {
		if !strings.EqualFold(strings.TrimSpace(block.Type), "image") {
			continue
		}
		data := strings.TrimSpace(block.Data)
		mimeType := strings.TrimSpace(block.MimeType)
		rawURL := strings.TrimSpace(block.URL)
		if block.Source != nil {
			if data == "" {
				data = strings.TrimSpace(block.Source.Data)
			}
			if mimeType == "" {
				mimeType = firstNonEmpty(block.Source.MediaType, block.Source.MediaTypeAlt, block.Source.MimeType)
			}
			if rawURL == "" {
				rawURL = strings.TrimSpace(block.Source.URL)
			}
		}
		if data == "" && rawURL == "" {
			continue
		}
		if mimeType == "" {
			if parsed, err := url.Parse(rawURL); err == nil {
				mimeType = mime.TypeByExtension(strings.ToLower(filepath.Ext(parsed.Path)))
			}
			if mimeType == "" {
				mimeType = "image/png"
			}
		}
		index++
		entry := map[string]any{
			"mimeType": mimeType,
			"name":     fmt.Sprintf("image-%d.%s", index, imageExtensionForMime(mimeType)),
		}
		if data != "" {
			entry["url"] = "data:" + mimeType + ";base64," + data
		} else {
			entry["url"] = rawURL
		}
		out = append(out, entry)
	}
	return out
}

func imageExtensionForMime(mimeType string) string {
	switch strings.ToLower(strings.TrimSpace(strings.Split(mimeType, ";")[0])) {
	case "image/jpeg", "image/jpg":
		return "jpg"
	case "image/gif":
		return "gif"
	case "image/webp":
		return "webp"
	case "image/svg+xml":
		return "svg"
	case "image/bmp":
		return "bmp"
	case "image/avif":
		return "avif"
	case "image/x-icon", "image/vnd.microsoft.icon":
		return "ico"
	default:
		return "png"
	}
}

// handleFileImage reads a local image or fetches an http(s) image so the
// renderer can turn a dropped file:// / web image into a real image attachment.
func (s *Server) handleFileImage(w http.ResponseWriter, r *http.Request) {
	var req imageAttachmentRequest
	if err := decodeJSONBody(w, r, &req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	pathValue := strings.TrimSpace(req.Path)
	urlValue := strings.TrimSpace(req.URL)
	if pathValue == "" && urlValue == "" {
		writeError(w, http.StatusBadRequest, "path or url is required")
		return
	}
	var (
		name     string
		mimeType string
		data     []byte
		err      error
	)
	if pathValue != "" {
		name, mimeType, data, err = readLocalImage(pathValue)
	} else {
		name, mimeType, data, err = fetchRemoteImage(r, urlValue)
	}
	if err != nil {
		writeImageAttachmentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"name":     name,
		"mimeType": mimeType,
		"dataUrl":  "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data),
	})
}

var errImageTooLarge = errors.New("image is larger than 20MB")
var errNotImage = errors.New("file is not a supported image")
var errImagePathNotAbsolute = errors.New("image path must be absolute")

func readLocalImage(pathValue string) (string, string, []byte, error) {
	clean := filepath.Clean(strings.TrimSpace(pathValue))
	if clean == "" {
		return "", "", nil, errPathRequired
	}
	if !filepath.IsAbs(clean) {
		return "", "", nil, errImagePathNotAbsolute
	}
	info, err := os.Stat(clean)
	if err != nil {
		return "", "", nil, err
	}
	if info.IsDir() {
		return "", "", nil, errNotFile
	}
	if info.Size() > maxImageAttachmentBytes {
		return "", "", nil, errImageTooLarge
	}
	data, err := os.ReadFile(clean)
	if err != nil {
		return "", "", nil, err
	}
	mimeType := detectImageMime(clean, data)
	if mimeType == "" {
		return "", "", nil, errNotImage
	}
	return filepath.Base(clean), mimeType, data, nil
}

func fetchRemoteImage(r *http.Request, rawURL string) (string, string, []byte, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", "", nil, fmt.Errorf("invalid image url: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", "", nil, errors.New("image url must use http or https")
	}
	if isBlockedImageHost(parsed.Hostname()) {
		return "", "", nil, errors.New("image url points to a local or private address")
	}
	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(next *http.Request, via []*http.Request) error {
			if len(via) >= 4 {
				return errors.New("too many image redirects")
			}
			if next.URL.Scheme != "http" && next.URL.Scheme != "https" {
				return errors.New("image redirect must use http or https")
			}
			if isBlockedImageHost(next.URL.Hostname()) {
				return errors.New("image redirect points to a local or private address")
			}
			return nil
		},
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, rawURL, nil)
	if err != nil {
		return "", "", nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", nil, fmt.Errorf("image request failed with status %d", resp.StatusCode)
	}
	if resp.ContentLength > maxImageAttachmentBytes {
		return "", "", nil, errImageTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxImageAttachmentBytes+1))
	if err != nil {
		return "", "", nil, err
	}
	if int64(len(data)) > maxImageAttachmentBytes {
		return "", "", nil, errImageTooLarge
	}
	mimeType := strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0])
	if !strings.HasPrefix(strings.ToLower(mimeType), "image/") {
		mimeType = detectImageMime(parsed.Path, data)
	}
	if mimeType == "" {
		return "", "", nil, errNotImage
	}
	name := filepath.Base(parsed.Path)
	if name == "" || name == "." || name == "/" {
		name = "remote-image." + imageExtensionForMime(mimeType)
	}
	return name, mimeType, data, nil
}

func detectImageMime(pathValue string, data []byte) string {
	detected := http.DetectContentType(data)
	if strings.HasPrefix(strings.ToLower(detected), "image/") {
		return strings.Split(detected, ";")[0]
	}
	extMime := mime.TypeByExtension(strings.ToLower(filepath.Ext(pathValue)))
	if strings.HasPrefix(strings.ToLower(extMime), "image/") {
		return strings.Split(extMime, ";")[0]
	}
	return ""
}

func isBlockedImageHost(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return true
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
			return true
		}
	}
	return false
}

func writeImageAttachmentError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errPathRequired), errors.Is(err, errImagePathNotAbsolute), errors.Is(err, errNotImage), errors.Is(err, errNotFile):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, errImageTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, err.Error())
	case isNotExist(err):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writeError(w, http.StatusBadGateway, err.Error())
	}
}
