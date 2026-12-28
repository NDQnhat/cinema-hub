package payment

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"cinema-hub-backend-go/internal/cloudinary"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/security"

	"github.com/go-chi/chi/v5"
)

// Handler registers all 26 Wave 5A HTTP endpoints across:
//   - PaymentController (8 endpoints: 6 USER, 2 public webhooks)
//   - LoyaltyController (4 endpoints: 3 authenticated, 1 USER)
//   - AdminPaymentController (7 endpoints: ADMIN only)
//   - AdminRefundController (3 endpoints: ADMIN only)
//   - AdminLoyaltyController (4 endpoints: ADMIN only)
type Handler struct {
	paymentSvc *PaymentService
	refundSvc  *RefundService
	loyaltySvc *LoyaltyService
	banks      *BankDirectory
	log        *slog.Logger
}

// NewHandler creates a Wave 5A HTTP handler.
func NewHandler(
	paymentSvc *PaymentService,
	refundSvc *RefundService,
	loyaltySvc *LoyaltyService,
	log *slog.Logger,
) *Handler {
	if log == nil {
		log = slog.Default()
	}
	return &Handler{
		paymentSvc: paymentSvc,
		refundSvc:  refundSvc,
		loyaltySvc: loyaltySvc,
		banks:      NewBankDirectory(log),
		log:        log,
	}
}

// RegisterRoutes mounts all 26 Wave 5A routes flat under /api/v1 with fail-closed RBAC.
func (h *Handler) RegisterRoutes(r chi.Router) {
	// PaymentController (8 endpoints)
	r.With(security.RequireRole("USER")).Post("/payments/initiate", h.initiatePayment)
	r.With(security.RequireRole("USER")).Post("/payments/sepay/create", h.createSePayQr)
	r.With(security.RequireRole("USER")).Post("/payments/payos/create", h.createPayOSPayment)
	r.With(security.RequireRole("USER")).Get("/payments/sepay/check-status/{orderCode}", h.checkSePayStatus)
	r.With(security.RequireRole("USER")).Get("/payments/payos/check-status/{orderCode}", h.checkPayOSStatus)
	r.With(security.RequireRole("USER")).Post("/payments/confirm-free/{bookingId}", h.confirmFreeBooking)
	r.With(security.RequireRole("USER")).Post("/payments/mock-success/{bookingId}", h.mockPaymentSuccess)
	r.Post("/payments/webhook", h.handleLegacyWebhook)
	r.Post("/payments/payos/webhook", h.handlePayOSWebhook)

	// LoyaltyController (4 endpoints)
	r.With(security.RequireAuth).Get("/loyalty/me", h.getMyLoyaltyProfile)
	r.With(security.RequireAuth).Get("/loyalty/history", h.getMyPointHistory)
	r.With(security.RequireAuth).Get("/loyalty/tiers", h.getLoyaltyTiers)
	r.With(security.RequireRole("USER")).Post("/loyalty/redeem/{bookingId}", h.redeemPoints)

	// AdminPaymentController (7 endpoints, ADMIN only)
	r.With(security.RequireRole("ADMIN")).Get("/admin/payments", h.adminGetAllPayments)
	r.With(security.RequireRole("ADMIN")).Get("/admin/payments/{id}", h.adminGetPaymentByID)
	r.With(security.RequireRole("ADMIN")).Get("/admin/payments/booking/{bookingId}", h.adminGetPaymentsByBooking)
	r.With(security.RequireRole("ADMIN")).Post("/admin/payments", h.adminCreatePayment)
	r.With(security.RequireRole("ADMIN")).Put("/admin/payments/{id}", h.adminUpdatePayment)
	r.With(security.RequireRole("ADMIN")).Post("/admin/payments/{id}/refund", h.adminRefundPayment)
	r.With(security.RequireRole("ADMIN")).Delete("/admin/payments/{id}", h.adminDeletePayment)

	// AdminRefundController (3 endpoints + proof upload, ADMIN only)
	r.With(security.RequireRole("ADMIN")).Get("/admin/refunds", h.adminGetRefundRequests)
	r.With(security.RequireRole("ADMIN")).Post("/admin/refunds/{id}/approve", h.adminApproveRefund)
	r.With(security.RequireRole("ADMIN")).Post("/admin/refunds/{id}/reject", h.adminRejectRefund)
	r.With(security.RequireRole("ADMIN")).Post("/admin/refunds/{id}/proof", h.adminUploadRefundProof)

	// Enhanced refund & staff POS extensions
	r.Get("/banks", h.listBanks)
	r.With(security.RequireAnyRole("USER", "ADMIN")).Get("/refunds/{id}/proof-url", h.getRefundProofURL)
	r.With(security.RequireAnyRole("STAFF", "ADMIN")).Post("/staff/payments/sepay/create", h.staffCreateSePayQr)
	r.With(security.RequireAnyRole("STAFF", "ADMIN")).Get("/staff/payments/sepay/check-status/{orderCode}", h.staffCheckSePayStatus)

	// AdminLoyaltyController (4 endpoints, ADMIN only)
	r.With(security.RequireRole("ADMIN")).Get("/admin/loyalty/config", h.adminGetLoyaltyConfig)
	r.With(security.RequireRole("ADMIN")).Put("/admin/loyalty/config", h.adminUpdateLoyaltyConfig)
	r.With(security.RequireRole("ADMIN")).Get("/admin/loyalty/members", h.adminGetLoyaltyMembers)
	r.With(security.RequireRole("ADMIN")).Post("/admin/loyalty/members/{userId}/adjust", h.adminAdjustPoints)
}

// --- PaymentController ---

func (h *Handler) initiatePayment(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}
	bookingID, err := parseRequiredQueryInt64(r, "bookingId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	q := r.URL.Query()
	checkoutURL, err := h.paymentSvc.InitiatePayOSPayment(r.Context(), bookingID, p.ID, q.Get("returnUrl"), q.Get("cancelUrl"))
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(checkoutURL, "URL thanh toán"))
}

func (h *Handler) createSePayQr(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}
	bookingID, err := parseRequiredQueryInt64(r, "bookingId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.paymentSvc.CreateSePayQrPayment(r.Context(), bookingID, p.ID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "SePay QR created"))
}

func (h *Handler) createPayOSPayment(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}
	bookingID, err := parseRequiredQueryInt64(r, "bookingId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	q := r.URL.Query()
	checkoutURL, err := h.paymentSvc.InitiatePayOSPayment(r.Context(), bookingID, p.ID, q.Get("returnUrl"), q.Get("cancelUrl"))
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(checkoutURL, "payOS payment link created"))
}

func (h *Handler) checkSePayStatus(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}
	orderCode := chi.URLParam(r, "orderCode")
	if strings.TrimSpace(orderCode) == "" {
		httpx.WriteError(w, r, h.log, &httpx.MethodParamValidationError{Errors: []string{"orderCode: must not be blank"}})
		return
	}
	status, err := h.paymentSvc.CheckSePayPaymentStatus(r.Context(), orderCode, p.ID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(status, "SePay payment status"))
}

func (h *Handler) checkPayOSStatus(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}
	orderCode, err := parsePathInt64(r, "orderCode")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	status, err := h.paymentSvc.CheckPayOSPaymentStatus(r.Context(), orderCode, p.ID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(status, "payOS payment status"))
}

func (h *Handler) confirmFreeBooking(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}
	bookingID, err := parsePathInt64(r, "bookingId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.paymentSvc.ConfirmFreeBooking(r.Context(), bookingID, p.ID); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Xác nhận đơn 0đ thành công"))
}

func (h *Handler) mockPaymentSuccess(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}
	bookingID, err := parsePathInt64(r, "bookingId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	// Exact parity with PaymentController.java:104-107: 404 with success:true and no data.
	if !h.paymentSvc.MockEnabled() {
		httpx.WriteJSON(w, http.StatusNotFound, httpx.NewSuccessNoData("Endpoint not available"))
		return
	}
	if err := h.paymentSvc.MockPaymentSuccess(r.Context(), bookingID, p.ID); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Payment marked as SUCCESS"))
}

func (h *Handler) handleLegacyWebhook(w http.ResponseWriter, r *http.Request) {
	var payload map[string]string
	if err := httpx.DecodeJSONWithWriter(w, r, &payload); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.paymentSvc.HandleLegacyWebhook(r.Context(), payload); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Webhook processed"))
}

func (h *Handler) handlePayOSWebhook(w http.ResponseWriter, r *http.Request) {
	var payload map[string]any
	if err := DecodeJSONUseNumber(w, r, &payload); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.paymentSvc.HandlePayOSWebhook(r.Context(), payload); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("payOS webhook processed"))
}

// --- LoyaltyController ---

func (h *Handler) getMyLoyaltyProfile(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}
	resp, err := h.loyaltySvc.GetMyProfile(r.Context(), p.ID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Success"))
}

func (h *Handler) getMyPointHistory(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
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
	logs, err := h.loyaltySvc.GetMyHistory(r.Context(), p.ID, page, size)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(logs, "Success"))
}

func (h *Handler) getLoyaltyTiers(w http.ResponseWriter, r *http.Request) {
	resp, err := h.loyaltySvc.GetConfig(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Success"))
}

func (h *Handler) redeemPoints(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}
	bookingID, err := parsePathInt64(r, "bookingId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req LoyaltyRedeemRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.loyaltySvc.RedeemPointsForBooking(r.Context(), bookingID, p.ID, *req.Points)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Áp dụng đổi điểm thành công"))
}

// --- AdminPaymentController ---

func (h *Handler) adminGetAllPayments(w http.ResponseWriter, r *http.Request) {
	rows, err := h.paymentSvc.GetAllPayments(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(rows, "Success"))
}

func (h *Handler) adminGetPaymentByID(w http.ResponseWriter, r *http.Request) {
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
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Success"))
}

func (h *Handler) adminGetPaymentsByBooking(w http.ResponseWriter, r *http.Request) {
	bookingID, err := parsePathInt64(r, "bookingId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	rows, err := h.paymentSvc.GetPaymentsByBookingID(r.Context(), bookingID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(rows, "Success"))
}

func (h *Handler) adminCreatePayment(w http.ResponseWriter, r *http.Request) {
	var req PaymentRequest
	if err := DecodeJSONUseNumber(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.paymentSvc.CreatePayment(r.Context(), &req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(*resp, "Created successfully"))
}

func (h *Handler) adminUpdatePayment(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req PaymentRequest
	if err := DecodeJSONUseNumber(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.paymentSvc.UpdatePayment(r.Context(), id, &req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Updated successfully"))
}

func (h *Handler) adminRefundPayment(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req RefundReviewRequest
	if err := DecodeOptionalJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.refundSvc.RefundDirectPaymentByAdmin(r.Context(), id, p.ID, req.AdminNote)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Refunded successfully"))
}

func (h *Handler) adminDeletePayment(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.paymentSvc.DeletePayment(r.Context(), id); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Deleted successfully"))
}

// --- AdminRefundController ---

func (h *Handler) adminGetRefundRequests(w http.ResponseWriter, r *http.Request) {
	var statusFilter *domain.RefundRequestStatus
	if raw := strings.TrimSpace(r.URL.Query().Get("status")); raw != "" {
		parsed, err := domain.ParseRefundRequestStatus(raw)
		if err != nil {
			httpx.WriteError(w, r, h.log, &httpx.MethodParamValidationError{
				Errors: []string{"status: invalid RefundRequestStatus value"},
			})
			return
		}
		statusFilter = &parsed
	}
	rows, err := h.refundSvc.GetAllRefundRequests(r.Context(), statusFilter)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(rows, "Lấy danh sách yêu cầu hoàn tiền thành công"))
}

func (h *Handler) adminApproveRefund(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req RefundReviewRequest
	if err := DecodeOptionalJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.refundSvc.ApproveRefundRequest(r.Context(), id, p.ID, req.AdminNote)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Đã duyệt hoàn tiền thành công"))
}

func (h *Handler) adminRejectRefund(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req RefundReviewRequest
	if err := DecodeOptionalJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.refundSvc.RejectRefundRequestWithCode(r.Context(), id, p.ID, req.AdminNote, req.RejectionReasonCode)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Đã từ chối yêu cầu hoàn tiền"))
}

func (h *Handler) adminUploadRefundProof(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, cloudinary.MaxImageBytes+(1<<20))
	if err := r.ParseMultipartForm(cloudinary.MaxImageBytes + (1 << 20)); err != nil {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException("Yêu cầu upload phải là multipart/form-data và tối đa 5 MB"))
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()
	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException("Vui lòng chọn ảnh chứng từ (trường 'file')"))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, cloudinary.MaxImageBytes+1))
	if err != nil {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException("Không thể đọc dữ liệu ảnh chứng từ"))
		return
	}
	if _, _, err := cloudinary.DetectAndValidateImage(data); err != nil {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException(err.Error()))
		return
	}
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}
	resp, err := h.refundSvc.UploadRefundProof(r.Context(), id, header.Filename, data, p.ID)
	if err != nil {
		if errors.Is(err, cloudinary.ErrNotConfigured) {
			msg := "Cloudinary chưa được cấu hình (thiếu CLOUDINARY_CLOUD_NAME / API_KEY / API_SECRET)"
			code := "CLOUDINARY_NOT_CONFIGURED"
			httpx.WriteJSON(w, http.StatusServiceUnavailable, httpx.ErrorResponse{
				Success:   false,
				Message:   &msg,
				Code:      &code,
				Timestamp: httpx.NowTimestamp(),
			})
			return
		}
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Đã tải ảnh chứng từ hoàn tiền (bảo mật) thành công"))
}

func (h *Handler) getRefundProofURL(w http.ResponseWriter, r *http.Request) {
	p := requirePrincipal(w, r)
	if p == nil {
		return
	}
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.refundSvc.GetRefundProofURL(r.Context(), id, p.ID, p.HasRole("ADMIN"))
	if err != nil {
		if errors.Is(err, cloudinary.ErrNotConfigured) {
			msg := "Cloudinary chưa được cấu hình (thiếu CLOUDINARY_CLOUD_NAME / API_KEY / API_SECRET)"
			code := "CLOUDINARY_NOT_CONFIGURED"
			httpx.WriteJSON(w, http.StatusServiceUnavailable, httpx.ErrorResponse{
				Success:   false,
				Message:   &msg,
				Code:      &code,
				Timestamp: httpx.NowTimestamp(),
			})
			return
		}
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Đã cấp liên kết chứng từ có hiệu lực 10 phút"))
}

func (h *Handler) listBanks(w http.ResponseWriter, r *http.Request) {
	banks := h.banks.ListBanks(r.Context())
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(banks, "Success"))
}

func (h *Handler) staffCreateSePayQr(w http.ResponseWriter, r *http.Request) {
	bookingID, err := parseRequiredQueryInt64(r, "bookingId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.paymentSvc.CreateSePayQrPaymentForStaff(r.Context(), bookingID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "SePay QR created"))
}

func (h *Handler) staffCheckSePayStatus(w http.ResponseWriter, r *http.Request) {
	orderCode := chi.URLParam(r, "orderCode")
	if strings.TrimSpace(orderCode) == "" {
		httpx.WriteError(w, r, h.log, &httpx.MethodParamValidationError{Errors: []string{"orderCode: must not be blank"}})
		return
	}
	status, err := h.paymentSvc.CheckSePayPaymentStatusForStaff(r.Context(), orderCode)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(status, "SePay payment status"))
}

// --- AdminLoyaltyController ---

func (h *Handler) adminGetLoyaltyConfig(w http.ResponseWriter, r *http.Request) {
	resp, err := h.loyaltySvc.GetConfig(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Success"))
}

func (h *Handler) adminUpdateLoyaltyConfig(w http.ResponseWriter, r *http.Request) {
	var req LoyaltyConfigRequest
	if err := DecodeJSONUseNumber(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.loyaltySvc.UpdateConfig(r.Context(), &req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Cập nhật cấu hình thành viên thành công"))
}

func (h *Handler) adminGetLoyaltyMembers(w http.ResponseWriter, r *http.Request) {
	rows, err := h.loyaltySvc.GetAllMembersAdmin(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(rows, "Success"))
}

func (h *Handler) adminAdjustPoints(w http.ResponseWriter, r *http.Request) {
	userID, err := parsePathInt64(r, "userId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req AdminPointAdjustRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.loyaltySvc.AdminAdjustPoints(r.Context(), userID, *req.Delta, req.Reason)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Điều chỉnh điểm thành viên thành công"))
}

// --- Parameter helpers ---

func requirePrincipal(w http.ResponseWriter, r *http.Request) *security.AuthPrincipal {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return nil
	}
	return p
}

func parsePathInt64(r *http.Request, name string) (int64, error) {
	raw := strings.TrimSpace(chi.URLParam(r, name))
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v <= 0 {
		return 0, &httpx.MethodParamValidationError{
			Errors: []string{name + ": must be a positive integer"},
		}
	}
	return v, nil
}

func parseRequiredQueryInt64(r *http.Request, name string) (int64, error) {
	if !r.URL.Query().Has(name) {
		return 0, &httpx.MissingParamError{Param: name}
	}
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return 0, &httpx.MissingParamError{Param: name}
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v <= 0 {
		return 0, &httpx.MethodParamValidationError{
			Errors: []string{name + ": must be a positive integer"},
		}
	}
	return v, nil
}

func parseOptionalQueryInt(r *http.Request, name string, defaultVal int) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return defaultVal, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, &httpx.MethodParamValidationError{
			Errors: []string{name + ": must be an integer"},
		}
	}
	return v, nil
}
