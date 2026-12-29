package payment

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/booking"
	"cinema-hub-backend-go/internal/cloudinary"
	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/mail"
)

// RefundServiceOption customizes optional RefundService settings.
type RefundServiceOption func(*RefundService)

// WithRefundNow overrides the wall clock used by RefundService.
func WithRefundNow(nowFn func() time.Time) RefundServiceOption {
	return func(s *RefundService) {
		if nowFn != nil {
			s.now = nowFn
		}
	}
}

// WithRefundCloudinary wires private/authenticated Cloudinary proof upload & 10-minute signed URLs.
func WithRefundCloudinary(cld *cloudinary.Client) RefundServiceOption {
	return func(s *RefundService) {
		s.cloudinary = cld
	}
}

// RefundService implements Admin refund review (approve/reject) and direct payment refunds.
// Strict lock order: refund_requests -> bookings -> payments; emails execute strictly AfterCommit.
type RefundService struct {
	db            *sql.DB
	repo          Repository
	bookingHooks  BookingLifecycleHooks
	mailSvc       *mail.Service
	mailTemplates *mail.TemplateRenderer
	cloudinary    *cloudinary.Client
	log           *slog.Logger
	now           func() time.Time
}

// NewRefundService constructs a RefundService.
func NewRefundService(
	db *sql.DB,
	repo Repository,
	bookingHooks BookingLifecycleHooks,
	mailSvc *mail.Service,
	mailTemplates *mail.TemplateRenderer,
	log *slog.Logger,
	opts ...RefundServiceOption,
) *RefundService {
	if log == nil {
		log = slog.Default()
	}
	s := &RefundService{
		db:            db,
		repo:          repo,
		bookingHooks:  bookingHooks,
		mailSvc:       mailSvc,
		mailTemplates: mailTemplates,
		log:           log,
		now:           time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// GetAllRefundRequests returns refund requests optionally filtered by status, newest first.
func (s *RefundService) GetAllRefundRequests(ctx context.Context, status *domain.RefundRequestStatus) ([]booking.RefundRequestResponse, error) {
	rows, err := s.repo.FindAllRefundRequestsWithDetails(ctx, status)
	if err != nil {
		return nil, err
	}
	out := make([]booking.RefundRequestResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapRefundRequestResponse(r))
	}
	return out, nil
}

// ApproveRefundRequest locks refund_requests -> bookings -> payments, executes full atomic reversal,
// writes audit_logs (REFUND_APPROVED), emits dual notification parity, and queues AfterCommit HTML email.
func (s *RefundService) ApproveRefundRequest(
	ctx context.Context,
	requestID, adminID int64,
	adminNote *string,
) (*booking.RefundRequestResponse, error) {
	var resp *booking.RefundRequestResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		req, err := s.repo.LockRefundRequestByID(txCtx, requestID)
		if err != nil {
			return err
		}
		if req == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy yêu cầu hoàn tiền: %d", requestID))
		}
		if req.Status != domain.RefundRequestStatusPending {
			return domain.NewConflictException(fmt.Sprintf("Yêu cầu hoàn tiền này đã được xử lý trước đó (%s)", req.Status))
		}

		admin, err := s.repo.FindUserByID(txCtx, adminID)
		if err != nil {
			return err
		}
		if admin == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Admin not found: %d", adminID))
		}
		if req.BookingID == nil {
			return domain.NewResourceNotFoundException("Không tìm thấy booking")
		}
		b, err := s.repo.LockBookingByID(txCtx, *req.BookingID)
		if err != nil {
			return err
		}
		if b == nil {
			return domain.NewResourceNotFoundException("Không tìm thấy booking")
		}
		if b.Status == domain.BookingStatusRefunded {
			return domain.NewConflictException("Đơn đặt vé đã được hoàn tiền trước đó")
		}

		var paymentID int64
		if req.PaymentID != nil {
			paymentID = *req.PaymentID
			if pBookingID, pErr := s.repo.FindPaymentBookingID(txCtx, paymentID); pErr != nil {
				return pErr
			} else if pBookingID == nil || *pBookingID != b.ID {
				return domain.NewBusinessException("Giao dịch thanh toán không khớp với đơn đặt vé của yêu cầu hoàn tiền")
			}
		} else {
			foundID, err := s.repo.FindFirstSuccessPaymentIDByBookingID(txCtx, b.ID)
			if err != nil {
				return err
			}
			if foundID == nil {
				return domain.NewBusinessException("Không tìm thấy giao dịch thanh toán thành công")
			}
			paymentID = *foundID
		}

		note := fmt.Sprintf("Admin approved refund request #%d", requestID)
		if adminNote != nil && strings.TrimSpace(*adminNote) != "" {
			note = strings.TrimSpace(*adminNote)
		}

		if err := s.bookingHooks.RefundPaymentTx(txCtx, paymentID, false, note); err != nil {
			return err
		}

		oldJSON := marshalAuditJSON(map[string]any{
			"status":        string(req.Status),
			"bookingStatus": string(b.Status),
		})
		now := s.now()
		if err := s.repo.UpdateRefundRequestDecision(txCtx, req.ID, domain.RefundRequestStatusApproved, note, admin.ID, now); err != nil {
			return err
		}
		newJSON := marshalAuditJSON(map[string]any{
			"status":        string(domain.RefundRequestStatusApproved),
			"bookingStatus": string(domain.BookingStatusRefunded),
			"amount":        req.Amount,
		})
		adminUID := admin.ID
		if err := s.repo.InsertAuditLog(txCtx, AuditLogRecord{
			UserID:     &adminUID,
			Action:     "REFUND_APPROVED",
			EntityName: "refund_requests",
			EntityID:   req.ID,
			OldData:    oldJSON,
			NewData:    newJSON,
			CreatedAt:  now,
		}); err != nil {
			return err
		}

		loaded, err := s.repo.FindRefundRequestByIDWithDetails(txCtx, req.ID)
		if err != nil {
			return err
		}
		if loaded == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy yêu cầu hoàn tiền: %d", requestID))
		}

		if err := s.notifyAndQueueRefundEmail(txCtx, b, *loaded, true, note); err != nil {
			return err
		}

		mapped := mapRefundRequestResponse(*loaded)
		resp = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// RejectRefundRequest transitions a PENDING refund request to REJECTED without mutating the booking/payment,
// writes audit_logs (REFUND_REJECTED), notifies customer, and queues AfterCommit HTML email.
func (s *RefundService) RejectRefundRequest(
	ctx context.Context,
	requestID, adminID int64,
	adminNote *string,
) (*booking.RefundRequestResponse, error) {
	return s.RejectRefundRequestWithCode(ctx, requestID, adminID, adminNote, nil)
}

func (s *RefundService) RejectRefundRequestWithCode(
	ctx context.Context,
	requestID, adminID int64,
	adminNote, reasonCode *string,
) (*booking.RefundRequestResponse, error) {
	var resp *booking.RefundRequestResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		req, err := s.repo.LockRefundRequestByID(txCtx, requestID)
		if err != nil {
			return err
		}
		if req == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy yêu cầu hoàn tiền: %d", requestID))
		}
		if req.Status != domain.RefundRequestStatusPending {
			return domain.NewConflictException(fmt.Sprintf("Yêu cầu hoàn tiền này đã được xử lý trước đó (%s)", req.Status))
		}

		admin, err := s.repo.FindUserByID(txCtx, adminID)
		if err != nil {
			return err
		}
		if admin == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Admin not found: %d", adminID))
		}

		note := "Yêu cầu hoàn tiền không đáp ứng điều kiện chính sách rạp."
		if adminNote != nil && strings.TrimSpace(*adminNote) != "" {
			note = strings.TrimSpace(*adminNote)
		}

		oldJSON := marshalAuditJSON(map[string]any{"status": string(req.Status)})
		now := s.now()
		if err := s.repo.UpdateRefundRequestDecision(txCtx, req.ID, domain.RefundRequestStatusRejected, note, admin.ID, now); err != nil {
			return err
		}
		if reasonCode != nil && strings.TrimSpace(*reasonCode) != "" {
			if err := s.repo.UpdateRefundRejectionCode(txCtx, req.ID, reasonCode, now); err != nil {
				return err
			}
		}
		newJSON := marshalAuditJSON(map[string]any{
			"status":    string(domain.RefundRequestStatusRejected),
			"adminNote": note,
		})
		adminUID := admin.ID
		if err := s.repo.InsertAuditLog(txCtx, AuditLogRecord{
			UserID:     &adminUID,
			Action:     "REFUND_REJECTED",
			EntityName: "refund_requests",
			EntityID:   req.ID,
			OldData:    oldJSON,
			NewData:    newJSON,
			CreatedAt:  now,
		}); err != nil {
			return err
		}

		loaded, err := s.repo.FindRefundRequestByIDWithDetails(txCtx, req.ID)
		if err != nil {
			return err
		}
		if loaded == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy yêu cầu hoàn tiền: %d", requestID))
		}

		var b *BookingRecord
		if loaded.BookingID != nil {
			code := ""
			if loaded.BookingCode != nil {
				code = *loaded.BookingCode
			}
			b = &BookingRecord{ID: *loaded.BookingID, BookingCode: code, UserID: loaded.UserID}
		}
		if err := s.notifyAndQueueRefundEmail(txCtx, b, *loaded, false, note); err != nil {
			return err
		}

		mapped := mapRefundRequestResponse(*loaded)
		resp = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// RefundDirectPaymentByAdmin refunds paymentID directly inside one atomic transaction,
// writing audit_logs (DIRECT_PAYMENT_REFUND) and queuing AfterCommit HTML refund email.
func (s *RefundService) RefundDirectPaymentByAdmin(
	ctx context.Context,
	paymentID, adminID int64,
	reason *string,
) (*PaymentResponse, error) {
	auditMessage := "Admin direct refund"
	if reason != nil && strings.TrimSpace(*reason) != "" {
		auditMessage = strings.TrimSpace(*reason)
	}

	type pendingRefundLocker interface {
		LockPendingRefundRequestIDByBookingID(ctx context.Context, bookingID int64) (*int64, error)
	}

	var resp *PaymentResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		// Enforce global lock order refund_requests -> bookings -> payments BEFORE RefundPaymentTx (prevents AB-BA deadlock, PM-2).
		var lockedPendingReqID *int64
		if locker, ok := s.repo.(pendingRefundLocker); ok {
			if pBookingID, err := s.repo.FindPaymentBookingID(txCtx, paymentID); err != nil {
				return err
			} else if pBookingID != nil {
				lockedPendingReqID, err = locker.LockPendingRefundRequestIDByBookingID(txCtx, *pBookingID)
				if err != nil {
					return err
				}
			}
		}

		if err := s.bookingHooks.RefundPaymentTx(txCtx, paymentID, false, auditMessage); err != nil {
			return err
		}

		var actorID *int64
		if adminID > 0 {
			admin, err := s.repo.FindUserByID(txCtx, adminID)
			if err != nil {
				return err
			}
			if admin != nil {
				id := admin.ID
				actorID = &id
			}
		}

		now := s.now()
		if err := s.repo.InsertAuditLog(txCtx, AuditLogRecord{
			UserID:     actorID,
			Action:     "DIRECT_PAYMENT_REFUND",
			EntityName: "payments",
			EntityID:   paymentID,
			OldData:    marshalAuditJSON(map[string]any{"paymentId": paymentID}),
			NewData:    marshalAuditJSON(map[string]any{"status": "REFUNDED", "reason": auditMessage}),
			CreatedAt:  now,
		}); err != nil {
			return err
		}

		loaded, err := s.repo.FindPaymentByIDWithDetails(txCtx, paymentID)
		if err != nil {
			return err
		}
		if loaded == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Payment not found: %d", paymentID))
		}
		pendingReqID := lockedPendingReqID
		if pendingReqID == nil {
			var findErr error
			pendingReqID, findErr = s.repo.FindPendingRefundRequestIDByBookingID(txCtx, loaded.BookingID)
			if findErr != nil {
				return findErr
			}
		}
		if pendingReqID != nil {
			reviewerID := adminID
			if actorID != nil {
				reviewerID = *actorID
			}
			closeNote := "Đã hoàn tiền trực tiếp từ trang quản lý thanh toán: " + auditMessage
			if err := s.repo.UpdateRefundRequestDecision(txCtx, *pendingReqID, domain.RefundRequestStatusApproved, closeNote, reviewerID, now); err != nil {
				return err
			}
			if err := s.repo.InsertAuditLog(txCtx, AuditLogRecord{
				UserID:     actorID,
				Action:     "REFUND_APPROVED",
				EntityName: "refund_requests",
				EntityID:   *pendingReqID,
				OldData:    marshalAuditJSON(map[string]any{"status": string(domain.RefundRequestStatusPending)}),
				NewData:    marshalAuditJSON(map[string]any{"status": string(domain.RefundRequestStatusApproved), "source": "DIRECT_PAYMENT_REFUND"}),
				CreatedAt:  now,
			}); err != nil {
				return err
			}
		}
		mapped := mapPaymentResponse(*loaded)
		resp = &mapped

		if loaded.UserEmail != nil && strings.TrimSpace(*loaded.UserEmail) != "" {
			bookingCode := ""
			if loaded.BookingCode != nil {
				bookingCode = *loaded.BookingCode
			}
			fullName := ""
			if loaded.UserFullName != nil {
				fullName = *loaded.UserFullName
			}
			amount := loaded.Amount
			if loaded.BookingFinalAmount != nil {
				amount = *loaded.BookingFinalAmount
			}
			amountText := formatVNDWithCommas(amount)
			subject := "[Cinema Hub] Xác nhận hoàn tiền đơn #" + bookingCode
			s.queueRefundEmailAfterCommit(txCtx, *loaded.UserEmail, subject, fullName, bookingCode, amountText, auditMessage, true)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *RefundService) notifyAndQueueRefundEmail(
	ctx context.Context,
	b *BookingRecord,
	req booking.RefundRequestRecord,
	approved bool,
	note string,
) error {
	if req.UserID == nil && (b == nil || b.UserID == nil) {
		return nil
	}
	customerID := int64(0)
	if req.UserID != nil {
		customerID = *req.UserID
	} else if b != nil && b.UserID != nil {
		customerID = *b.UserID
	}
	code := ""
	bookingID := int64(0)
	if b != nil {
		code = b.BookingCode
		bookingID = b.ID
	}
	if code == "" && req.BookingCode != nil {
		code = *req.BookingCode
	}
	if bookingID == 0 && req.BookingID != nil {
		bookingID = *req.BookingID
	}
	amountText := formatVNDWithCommas(req.Amount)

	var title, message, subject, detail string
	if approved {
		title = "Yêu cầu hoàn tiền đã được duyệt #" + code
		message = fmt.Sprintf("Đơn #%s (%s) đã được Admin duyệt hoàn tiền. %s", code, amountText, note)
		subject = "[Cinema Hub] Xác nhận duyệt hoàn tiền đơn #" + code
		detail = "Yêu cầu hoàn tiền đã được Quản trị viên phê duyệt. Ghi chú: " + note
	} else {
		title = "Yêu cầu hoàn tiền bị từ chối #" + code
		message = fmt.Sprintf("Yêu cầu hoàn tiền cho đơn #%s không được duyệt. Lý do: %s", code, note)
		subject = "[Cinema Hub] Kết quả yêu cầu hoàn tiền đơn #" + code
		detail = "Yêu cầu hoàn tiền đã bị từ chối. Lý do: " + note
	}

	if s.bookingHooks != nil && customerID > 0 {
		s.bookingHooks.CreateNotificationSafe(
			ctx,
			customerID,
			title,
			message,
			domain.NotificationTypeBooking,
			map[string]any{"bookingId": bookingID, "bookingCode": code, "refundRequestId": req.ID},
		)
	}

	toEmail := ""
	if req.UserEmail != nil {
		toEmail = *req.UserEmail
	}
	fullName := ""
	if req.UserFullName != nil {
		fullName = *req.UserFullName
	}
	s.queueRefundEmailAfterCommit(ctx, toEmail, subject, fullName, code, amountText, detail, approved)
	return nil
}

func (s *RefundService) queueRefundEmailAfterCommit(
	ctx context.Context,
	toEmail, subject, fullName, bookingCode, amountText, detailText string,
	approved bool,
) {
	if s.mailSvc == nil || strings.TrimSpace(toEmail) == "" {
		return
	}
	task := func() {
		if s.mailTemplates != nil {
			var htmlBody string
			if approved {
				htmlBody = s.mailTemplates.RenderRefundConfirmation(fullName, bookingCode, amountText, detailText)
			} else {
				htmlBody = s.mailTemplates.RenderRefundRejection(fullName, bookingCode, amountText, detailText)
			}
			if err := s.mailSvc.SendHTMLEmail(toEmail, subject, htmlBody, detailText); err != nil {
				s.log.Warn("Failed to enqueue refund outcome HTML email", "booking_code", bookingCode, "error", err)
			}
			return
		}
		if err := s.mailSvc.SendEmail(toEmail, subject, detailText); err != nil {
			s.log.Warn("Failed to enqueue refund outcome email", "booking_code", bookingCode, "error", err)
		}
	}
	if !database.AfterCommit(ctx, task) {
		s.log.Warn("Skipped refund email outside active transaction", "booking_code", bookingCode)
	}
}

func marshalAuditJSON(data map[string]any) *string {
	raw, err := json.Marshal(data)
	if err != nil {
		return nil
	}
	s := string(raw)
	return &s
}

// UploadRefundProof uploads a private (authenticated) refund transfer receipt to Cloudinary
// and stores only public_id + format + uploaded_at in refund_requests.
func (s *RefundService) UploadRefundProof(ctx context.Context, requestID int64, filename string, data []byte, adminID ...int64) (*booking.RefundRequestResponse, error) {
	if s.cloudinary == nil || !s.cloudinary.IsConfigured() {
		return nil, cloudinary.ErrNotConfigured
	}
	existing, err := s.repo.FindRefundRequestByIDWithDetails(ctx, requestID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy yêu cầu hoàn tiền: %d", requestID))
	}
	if existing.Status == domain.RefundRequestStatusRejected {
		return nil, domain.NewBusinessException("Không thể tải ảnh chứng từ cho yêu cầu hoàn tiền đã bị từ chối")
	}

	upRes, err := s.cloudinary.UploadAuthenticatedImage(ctx, cloudinary.UploadRequest{
		Folder:   "refund-proofs",
		Filename: filename,
		Data:     data,
	})
	if err != nil {
		return nil, domain.NewBusinessException(err.Error())
	}

	now := s.now()
	var actorID *int64
	if len(adminID) > 0 && adminID[0] > 0 {
		id := adminID[0]
		actorID = &id
	}
	if err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		// Re-lock and verify request was neither rejected nor resubmitted with new bank details during upload (PM-8).
		locked, err := s.repo.LockRefundRequestByID(txCtx, requestID)
		if err != nil {
			return err
		}
		if locked == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy yêu cầu hoàn tiền: %d", requestID))
		}
		if locked.Status == domain.RefundRequestStatusRejected {
			return domain.NewConflictException("Yêu cầu hoàn tiền đã bị từ chối trong khi tải ảnh chứng từ")
		}
		if !sameOptionalStr(locked.BankBIN, existing.BankBIN) || !sameOptionalStr(locked.BankAccountNo, existing.BankAccountNo) {
			return domain.NewConflictException("Thông tin ngân hàng đã thay đổi trong khi tải ảnh chứng từ, vui lòng thử lại")
		}
		if err := s.repo.UpdateRefundProof(txCtx, requestID, upRes.PublicID, upRes.Format, now); err != nil {
			return err
		}
		return s.repo.InsertAuditLog(txCtx, AuditLogRecord{
			UserID:     actorID,
			Action:     "REFUND_PROOF_UPLOADED",
			EntityName: "refund_requests",
			EntityID:   requestID,
			OldData:    marshalAuditJSON(map[string]any{"status": string(locked.Status)}),
			NewData:    marshalAuditJSON(map[string]any{"format": upRes.Format, "uploaded": true}),
			CreatedAt:  now,
		})
	}); err != nil {
		return nil, err
	}

	loaded, err := s.repo.FindRefundRequestByIDWithDetails(ctx, requestID)
	if err != nil {
		return nil, err
	}
	if loaded == nil {
		return nil, domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy yêu cầu hoàn tiền: %d", requestID))
	}
	mapped := mapRefundRequestResponse(*loaded)
	return &mapped, nil
}

// GetRefundProofURL validates ownership (USER owner or ADMIN; STAFF blocked at router) and mints
// a fresh 10-minute expiring Cloudinary signed download URL for the transfer proof.
func (s *RefundService) GetRefundProofURL(ctx context.Context, requestID, viewerUserID int64, isAdmin bool) (*RefundProofURLResponse, error) {
	if s.cloudinary == nil || !s.cloudinary.IsConfigured() {
		return nil, cloudinary.ErrNotConfigured
	}
	rec, err := s.repo.FindRefundRequestByIDWithDetails(ctx, requestID)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy yêu cầu hoàn tiền: %d", requestID))
	}
	if !isAdmin && (rec.UserID == nil || *rec.UserID != viewerUserID) {
		return nil, domain.NewForbiddenException("Bạn không có quyền xem chứng từ hoàn tiền này")
	}
	if rec.ProofPublicID == nil || strings.TrimSpace(*rec.ProofPublicID) == "" {
		return nil, domain.NewResourceNotFoundException("Yêu cầu hoàn tiền này chưa có ảnh chứng từ")
	}
	format := ""
	if rec.ProofFormat != nil {
		format = *rec.ProofFormat
	}
	signedURL, expiresAt, err := s.cloudinary.GeneratePrivateDownloadURL(*rec.ProofPublicID, format, cloudinary.SignedURLTTL)
	if err != nil {
		return nil, err
	}
	return &RefundProofURLResponse{
		URL:              signedURL,
		ExpiresAt:        httpx.FormatTimestamp(expiresAt),
		ExpiresInSeconds: int(cloudinary.SignedURLTTL / time.Second),
	}, nil
}

func sameOptionalStr(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return strings.TrimSpace(*a) == strings.TrimSpace(*b)
}

func mapRefundRequestResponse(r booking.RefundRequestRecord) booking.RefundRequestResponse {
	hasProof := r.ProofPublicID != nil && strings.TrimSpace(*r.ProofPublicID) != ""
	return booking.RefundRequestResponse{
		ID:                  r.ID,
		BookingID:           r.BookingID,
		BookingCode:         r.BookingCode,
		MovieTitle:          r.MovieTitle,
		ShowtimeStartTime:   formatTimePtr(r.ShowtimeStartTime),
		UserID:              r.UserID,
		UserFullName:        r.UserFullName,
		UserEmail:           r.UserEmail,
		PaymentID:           r.PaymentID,
		Amount:              r.Amount,
		Reason:              r.Reason,
		Status:              r.Status,
		AdminNote:           r.AdminNote,
		ReviewedByID:        r.ReviewedByID,
		ReviewedByName:      r.ReviewedByName,
		ReviewedAt:          formatTimePtr(r.ReviewedAt),
		CreatedAt:           httpx.FormatTimestamp(r.CreatedAt),
		BankBIN:             r.BankBIN,
		BankName:            r.BankName,
		BankShortName:       r.BankShortName,
		BankLogoURL:         r.BankLogoURL,
		BankAccountNo:       r.BankAccountNo,
		BankAccountName:     r.BankAccountName,
		HasProof:            hasProof,
		ProofUploadedAt:     formatTimePtr(r.ProofUploadedAt),
		RejectionReasonCode: r.RejectionReasonCode,
		UpdatedAt:           formatTimePtr(r.UpdatedAt),
	}
}
