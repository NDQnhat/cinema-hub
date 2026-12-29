package cloudinary

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/config"
)

const (
	// MaxImageBytes caps uploaded images at 5 MiB.
	MaxImageBytes        = 5 << 20
	defaultUploadTimeout = 15 * time.Second
	maxResponseBodyBytes = 1 << 20
	defaultBaseFolder    = "cinema-hub"
)

// ErrNotConfigured indicates Cloudinary credentials are missing.
var ErrNotConfigured = errors.New("cloudinary is not configured")

// allowedImageContentTypes restricts uploads to safe raster image formats detected by magic bytes.
// SVG/HTML are intentionally rejected to prevent stored XSS.
var allowedImageContentTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

// allowedFolders defines public upload folders accepted by POST /api/v1/uploads/image.
// Boolean value indicates whether ROLE_ADMIN is required.
// Private folders like "refund-proofs" are intentionally excluded so they can only be
// uploaded via UploadAuthenticatedImage.
var allowedFolders = map[string]bool{
	"avatars":   false, // any authenticated user
	"movies":    true,
	"actors":    true,
	"directors": true,
	"news":      true,
	"combos":    true,
	"users":     true,
}

var allowedPrivateFolders = map[string]bool{
	"refund-proofs": true,
}

var allowedDownloadFormats = map[string]bool{
	"jpg":  true,
	"jpeg": true,
	"png":  true,
	"gif":  true,
	"webp": true,
}

// UploadRequest contains validated image bytes and target folder.
type UploadRequest struct {
	Folder   string
	Filename string
	Data     []byte
}

// UploadResult is returned to clients so they can persist url in entity *_url columns.
type UploadResult struct {
	URL      string `json:"url"`
	PublicID string `json:"public_id"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Format   string `json:"format"`
	Bytes    int64  `json:"bytes"`
	Folder   string `json:"folder"`
}

// Uploader abstracts Cloudinary image uploads for handler tests.
type Uploader interface {
	IsConfigured() bool
	UploadImage(ctx context.Context, req UploadRequest) (UploadResult, error)
}

// Client uploads validated raster images to Cloudinary via signed SHA-1 API or unsigned upload preset.
type Client struct {
	cloudName    string
	apiKey       string
	apiSecret    string
	uploadPreset string
	baseFolder   string
	baseURL      string
	httpClient   *http.Client
	now          func() time.Time
	log          *slog.Logger
}

// ClientOption customizes Client (primarily for deterministic tests).
type ClientOption func(*Client)

// WithBaseURL overrides https://api.cloudinary.com (used by httptest.NewServer).
func WithBaseURL(url string) ClientOption {
	return func(c *Client) {
		if trimmed := strings.TrimRight(strings.TrimSpace(url), "/"); trimmed != "" {
			c.baseURL = trimmed
		}
	}
}

// WithHTTPClient overrides the outbound HTTP client.
func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithClock overrides the signing timestamp clock.
func WithClock(now func() time.Time) ClientOption {
	return func(c *Client) {
		if now != nil {
			c.now = now
		}
	}
}

// NewClient constructs a Cloudinary Client from Config.
func NewClient(cfg *config.Config, log *slog.Logger, opts ...ClientOption) *Client {
	if log == nil {
		log = slog.Default()
	}
	var c *Client
	if cfg != nil {
		baseFolder := sanitizeBaseFolder(cfg.CloudinaryUploadFolder)
		c = &Client{
			cloudName:    strings.TrimSpace(cfg.CloudinaryCloudName),
			apiKey:       strings.TrimSpace(cfg.CloudinaryAPIKey),
			apiSecret:    strings.TrimSpace(cfg.CloudinaryAPISecret),
			uploadPreset: strings.TrimSpace(cfg.CloudinaryUploadPreset),
			baseFolder:   baseFolder,
			baseURL:      "https://api.cloudinary.com",
			httpClient:   &http.Client{Timeout: defaultUploadTimeout},
			now:          time.Now,
			log:          log,
		}
	} else {
		c = &Client{
			baseFolder: defaultBaseFolder,
			baseURL:    "https://api.cloudinary.com",
			httpClient: &http.Client{Timeout: defaultUploadTimeout},
			now:        time.Now,
			log:        log,
		}
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

// IsConfigured reports whether signed credentials or unsigned preset credentials are present.
func (c *Client) IsConfigured() bool {
	if c == nil || c.cloudName == "" {
		return false
	}
	return (c.apiKey != "" && c.apiSecret != "") || c.uploadPreset != ""
}

// ValidateFolder returns the normalized public folder name and whether ADMIN role is required.
func ValidateFolder(raw string) (folder string, adminOnly bool, ok bool) {
	f := strings.ToLower(strings.TrimSpace(raw))
	if f == "" {
		return "avatars", false, true
	}
	adminOnly, ok = allowedFolders[f]
	if !ok {
		return "", false, false
	}
	return f, adminOnly, true
}

// ValidatePrivateFolder validates folders restricted to authenticated/private Cloudinary delivery.
func ValidatePrivateFolder(raw string) (string, bool) {
	f := strings.ToLower(strings.TrimSpace(raw))
	return f, allowedPrivateFolders[f]
}

// DetectAndValidateImage validates non-empty size, MaxImageBytes cap, and raster magic bytes.
func DetectAndValidateImage(data []byte) (contentType, ext string, err error) {
	if len(data) == 0 {
		return "", "", errors.New("File hình ảnh không được để trống")
	}
	if len(data) > MaxImageBytes {
		return "", "", fmt.Errorf("Kích thước hình ảnh tối đa %d MB", MaxImageBytes/(1<<20))
	}
	head := data
	if len(head) > 512 {
		head = head[:512]
	}
	detected := http.DetectContentType(head)
	ext, ok := allowedImageContentTypes[detected]
	if !ok {
		return "", "", errors.New("Định dạng hình ảnh không được hỗ trợ (chỉ chấp nhận JPEG, PNG, GIF, WebP)")
	}
	if detected != "image/webp" {
		if _, _, decErr := image.DecodeConfig(bytes.NewReader(data)); decErr != nil {
			return "", "", errors.New("Dữ liệu file hình ảnh không hợp lệ hoặc bị hỏng")
		}
	} else if len(data) < 12 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return "", "", errors.New("Dữ liệu file WebP không hợp lệ")
	}
	return detected, ext, nil
}

// UploadImage uploads a validated image to Cloudinary and returns its HTTPS secure_url metadata.
func (c *Client) UploadImage(ctx context.Context, req UploadRequest) (UploadResult, error) {
	if !c.IsConfigured() {
		return UploadResult{}, ErrNotConfigured
	}
	folder, _, ok := ValidateFolder(req.Folder)
	if !ok {
		return UploadResult{}, fmt.Errorf("Thư mục upload không hợp lệ: %q", req.Folder)
	}
	_, ext, err := DetectAndValidateImage(req.Data)
	if err != nil {
		return UploadResult{}, err
	}

	targetFolder := folder
	if c.baseFolder != "" {
		targetFolder = c.baseFolder + "/" + folder
	}
	safeName := sanitizeFilename(req.Filename, ext)

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)

	fw, err := mw.CreateFormFile("file", safeName)
	if err != nil {
		return UploadResult{}, fmt.Errorf("create multipart file field: %w", err)
	}
	if _, err := fw.Write(req.Data); err != nil {
		return UploadResult{}, fmt.Errorf("write image bytes: %w", err)
	}

	if err := mw.WriteField("folder", targetFolder); err != nil {
		return UploadResult{}, fmt.Errorf("write folder field: %w", err)
	}

	if c.apiKey != "" && c.apiSecret != "" {
		ts := strconv.FormatInt(c.now().Unix(), 10)
		sig := SignParams(map[string]string{
			"folder":    targetFolder,
			"timestamp": ts,
		}, c.apiSecret)
		if err := mw.WriteField("api_key", c.apiKey); err != nil {
			return UploadResult{}, fmt.Errorf("write api_key field: %w", err)
		}
		if err := mw.WriteField("timestamp", ts); err != nil {
			return UploadResult{}, fmt.Errorf("write timestamp field: %w", err)
		}
		if err := mw.WriteField("signature", sig); err != nil {
			return UploadResult{}, fmt.Errorf("write signature field: %w", err)
		}
	} else {
		if err := mw.WriteField("upload_preset", c.uploadPreset); err != nil {
			return UploadResult{}, fmt.Errorf("write upload_preset field: %w", err)
		}
	}

	if err := mw.Close(); err != nil {
		return UploadResult{}, fmt.Errorf("close multipart writer: %w", err)
	}

	endpoint := fmt.Sprintf("%s/v1_1/%s/image/upload", c.baseURL, c.cloudName)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return UploadResult{}, fmt.Errorf("build cloudinary request: %w", err)
	}
	httpReq.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.log.Error("Cloudinary upload request failed", "folder", targetFolder, "error", err)
		return UploadResult{}, errors.New("Không thể kết nối Cloudinary để tải ảnh lên")
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes+1))
	if err != nil {
		return UploadResult{}, errors.New("Không thể đọc phản hồi từ Cloudinary")
	}
	if len(respBody) > maxResponseBodyBytes {
		return UploadResult{}, errors.New("Phản hồi Cloudinary vượt quá giới hạn cho phép")
	}

	var parsed cloudinaryAPIResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		c.log.Error("Failed to parse Cloudinary response", "status", resp.StatusCode, "folder", targetFolder)
		return UploadResult{}, errors.New("Phản hồi Cloudinary không hợp lệ")
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := "Cloudinary từ chối yêu cầu upload hình ảnh"
		if parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
			c.log.Warn("Cloudinary rejected upload", "status", resp.StatusCode, "folder", targetFolder, "reason", parsed.Error.Message)
		}
		return UploadResult{}, errors.New(msg)
	}

	secureURL := strings.TrimSpace(parsed.SecureURL)
	if !strings.HasPrefix(strings.ToLower(secureURL), "https://") {
		return UploadResult{}, errors.New("Cloudinary không trả về secure_url HTTPS hợp lệ")
	}

	return UploadResult{
		URL:      secureURL,
		PublicID: parsed.PublicID,
		Width:    parsed.Width,
		Height:   parsed.Height,
		Format:   parsed.Format,
		Bytes:    parsed.Bytes,
		Folder:   targetFolder,
	}, nil
}

// SignedURLTTL is the default expiry for private refund proof URLs (10 minutes).
const SignedURLTTL = 10 * time.Minute

// UploadAuthenticatedImage uploads a private (type=authenticated) image to Cloudinary
// so it cannot be fetched without an expiring signed URL. Requires signed API credentials.
func (c *Client) UploadAuthenticatedImage(ctx context.Context, req UploadRequest) (UploadResult, error) {
	if c == nil || c.cloudName == "" || c.apiKey == "" || c.apiSecret == "" {
		return UploadResult{}, ErrNotConfigured
	}
	folder, ok := ValidatePrivateFolder(req.Folder)
	if !ok {
		return UploadResult{}, fmt.Errorf("Thư mục upload riêng tư không hợp lệ: %q", req.Folder)
	}
	_, ext, err := DetectAndValidateImage(req.Data)
	if err != nil {
		return UploadResult{}, err
	}

	targetFolder := folder
	if c.baseFolder != "" {
		targetFolder = c.baseFolder + "/" + folder
	}
	safeName := sanitizeFilename(req.Filename, ext)

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)

	fw, err := mw.CreateFormFile("file", safeName)
	if err != nil {
		return UploadResult{}, fmt.Errorf("create multipart file field: %w", err)
	}
	if _, err := fw.Write(req.Data); err != nil {
		return UploadResult{}, fmt.Errorf("write image bytes: %w", err)
	}

	ts := strconv.FormatInt(c.now().Unix(), 10)
	params := map[string]string{
		"folder":    targetFolder,
		"timestamp": ts,
		"type":      "authenticated",
	}
	sig := SignParams(params, c.apiSecret)

	for k, v := range map[string]string{
		"folder":    targetFolder,
		"timestamp": ts,
		"type":      "authenticated",
		"api_key":   c.apiKey,
		"signature": sig,
	} {
		if err := mw.WriteField(k, v); err != nil {
			return UploadResult{}, fmt.Errorf("write %s field: %w", k, err)
		}
	}
	if err := mw.Close(); err != nil {
		return UploadResult{}, fmt.Errorf("close multipart writer: %w", err)
	}

	endpoint := fmt.Sprintf("%s/v1_1/%s/image/upload", c.baseURL, c.cloudName)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return UploadResult{}, fmt.Errorf("build cloudinary request: %w", err)
	}
	httpReq.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.log.Error("Cloudinary private upload failed", "folder", targetFolder, "error", err)
		return UploadResult{}, errors.New("Không thể kết nối Cloudinary để tải chứng từ lên")
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes+1))
	if err != nil || len(respBody) > maxResponseBodyBytes {
		return UploadResult{}, errors.New("Không thể đọc phản hồi từ Cloudinary")
	}

	var parsed cloudinaryAPIResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return UploadResult{}, errors.New("Phản hồi Cloudinary không hợp lệ")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
			c.log.Warn("Cloudinary rejected private upload", "status", resp.StatusCode, "reason", parsed.Error.Message)
		}
		return UploadResult{}, errors.New("Cloudinary từ chối yêu cầu upload chứng từ")
	}
	if strings.TrimSpace(parsed.PublicID) == "" {
		return UploadResult{}, errors.New("Cloudinary không trả về public_id cho chứng từ")
	}

	return UploadResult{
		URL:      "", // intentionally omitted; clients must request a short-lived signed URL
		PublicID: parsed.PublicID,
		Width:    parsed.Width,
		Height:   parsed.Height,
		Format:   parsed.Format,
		Bytes:    parsed.Bytes,
		Folder:   targetFolder,
	}, nil
}

// GeneratePrivateDownloadURL mints a Cloudinary signed private download URL expiring after ttl
// (default 10 minutes). Expiry is enforced server-side by Cloudinary.
func (c *Client) GeneratePrivateDownloadURL(publicID, format string, ttl time.Duration) (string, time.Time, error) {
	if c == nil || c.cloudName == "" || c.apiKey == "" || c.apiSecret == "" {
		return "", time.Time{}, ErrNotConfigured
	}
	pid := strings.TrimSpace(publicID)
	if pid == "" || strings.Contains(pid, "..") {
		return "", time.Time{}, errors.New("public_id is invalid")
	}
	if ttl <= 0 {
		ttl = SignedURLTTL
	}
	now := c.now()
	expiresAt := now.Add(ttl)
	ts := strconv.FormatInt(now.Unix(), 10)
	exp := strconv.FormatInt(expiresAt.Unix(), 10)
	fmtStr := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(format)), ".")
	if fmtStr == "" {
		fmtStr = "jpg"
	}
	if !allowedDownloadFormats[fmtStr] {
		return "", time.Time{}, fmt.Errorf("unsupported download format: %q", fmtStr)
	}

	signParams := map[string]string{
		"expires_at": exp,
		"format":     fmtStr,
		"public_id":  pid,
		"timestamp":  ts,
		"type":       "authenticated",
	}
	sig := SignParams(signParams, c.apiSecret)

	// Build URL manually using strict path and query escaping.
	endpoint := fmt.Sprintf(
		"%s/v1_1/%s/image/download?api_key=%s&expires_at=%s&format=%s&public_id=%s&signature=%s&timestamp=%s&type=authenticated",
		c.baseURL,
		url.PathEscape(c.cloudName),
		queryEscape(c.apiKey),
		exp,
		queryEscape(fmtStr),
		queryEscape(pid),
		sig,
		ts,
	)
	return endpoint, expiresAt, nil
}

func queryEscape(s string) string {
	return url.QueryEscape(s)
}

// SignParams implements Cloudinary's SHA-1 parameter signature specification.
func SignParams(params map[string]string, apiSecret string) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if strings.TrimSpace(v) != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(params[k])
	}
	b.WriteString(apiSecret)
	sum := sha1.Sum([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

type cloudinaryAPIResponse struct {
	SecureURL string `json:"secure_url"`
	PublicID  string `json:"public_id"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Format    string `json:"format"`
	Bytes     int64  `json:"bytes"`
	Error     *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func sanitizeBaseFolder(raw string) string {
	trimmed := strings.Trim(strings.TrimSpace(raw), "/")
	if trimmed == "" || strings.Contains(trimmed, "..") || strings.Contains(trimmed, `\`) {
		return defaultBaseFolder
	}
	return trimmed
}

func sanitizeFilename(raw, fallbackExt string) string {
	base := filepath.Base(strings.TrimSpace(raw))
	if base == "" || base == "." || base == "/" || base == `\` {
		return "upload" + fallbackExt
	}
	if strings.HasSuffix(strings.ToLower(base), fallbackExt) {
		return base
	}
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	if stem == "" {
		stem = "upload"
	}
	return stem + fallbackExt
}
