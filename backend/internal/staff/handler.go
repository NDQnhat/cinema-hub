package staff

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"cinema-hub-backend-go/internal/adminops"
	"cinema-hub-backend-go/internal/booking"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/payment"
	"cinema-hub-backend-go/internal/security"

	"github.com/go-chi/chi/v5"
)

const (
	maxCheckInFormBodyBytes = 64 << 10
	maxConcurrentQRDecodes  = 4
)

// Handler registers all 15 Wave 5B HTTP endpoints across:
//   - StaffController (2 endpoints: QR text & multipart qrImage check-in)
//   - StaffBookingController (5 endpoints: counter bookings & combos)
//   - StaffPaymentController (5 endpoints: counter payments, NO refund/delete routes)
//   - StaffUserController (3 endpoints: customer search & quick ROLE_USER creation)
type Handler struct {
	svc        *Service
	bookingSvc BookingService
	paymentSvc PaymentService
	userSvc    UserService
	log        *slog.Logger
	qrSem      chan struct{}
}

// NewHandler creates a Wave 5B HTTP handler.
func NewHandler(
	svc *Service,
	bookingSvc BookingService,
	paymentSvc PaymentService,
	userSvc UserService,
	log *slog.Logger,
) *Handler {
	if log == nil {
		log = slog.Default()
	}
	return &Handler{
		svc:        svc,
		bookingSvc: bookingSvc,
		paymentSvc: paymentSvc,
		userSvc:    userSvc,
		log:        log,
		qrSem:      make(chan struct{}, maxConcurrentQRDecodes),
	}
}

// RegisterRoutes mounts all 15 Wave 5B routes flat under /api/v1 requiring STAFF or ADMIN.
func (h *Handler) RegisterRoutes(r chi.Router) {
	guard := security.RequireAnyRole("STAFF", "ADMIN")

	// StaffController (2 endpoints)
	r.With(guard).Post("/staff/checkin", h.checkInTicket)
	r.With(guard).Post("/staff/checkin/upload", h.checkInTicketImage)

	// StaffBookingController (5 endpoints)
	r.With(guard).Get("/staff/bookings", h.getAllBookings)
	r.With(guard).Get("/staff/bookings/{id}", h.getBookingByID)
	r.With(guard).Post("/staff/bookings", h.createBooking)
	r.With(guard).Post("/staff/bookings/{id}/combos", h.addComboToBooking)
	r.With(guard).Put("/staff/bookings/{id}", h.updateBookingStatus)

	// StaffPaymentController (5 endpoints; intentionally NO refund and NO delete route)
	r.With(guard).Get("/staff/payments", h.getAllPayments)
	r.With(guard).Get("/staff/payments/{id}", h.getPaymentByID)
	r.With(guard).Get("/staff/payments/booking/{bookingId}", h.getPaymentsByBooking)
	r.With(guard).Post("/staff/payments", h.createPayment)
	r.With(guard).Put("/staff/payments/{id}", h.updatePayment)

	// StaffUserController (3 endpoints)
	r.With(guard).Get("/staff/users", h.getAllUsers)
	r.With(guard).Get("/staff/users/{id}", h.getUserByID)
	r.With(guard).Post("/staff/users", h.createUser)
}

// --- StaffController ---

func (h *Handler) checkInTicket(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}
	qrCode, err := parseRequiredQRCodeParam(w, r)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.CheckInTicket(r.Context(), qrCode, p.ID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessPtr(resp, "Check-in successfully"))
}

func (h *Handler) checkInTicketImage(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}

	select {
	case h.qrSem <- struct{}{}:
		defer func() { <-h.qrSem }()
	default:
		httpx.WriteError(w, r, h.log, domain.NewTooManyRequestsException("Hệ thống đang xử lý quá nhiều ảnh QR cùng lúc, vui lòng thử lại sau"))
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, MaxQRImageEnvelopeBytes)
	if err := r.ParseMultipartForm(MaxQRImageBytes); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			httpx.WriteError(w, r, h.log, newQRImageTooLargeError())
			return
		}
		if errors.Is(err, http.ErrNotMultipart) || strings.TrimSpace(r.Header.Get("Content-Type")) == "" {
			httpx.WriteError(w, r, h.log, domain.NewBusinessException(MsgQRImageRequired))
			return
		}
		httpx.WriteError(w, r, h.log, domain.NewBusinessException(MsgQRImageInvalid))
		return
	}
	if r.MultipartForm != nil {
		defer func() { _ = r.MultipartForm.RemoveAll() }()
	}

	file, _, err := r.FormFile("qrImage")
	if err != nil {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException(MsgQRImageRequired))
		return
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, MaxQRImageBytes+1))
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			httpx.WriteError(w, r, h.log, newQRImageTooLargeError())
			return
		}
		httpx.WriteError(w, r, h.log, domain.NewBusinessException("Cannot read uploaded QR image"))
		return
	}
	if len(data) == 0 {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException(MsgQRImageRequired))
		return
	}
	if len(data) > MaxQRImageBytes {
		httpx.WriteError(w, r, h.log, newQRImageTooLargeError())
		return
	}

	resp, err := h.svc.CheckInTicketImage(r.Context(), data, p.ID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessPtr(resp, "Check-in successfully"))
}

// --- StaffBookingController ---

func (h *Handler) getAllBookings(w http.ResponseWriter, r *http.Request) {
	items, err := h.bookingSvc.GetAllBookings(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if items == nil {
		items = make([]booking.BookingResponse, 0)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(items, "Success"))
}

func (h *Handler) getBookingByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.bookingSvc.GetBookingByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessPtr(resp, "Success"))
}

func (h *Handler) createBooking(w http.ResponseWriter, r *http.Request) {
	var req booking.BookingRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.CreateCounterBooking(r.Context(), &req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccessPtr(resp, "Created successfully"))
}

func (h *Handler) addComboToBooking(w http.ResponseWriter, r *http.Request) {
	bookingID, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	concessionID, err := parseRequiredQueryInt64(r, "concessionId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	quantity, err := parseRequiredQueryMinInt(r, "quantity", 1)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.AddComboToBooking(r.Context(), bookingID, concessionID, quantity)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessPtr(resp, "Thêm combo vào đơn vé thành công"))
}

func (h *Handler) updateBookingStatus(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req booking.BookingStatusUpdateRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if req.Status != nil && *req.Status == domain.BookingStatusRefunded {
		httpx.WriteError(w, r, h.log, domain.NewForbiddenException(MsgStaffBookingRefundBlocked))
		return
	}
	if err := h.bookingSvc.UpdateBookingStatusByStaff(r.Context(), id, req.Status); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Updated successfully"))
}

// --- StaffPaymentController ---

func (h *Handler) getAllPayments(w http.ResponseWriter, r *http.Request) {
	items, err := h.paymentSvc.GetAllPayments(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if items == nil {
		items = make([]payment.PaymentResponse, 0)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(items, "Success"))
}

func (h *Handler) getPaymentByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.paymentSvc.GetPaymentByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessPtr(resp, "Success"))
}

func (h *Handler) getPaymentsByBooking(w http.ResponseWriter, r *http.Request) {
	bookingID, err := parsePathInt64(r, "bookingId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	items, err := h.paymentSvc.GetPaymentsByBookingID(r.Context(), bookingID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if items == nil {
		items = make([]payment.PaymentResponse, 0)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(items, "Success"))
}

func (h *Handler) createPayment(w http.ResponseWriter, r *http.Request) {
	var req payment.PaymentRequest
	if err := payment.DecodeJSONUseNumber(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if req.Status != nil && *req.Status == domain.PaymentStatusRefunded {
		httpx.WriteError(w, r, h.log, domain.NewForbiddenException(MsgStaffPaymentRefundBlocked))
		return
	}
	resp, err := h.paymentSvc.CreateStaffCounterPayment(r.Context(), &req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccessPtr(resp, "Created successfully"))
}

func (h *Handler) updatePayment(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req payment.PaymentRequest
	if err := payment.DecodeJSONUseNumber(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	// Fail-closed BEFORE any field validation (matches StaffPortalSecurityTest).
	if req.Status != nil && *req.Status == domain.PaymentStatusRefunded {
		httpx.WriteError(w, r, h.log, domain.NewForbiddenException(MsgStaffPaymentRefundBlocked))
		return
	}
	resp, err := h.paymentSvc.UpdateStaffCounterPayment(r.Context(), id, &req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessPtr(resp, "Updated successfully"))
}

// --- StaffUserController ---

func (h *Handler) getAllUsers(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.SearchCustomers(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if items == nil {
		items = make([]adminops.UserResponse, 0)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(items, "Success"))
}

func (h *Handler) getUserByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.userSvc.GetUserByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if resp.Role != nil && (strings.EqualFold(*resp.Role, "ROLE_ADMIN") || strings.EqualFold(*resp.Role, "ROLE_STAFF")) {
		httpx.WriteError(w, r, h.log, domain.NewForbiddenException("Không có quyền xem thông tin tài khoản quản trị hoặc nhân viên"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var req adminops.UserRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.QuickCreateCustomer(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Created successfully"))
}

// --- Parameter & Auth Helpers ---

func requirePrincipal(w http.ResponseWriter, r *http.Request) *security.AuthPrincipal {
	p := security.PrincipalFromContext(r.Context())
	if p == nil || !p.Active {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return nil
	}
	return p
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

func parseRequiredQRCodeParam(w http.ResponseWriter, r *http.Request) (string, error) {
	q := r.URL.Query()
	if q.Has("qrCode") {
		val := q.Get("qrCode")
		if strings.TrimSpace(val) == "" {
			return "", &httpx.MethodParamValidationError{Errors: []string{"qrCode: must not be blank"}}
		}
		return val, nil
	}

	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type"))), "application/x-www-form-urlencoded") {
		r.Body = http.MaxBytesReader(w, r.Body, maxCheckInFormBodyBytes)
		if err := r.ParseForm(); err != nil {
			return "", &httpx.BadRequestBodyError{Cause: err}
		}
		if r.PostForm.Has("qrCode") {
			val := r.PostForm.Get("qrCode")
			if strings.TrimSpace(val) == "" {
				return "", &httpx.MethodParamValidationError{Errors: []string{"qrCode: must not be blank"}}
			}
			return val, nil
		}
	}

	return "", &httpx.MissingParamError{Param: "qrCode"}
}

func parseRequiredQueryInt64(r *http.Request, name string) (int64, error) {
	q := r.URL.Query()
	if !q.Has(name) || strings.TrimSpace(q.Get(name)) == "" {
		return 0, &httpx.MissingParamError{Param: name}
	}
	val, err := strconv.ParseInt(strings.TrimSpace(q.Get(name)), 10, 64)
	if err != nil || val <= 0 {
		return 0, &httpx.MethodParamValidationError{
			Errors: []string{fmt.Sprintf("%s: must be a valid positive integer", name)},
		}
	}
	return val, nil
}

func parseRequiredQueryMinInt(r *http.Request, name string, minVal int) (int, error) {
	q := r.URL.Query()
	if !q.Has(name) || strings.TrimSpace(q.Get(name)) == "" {
		return 0, &httpx.MissingParamError{Param: name}
	}
	val, err := strconv.Atoi(strings.TrimSpace(q.Get(name)))
	if err != nil || val < minVal {
		return 0, &httpx.MethodParamValidationError{
			Errors: []string{fmt.Sprintf("%s: must be an integer >= %d", name, minVal)},
		}
	}
	return val, nil
}
