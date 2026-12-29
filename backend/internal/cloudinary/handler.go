package cloudinary

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/security"

	"github.com/go-chi/chi/v5"
)

const (
	maxMultipartOverhead     = 1 << 20 // 1 MiB overhead for form fields/headers
	maxConcurrentUploads     = 4
	maxConcurrentUserUploads = 3 // reserves 1 slot for ADMIN uploads
	maxUploadsPerUserWindow  = 15
	uploadRateWindow         = time.Minute
	maxUploadRateBuckets     = 5000
)

// Handler exposes POST /api/v1/uploads/image for Cloudinary image uploads.
type Handler struct {
	uploader  Uploader
	log       *slog.Logger
	sem       chan struct{}
	userSem   chan struct{}
	rateMu    sync.Mutex
	userRates map[string][]time.Time
	now       func() time.Time
}

// NewHandler creates a Cloudinary upload HTTP handler.
func NewHandler(uploader Uploader, log *slog.Logger) *Handler {
	if log == nil {
		log = slog.Default()
	}
	return &Handler{
		uploader:  uploader,
		log:       log,
		sem:       make(chan struct{}, maxConcurrentUploads),
		userSem:   make(chan struct{}, maxConcurrentUserUploads),
		userRates: make(map[string][]time.Time),
		now:       time.Now,
	}
}

// RegisterRoutes mounts POST /uploads/image behind RequireAuth.
// Non-avatar folders (movies, actors, directors, news, combos, users) enforce ROLE_ADMIN.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(pr chi.Router) {
		pr.Use(security.RequireAuth)
		pr.Post("/uploads/image", h.UploadImage)
	})
}

// UploadImage handles multipart/form-data image uploads to Cloudinary.
// Form fields:
//   - file (required): JPEG, PNG, GIF, or WebP up to 5 MiB (verified by magic bytes)
//   - folder (optional, default "avatars"): allow-listed logical folder
func (h *Handler) UploadImage(w http.ResponseWriter, r *http.Request) {
	principal := security.PrincipalFromContext(r.Context())
	if principal == nil {
		httpx.WriteError(w, r, h.log, domain.NewUnauthorizedException("Vui lòng đăng nhập để tải ảnh lên"))
		return
	}

	isAdmin := principal.HasRole("ADMIN")
	if !isAdmin && !h.allowUserUpload(principal.ID) {
		httpx.WriteError(w, r, h.log, domain.NewTooManyRequestsException("Bạn đã tải ảnh quá nhiều lần, vui lòng thử lại sau 1 phút"))
		return
	}
	if !isAdmin {
		select {
		case h.userSem <- struct{}{}:
			defer func() { <-h.userSem }()
		default:
			httpx.WriteError(w, r, h.log, domain.NewTooManyRequestsException("Hệ thống đang xử lý quá nhiều ảnh cùng lúc, vui lòng thử lại sau"))
			return
		}
	}

	select {
	case h.sem <- struct{}{}:
		defer func() { <-h.sem }()
	default:
		httpx.WriteError(w, r, h.log, domain.NewTooManyRequestsException("Hệ thống đang xử lý quá nhiều ảnh cùng lúc, vui lòng thử lại sau"))
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, MaxImageBytes+maxMultipartOverhead)
	if err := r.ParseMultipartForm(MaxImageBytes + maxMultipartOverhead); err != nil {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException("Yêu cầu upload phải là multipart/form-data và không vượt quá 5 MB"))
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	folder, adminOnly, valid := ValidateFolder(r.FormValue("folder"))
	if !valid {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException("Thư mục upload không hợp lệ (chỉ chấp nhận: avatars, movies, actors, directors, news, combos, users)"))
		return
	}
	if adminOnly && !principal.HasRole("ADMIN") {
		httpx.WriteError(w, r, h.log, domain.NewForbiddenException("Chỉ quản trị viên mới có quyền upload ảnh vào thư mục này"))
		return
	}

	if h.uploader == nil || !h.uploader.IsConfigured() {
		writeNotConfigured(w, r)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException("Vui lòng chọn file hình ảnh (trường 'file')"))
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, MaxImageBytes+1))
	if err != nil {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException("Không thể đọc dữ liệu file hình ảnh"))
		return
	}
	if _, _, err := DetectAndValidateImage(data); err != nil {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException(err.Error()))
		return
	}

	res, err := h.uploader.UploadImage(r.Context(), UploadRequest{
		Folder:   folder,
		Filename: header.Filename,
		Data:     data,
	})
	if err != nil {
		if errors.Is(err, ErrNotConfigured) {
			writeNotConfigured(w, r)
			return
		}
		httpx.WriteError(w, r, h.log, domain.NewBusinessException(err.Error()))
		return
	}

	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(res, "Upload hình ảnh thành công"))
}

func (h *Handler) allowUserUpload(userID int64) bool {
	key := strconv.FormatInt(userID, 10)
	now := h.now()
	cutoff := now.Add(-uploadRateWindow)

	h.rateMu.Lock()
	defer h.rateMu.Unlock()

	if _, exists := h.userRates[key]; !exists && len(h.userRates) >= maxUploadRateBuckets {
		for k, ts := range h.userRates {
			keep := ts[:0]
			for _, t := range ts {
				if t.After(cutoff) {
					keep = append(keep, t)
				}
			}
			if len(keep) == 0 {
				delete(h.userRates, k)
			} else {
				h.userRates[k] = keep
			}
		}
		if len(h.userRates) >= maxUploadRateBuckets {
			for k := range h.userRates {
				delete(h.userRates, k)
				break
			}
		}
	}

	ts := h.userRates[key]
	keep := ts[:0]
	for _, t := range ts {
		if t.After(cutoff) {
			keep = append(keep, t)
		}
	}
	if len(keep) >= maxUploadsPerUserWindow {
		h.userRates[key] = keep
		return false
	}
	h.userRates[key] = append(keep, now)
	return true
}

func writeNotConfigured(w http.ResponseWriter, r *http.Request) {
	reqID := httpx.RequestIDFromContext(r.Context())
	httpx.WriteJSON(w, http.StatusServiceUnavailable, httpx.ErrorResponse{
		Success:   false,
		Message:   strPtr("Cloudinary chưa được cấu hình (thiếu CLOUDINARY_CLOUD_NAME và thông tin xác thực)"),
		Code:      strPtr("CLOUDINARY_NOT_CONFIGURED"),
		ErrorID:   strPtrIfNotEmpty(reqID),
		Timestamp: httpx.NowTimestamp(),
	})
}

func strPtr(s string) *string { return &s }

func strPtrIfNotEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
