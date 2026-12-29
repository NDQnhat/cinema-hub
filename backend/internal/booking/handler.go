package booking

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/security"

	"github.com/go-chi/chi/v5"
)

// Handler registers all 21 Wave 4 HTTP endpoints across:
//   - SeatController (2 endpoints, public)
//   - BookingController (8 endpoints, USER / USER|ADMIN)
//   - NotificationController (5 endpoints, authenticated)
//   - AdminBookingController (6 endpoints, ADMIN only)
type Handler struct {
	svc *Service
	hub *SeatEventHub
	log *slog.Logger
}

// NewHandler creates a Wave 4 HTTP handler.
func NewHandler(svc *Service, hub *SeatEventHub, log *slog.Logger) *Handler {
	if log == nil {
		log = slog.Default()
	}
	return &Handler{
		svc: svc,
		hub: hub,
		log: log,
	}
}

// RegisterRoutes mounts all 21 Wave 4 routes flat under /api/v1 with fail-closed RBAC.
func (h *Handler) RegisterRoutes(r chi.Router) {
	// SeatController (2 public endpoints)
	r.Get("/seats/showtime/{showtimeId}/stream", h.streamSeatUpdates)
	r.Get("/seats/showtime/{showtimeId}", h.getSeatsByShowtime)

	// BookingController (8 endpoints)
	r.With(security.RequireRole("USER")).Get("/bookings/my", h.getMyBookings)
	r.With(security.RequireAnyRole("USER", "ADMIN")).Get("/bookings/{id}", h.getBookingByID)
	r.With(security.RequireRole("USER")).Post("/bookings", h.createBooking)
	r.With(security.RequireAnyRole("USER", "ADMIN")).Put("/bookings/{id}/confirm", h.confirmBooking)
	r.With(security.RequireRole("USER")).Put("/bookings/{id}/cancel", h.cancelBooking)
	r.With(security.RequireRole("USER")).Put("/bookings/{id}/expire", h.expireBooking)
	r.With(security.RequireRole("USER")).Post("/bookings/{id}/refund-request", h.submitRefundRequest)
	r.With(security.RequireRole("USER")).Put("/bookings/{id}/refund-request", h.resubmitRefundRequest)
	r.With(security.RequireAnyRole("USER", "ADMIN")).Get("/bookings/{id}/refund-request", h.getRefundRequestStatus)

	// NotificationController (5 endpoints, authenticated)
	r.With(security.RequireAuth).Get("/notifications", h.getMyNotifications)
	r.With(security.RequireAuth).Get("/notifications/unread-count", h.getUnreadCount)
	r.With(security.RequireAuth).Patch("/notifications/{id}/read", h.markNotificationRead)
	r.With(security.RequireAuth).Patch("/notifications/read-all", h.markAllNotificationsRead)
	r.With(security.RequireAuth).Delete("/notifications/{id}", h.deleteNotification)

	// AdminBookingController (6 endpoints, ADMIN only)
	r.With(security.RequireRole("ADMIN")).Get("/admin/bookings", h.adminGetAllBookings)
	r.With(security.RequireRole("ADMIN")).Get("/admin/bookings/{id}", h.adminGetBookingByID)
	r.With(security.RequireRole("ADMIN")).Get("/admin/bookings/user/{userId}", h.adminGetBookingsByUser)
	r.With(security.RequireRole("ADMIN")).Post("/admin/bookings", h.adminCreateBooking)
	r.With(security.RequireRole("ADMIN")).Put("/admin/bookings/{id}", h.adminUpdateBookingStatus)
	r.With(security.RequireRole("ADMIN")).Delete("/admin/bookings/{id}", h.adminDeleteBooking)
}

// --- SeatController ---

func (h *Handler) streamSeatUpdates(w http.ResponseWriter, r *http.Request) {
	showtimeID, err := parsePathInt64(r, "showtimeId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if h.hub == nil {
		httpx.WriteError(w, r, h.log, fmt.Errorf("seat event hub is not configured"))
		return
	}
	if h.svc != nil {
		exists, err := h.svc.ShowtimeExists(r.Context(), showtimeID)
		if err != nil {
			httpx.WriteError(w, r, h.log, err)
			return
		}
		if !exists {
			httpx.WriteError(w, r, h.log, domain.NewResourceNotFoundException(fmt.Sprintf("Showtime not found: %d", showtimeID)))
			return
		}
	}
	h.hub.ServeSSE(w, r, showtimeID)
}

func (h *Handler) getSeatsByShowtime(w http.ResponseWriter, r *http.Request) {
	showtimeID, err := parsePathInt64(r, "showtimeId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	seats, err := h.svc.GetSeatsByShowtime(r.Context(), showtimeID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(seats, "Success"))
}

// --- BookingController ---

func (h *Handler) getMyBookings(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	var statusFilter *domain.BookingStatus
	if raw := strings.TrimSpace(r.URL.Query().Get("status")); raw != "" {
		parsed, err := domain.ParseBookingStatus(raw)
		if err != nil {
			httpx.WriteError(w, r, h.log, &httpx.MethodParamValidationError{
				Errors: []string{"status: invalid BookingStatus value"},
			})
			return
		}
		statusFilter = &parsed
	}
	bookings, err := h.svc.GetBookingsByUserID(r.Context(), p.ID, statusFilter)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(bookings, "Success"))
}

func (h *Handler) getBookingByID(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetBookingByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	// Matches BookingController.java:60-62: 404 first, then AccessDeniedException (403 ACCESS_DENIED).
	if !p.HasRole("ADMIN") && (resp.UserID == nil || *resp.UserID != p.ID) {
		httpx.WriteError(w, r, h.log, domain.NewAccessDeniedError("You do not own this booking"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessPtr(resp, "Success"))
}

func (h *Handler) createBooking(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	var req BookingRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	// Deliberately ignore req.UserID; client bookings always belong to the authenticated principal.
	resp, err := h.svc.CreateBooking(r.Context(), p.ID, *req.ShowtimeID, req.SeatIDValues())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccessPtr(resp, "Đặt vé thành công"))
}

func (h *Handler) confirmBooking(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var ownerFilter *int64
	if !p.HasRole("ADMIN") {
		uid := p.ID
		ownerFilter = &uid
	}
	if err := h.svc.ConfirmBooking(r.Context(), id, ownerFilter); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Xác nhận đơn thành công"))
}

func (h *Handler) cancelBooking(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.CancelBooking(r.Context(), id, p.ID); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Hủy đơn thành công"))
}

func (h *Handler) expireBooking(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.ExpireBooking(r.Context(), id, p.ID); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	// ASCII message matches BookingController.java:112 verbatim.
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Don dat ve da het han"))
}

func (h *Handler) submitRefundRequest(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req RefundSubmitRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.SubmitRefundRequestWithBank(r.Context(), id, p.ID, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccessPtr(resp, "Đã gửi yêu cầu hoàn tiền, vui lòng chờ Admin xét duyệt"))
}

func (h *Handler) resubmitRefundRequest(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req RefundSubmitRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.ResubmitRefundRequest(r.Context(), id, p.ID, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessPtr(resp, "Đã cập nhật thông tin và gửi lại yêu cầu hoàn tiền"))
}

func (h *Handler) getRefundRequestStatus(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetLatestRefundRequestForBooking(r.Context(), id, p.ID, p.HasRole("ADMIN"))
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessPtr(resp, "Success"))
}

// --- NotificationController ---

func (h *Handler) getMyNotifications(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	page, err := parseOptionalQueryInt(r, "page", 0)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	size, err := parseOptionalQueryInt(r, "size", 20)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	items, err := h.svc.GetMyNotifications(r.Context(), p.ID, page, size)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(items, "Lấy danh sách thông báo thành công"))
}

func (h *Handler) getUnreadCount(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	count, err := h.svc.GetUnreadNotificationCount(r.Context(), p.ID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(UnreadCountResponse{UnreadCount: count}, "Success"))
}

func (h *Handler) markNotificationRead(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.MarkNotificationAsRead(r.Context(), id, p.ID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessPtr(resp, "Đã đánh dấu đã đọc"))
}

func (h *Handler) markAllNotificationsRead(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	updated, err := h.svc.MarkAllNotificationsAsRead(r.Context(), p.ID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(ReadAllResponse{UpdatedCount: updated}, "Đã đánh dấu tất cả thông báo là đã đọc"))
}

func (h *Handler) deleteNotification(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.DeleteNotification(r.Context(), id, p.ID); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Đã xóa thông báo"))
}

// --- AdminBookingController ---

func (h *Handler) adminGetAllBookings(w http.ResponseWriter, r *http.Request) {
	bookings, err := h.svc.GetAllBookings(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(bookings, "Success"))
}

func (h *Handler) adminGetBookingByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetBookingByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessPtr(resp, "Success"))
}

func (h *Handler) adminGetBookingsByUser(w http.ResponseWriter, r *http.Request) {
	userID, err := parsePathInt64(r, "userId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	bookings, err := h.svc.GetBookingsByUserID(r.Context(), userID, nil)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(bookings, "Success"))
}

func (h *Handler) adminCreateBooking(w http.ResponseWriter, r *http.Request) {
	var req BookingRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if req.UserID == nil {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException("userId is required"))
		return
	}
	resp, err := h.svc.CreateBooking(r.Context(), *req.UserID, *req.ShowtimeID, req.SeatIDValues())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccessPtr(resp, "Created successfully"))
}

func (h *Handler) adminUpdateBookingStatus(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req BookingStatusUpdateRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.UpdateBookingStatus(r.Context(), id, req.Status); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Updated successfully"))
}

func (h *Handler) adminDeleteBooking(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.DeleteBookingByAdmin(r.Context(), id); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Deleted successfully"))
}

func parsePathInt64(r *http.Request, name string) (int64, error) {
	raw := chi.URLParam(r, name)
	val, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || val <= 0 {
		return 0, &httpx.MethodParamValidationError{
			Errors: []string{fmt.Sprintf("%s: must be a valid positive integer", name)},
		}
	}
	return val, nil
}

func parseOptionalQueryInt(r *http.Request, name string, fallback int) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return fallback, nil
	}
	val, err := strconv.Atoi(raw)
	if err != nil {
		return 0, &httpx.MethodParamValidationError{
			Errors: []string{fmt.Sprintf("%s: must be a valid integer", name)},
		}
	}
	return val, nil
}
