package cloudinary

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/security"

	"github.com/go-chi/chi/v5"
)

var validPNG = func() []byte {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}()

var validJPEG = func() []byte {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		panic(err)
	}
	return buf.Bytes()
}()

func TestSignParamsMatchesCloudinarySpec(t *testing.T) {
	got := SignParams(map[string]string{
		"timestamp": "1700000000",
		"folder":    "cinema-hub/movies",
		"empty":     "   ",
	}, "my-secret")
	sum := sha1.Sum([]byte("folder=cinema-hub/movies&timestamp=1700000000my-secret"))
	want := hex.EncodeToString(sum[:])
	if got != want {
		t.Fatalf("SignParams = %q, want %q", got, want)
	}
}

func TestDetectAndValidateImage(t *testing.T) {
	if ct, ext, err := DetectAndValidateImage(validPNG); err != nil || ct != "image/png" || ext != ".png" {
		t.Fatalf("PNG failed: ct=%q ext=%q err=%v", ct, ext, err)
	}
	if ct, ext, err := DetectAndValidateImage(validJPEG); err != nil || ct != "image/jpeg" || ext != ".jpg" {
		t.Fatalf("JPEG failed: ct=%q ext=%q err=%v", ct, ext, err)
	}
	if _, _, err := DetectAndValidateImage(nil); err == nil {
		t.Fatal("expected error for empty bytes")
	}
	if _, _, err := DetectAndValidateImage([]byte("<svg onload=alert(1)></svg>")); err == nil {
		t.Fatal("expected SVG rejected")
	}
	if _, _, err := DetectAndValidateImage([]byte("<html><body>xss</body></html>")); err == nil {
		t.Fatal("expected HTML rejected")
	}
	if _, _, err := DetectAndValidateImage([]byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01}); err == nil {
		t.Fatal("expected truncated/corrupt JPEG header rejected")
	}
	oversized := make([]byte, MaxImageBytes+1)
	copy(oversized, validPNG)
	if _, _, err := DetectAndValidateImage(oversized); err == nil {
		t.Fatal("expected >5MiB rejected")
	}
}

func TestClientSignedUploadAndSecurityChecks(t *testing.T) {
	fixedNow := time.Unix(1700000123, 0)
	var gotPath, gotAPIKey, gotTS, gotSig, gotFolder string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			t.Errorf("ParseMultipartForm: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		gotAPIKey = r.FormValue("api_key")
		gotTS = r.FormValue("timestamp")
		gotSig = r.FormValue("signature")
		gotFolder = r.FormValue("folder")

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"secure_url": "https://res.cloudinary.com/demo/image/upload/v1/cinema-hub/movies/poster.png",
			"public_id":  "cinema-hub/movies/poster",
			"width":      800,
			"height":     1200,
			"format":     "png",
			"bytes":      len(validPNG),
		})
	}))
	defer srv.Close()

	cfg := &config.Config{
		CloudinaryCloudName:    "demo",
		CloudinaryAPIKey:       "key123",
		CloudinaryAPISecret:    "sec456",
		CloudinaryUploadFolder: "cinema-hub",
	}
	client := NewClient(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), WithBaseURL(srv.URL), WithClock(func() time.Time { return fixedNow }))

	res, err := client.UploadImage(context.Background(), UploadRequest{
		Folder:   "movies",
		Filename: "../../evil/poster.exe",
		Data:     validPNG,
	})
	if err != nil {
		t.Fatalf("UploadImage failed: %v", err)
	}
	if gotPath != "/v1_1/demo/image/upload" {
		t.Fatalf("endpoint path = %q", gotPath)
	}
	if gotAPIKey != "key123" || gotTS != "1700000123" || gotFolder != "cinema-hub/movies" {
		t.Fatalf("unexpected form fields: key=%q ts=%q folder=%q", gotAPIKey, gotTS, gotFolder)
	}
	wantSig := SignParams(map[string]string{"folder": "cinema-hub/movies", "timestamp": "1700000123"}, "sec456")
	if gotSig != wantSig {
		t.Fatalf("signature = %q, want %q", gotSig, wantSig)
	}
	if res.URL != "https://res.cloudinary.com/demo/image/upload/v1/cinema-hub/movies/poster.png" || res.PublicID != "cinema-hub/movies/poster" {
		t.Fatalf("unexpected UploadResult: %+v", res)
	}
}

func TestClientRejectsNonHTTPSURLAndSupportsUnsignedPreset(t *testing.T) {
	var gotPreset string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseMultipartForm(1 << 20)
		gotPreset = r.FormValue("upload_preset")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"secure_url": "http://insecure.example/x.png",
		})
	}))
	defer srv.Close()

	cfg := &config.Config{
		CloudinaryCloudName:    "demo",
		CloudinaryUploadPreset: "unsigned_preset",
		CloudinaryUploadFolder: "cinema-hub",
	}
	client := NewClient(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), WithBaseURL(srv.URL))
	if _, err := client.UploadImage(context.Background(), UploadRequest{Folder: "avatars", Filename: "a.png", Data: validPNG}); err == nil {
		t.Fatal("expected error when secure_url is not https")
	}
	if gotPreset != "unsigned_preset" {
		t.Fatalf("expected upload_preset sent, got %q", gotPreset)
	}
}

func newMultipartImageRequest(t *testing.T, target, folder, filename string, data []byte) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if folder != "" {
		_ = mw.WriteField("folder", folder)
	}
	if data != nil {
		fw, err := mw.CreateFormFile("file", filename)
		if err != nil {
			t.Fatalf("CreateFormFile: %v", err)
		}
		_, _ = fw.Write(data)
	}
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, target, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func TestHandlerRBACAndUnconfigured503(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))

	unconfSrv := NewHandler(NewClient(&config.Config{}, silent), silent)
	r := chi.NewRouter()
	unconfSrv.RegisterRoutes(r)

	withUser := func(req *http.Request, roles ...string) *http.Request {
		p := &security.AuthPrincipal{ID: 7, Email: "u@test.vn", Roles: roles, Active: true}
		return req.WithContext(security.ContextWithPrincipal(req.Context(), p))
	}

	// Anonymous -> 401.
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, newMultipartImageRequest(t, "/uploads/image", "avatars", "a.png", validPNG))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d, want 401", rec.Code)
	}

	// USER on admin-only folder -> 403.
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, withUser(newMultipartImageRequest(t, "/uploads/image", "movies", "p.png", validPNG), "ROLE_USER"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("USER on movies status = %d, want 403", rec.Code)
	}

	// Invalid folder -> 400.
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, withUser(newMultipartImageRequest(t, "/uploads/image", "../etc", "p.png", validPNG), "ROLE_ADMIN"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid folder status = %d, want 400", rec.Code)
	}

	// USER on avatars while unconfigured -> 503.
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, withUser(newMultipartImageRequest(t, "/uploads/image", "avatars", "a.png", validPNG), "ROLE_USER"))
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "CLOUDINARY_NOT_CONFIGURED") {
		t.Fatalf("unconfigured status = %d body=%s", rec.Code, rec.Body.String())
	}

	// Configured happy path for ADMIN on movies -> 200.
	cldSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"secure_url": "https://res.cloudinary.com/demo/image/upload/v1/cinema-hub/movies/ok.png",
			"public_id":  "cinema-hub/movies/ok",
			"format":     "png",
		})
	}))
	defer cldSrv.Close()

	client := NewClient(&config.Config{
		CloudinaryCloudName:    "demo",
		CloudinaryAPIKey:       "k",
		CloudinaryAPISecret:    "s",
		CloudinaryUploadFolder: "cinema-hub",
	}, silent, WithBaseURL(cldSrv.URL))

	r2 := chi.NewRouter()
	NewHandler(client, silent).RegisterRoutes(r2)

	rec = httptest.NewRecorder()
	r2.ServeHTTP(rec, withUser(newMultipartImageRequest(t, "/uploads/image", "movies", "ok.png", validPNG), "ROLE_ADMIN"))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "https://res.cloudinary.com/demo/image/upload/v1/cinema-hub/movies/ok.png") {
		t.Fatalf("ADMIN upload status = %d body=%s", rec.Code, rec.Body.String())
	}

	// Private folder "refund-proofs" MUST be rejected on public upload endpoint even for ADMIN.
	rec = httptest.NewRecorder()
	r2.ServeHTTP(rec, withUser(newMultipartImageRequest(t, "/uploads/image", "refund-proofs", "proof.png", validPNG), "ROLE_ADMIN"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ADMIN public upload to refund-proofs = %d, want 400 body=%s", rec.Code, rec.Body.String())
	}

	// GeneratePrivateDownloadURL rejects path traversal and invalid formats, and escapes query params.
	if _, _, err := client.GeneratePrivateDownloadURL("../secret", "png", 0); err == nil {
		t.Fatal("expected error for public_id traversal")
	}
	if _, _, err := client.GeneratePrivateDownloadURL("cinema-hub/refund-proofs/abc", "svg", 0); err == nil {
		t.Fatal("expected error for unsupported format svg")
	}
	dlURL, _, err := client.GeneratePrivateDownloadURL("cinema-hub/refund-proofs/abc", "png", 0)
	if err != nil || !strings.Contains(dlURL, "type=authenticated") || !strings.Contains(dlURL, "format=png") {
		t.Fatalf("GeneratePrivateDownloadURL failed: url=%s err=%v", dlURL, err)
	}
}
