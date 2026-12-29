package payment

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

const (
	sePayPollThrottle    = 5 * time.Second
	payOSOrderCodeBase   = int64(100_000)
	maxOrderCodeAttempts = 10
	payOSTxPrefix        = "PAYOS_"
	sePayTxPrefix        = "SEPAY_"
	mockTxPrefix         = "MOCK_"
	movPrefix            = "MOV_"
)

// BookingLifecycleHooks abstracts the exported transactional booking hooks in internal/booking.
type BookingLifecycleHooks interface {
	FinalizeSuccessfulBookingTx(ctx context.Context, bookingID int64) error
	FinalizeFailedBookingTx(ctx context.Context, bookingID int64) error
	RefundPaymentTx(ctx context.Context, paymentID int64, enforceShowtimeWindow bool, auditMessage string) error
	CreateNotificationSafe(ctx context.Context, userID int64, title, message string, notifType domain.NotificationType, metadata map[string]any)
}

// PaymentServiceOption customizes optional PaymentService settings (primarily for testing).
type PaymentServiceOption func(*PaymentService)

// WithPaymentNow overrides the wall clock used by PaymentService.
func WithPaymentNow(nowFn func() time.Time) PaymentServiceOption {
	return func(s *PaymentService) {
		if nowFn != nil {
			s.now = nowFn
		}
	}
}

// PaymentService implements PaymentServiceImpl.java with strict global lock order
// (bookings -> payments), 2-phase external HTTP calls (no DB locks held during network I/O),
// constant-time HMAC verification, and zero-float VND arithmetic.
type PaymentService struct {
	db                 *sql.DB
	repo               Repository
	bookingHooks       BookingLifecycleHooks
	payOSClient        *PayOSClient
	sePayClient        *SePayClient
	webhookSecret      string
	payOSDefaultReturn string
	payOSDefaultCancel string
	mockPaymentEnabled bool
	log                *slog.Logger
	now                func() time.Time
}

// NewPaymentService constructs a PaymentService wired to config and booking lifecycle hooks.
func NewPaymentService(
	db *sql.DB,
	repo Repository,
	bookingHooks BookingLifecycleHooks,
	payOSClient *PayOSClient,
	sePayClient *SePayClient,
	cfg *config.Config,
	log *slog.Logger,
	opts ...PaymentServiceOption,
) *PaymentService {
	if log == nil {
		log = slog.Default()
	}
	s := &PaymentService{
		db:                 db,
		repo:               repo,
		bookingHooks:       bookingHooks,
		payOSClient:        payOSClient,
		sePayClient:        sePayClient,
		payOSDefaultReturn: "http://localhost:5173/payment/result",
		payOSDefaultCancel: "http://localhost:5173/payment/result",
		log:                log,
		now:                time.Now,
	}
	if cfg != nil {
		s.webhookSecret = cfg.PaymentWebhookSecret
		if strings.TrimSpace(cfg.PayOSReturnURL) != "" {
			s.payOSDefaultReturn = cfg.PayOSReturnURL
		}
		if strings.TrimSpace(cfg.PayOSCancelURL) != "" {
			s.payOSDefaultCancel = cfg.PayOSCancelURL
		}
		s.mockPaymentEnabled = cfg.PaymentMockEnabled
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// MockEnabled reports whether PAYMENT_MOCK_ENABLED is active.
func (s *PaymentService) MockEnabled() bool {
	return s != nil && s.mockPaymentEnabled
}

// InitiatePayOSPayment executes a 2-phase PayOS payment link initiation:
// Phase 1 validates/snapshots/reuses under booking lock -> external HTTP outside DB tx ->
// Phase 2 re-locks booking, verifies amount unchanged (409), and upserts PAYOS_{orderCode}.
func (s *PaymentService) InitiatePayOSPayment(
	ctx context.Context,
	bookingID, userID int64,
	returnURL, cancelURL string,
) (string, error) {
	if s.payOSClient == nil {
		return "", domain.NewBusinessException("payOS is not configured")
	}
	type initSnapshot struct {
		reusedURL  string
		orderCode  int64
		txCode     string
		amount     int64
		buyerName  string
		buyerEmail string
		buyerPhone string
		returnURL  string
		cancelURL  string
	}

	var snap initSnapshot
	if err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		b, err := s.lockBookingForOwnedPaymentTx(txCtx, bookingID, userID)
		if err != nil {
			return err
		}
		if b.Status != domain.BookingStatusConfirmed && b.Status != domain.BookingStatusPending {
			return domain.NewBusinessException("Invalid booking status for payment")
		}

		baseOrderCode := b.ID
		baseTxCode := buildPayOSTxCode(baseOrderCode)
		existing, err := s.repo.FindPaymentByTxCode(txCtx, baseTxCode)
		if err != nil {
			return err
		}

		// Verify existing.BookingID == b.ID to prevent cross-booking checkout URL hijacking on orderCode collision (PM-1).
		sameAmountPending := existing != nil &&
			existing.BookingID == b.ID &&
			existing.Status == domain.PaymentStatusPending &&
			existing.Amount == b.FinalAmount
		if sameAmountPending {
			if reused := extractPayOSCheckoutURL(existing.RawResponse); reused != "" {
				snap.reusedURL = reused
				return nil
			}
		}

		orderCode := baseOrderCode
		if existing != nil && !sameAmountPending {
			orderCode, err = s.allocateUniquePayOSOrderCode(txCtx, b.ID)
			if err != nil {
				return err
			}
		}

		safeReturn, err := s.validateRedirectURL(returnURL, s.payOSDefaultReturn)
		if err != nil {
			return err
		}
		safeCancel, err := s.validateRedirectURL(cancelURL, s.payOSDefaultCancel)
		if err != nil {
			return err
		}

		snap.orderCode = orderCode
		snap.txCode = buildPayOSTxCode(orderCode)
		snap.amount = b.FinalAmount
		snap.returnURL = appendBookingID(safeReturn, b.ID)
		snap.cancelURL = appendBookingID(safeCancel, b.ID)

		if b.UserID != nil {
			user, err := s.repo.FindUserByID(txCtx, *b.UserID)
			if err != nil {
				return err
			}
			if user != nil {
				snap.buyerName = user.FullName
				snap.buyerEmail = user.Email
				if user.Phone != nil {
					snap.buyerPhone = *user.Phone
				}
			}
		}
		return nil
	}); err != nil {
		return "", err
	}

	if snap.reusedURL != "" {
		return snap.reusedURL, nil
	}

	link, err := s.payOSClient.CreatePaymentLink(ctx, CreatePayOSLinkParams{
		OrderCode:   snap.orderCode,
		Amount:      snap.amount,
		Description: fmt.Sprintf("CH%d", bookingID),
		BuyerName:   snap.buyerName,
		BuyerEmail:  snap.buyerEmail,
		BuyerPhone:  snap.buyerPhone,
		ReturnURL:   snap.returnURL,
		CancelURL:   snap.cancelURL,
	})
	if err != nil {
		return "", err
	}

	rawJSON, err := json.Marshal(map[string]any{"payOsPaymentLink": link})
	if err != nil {
		return "", domain.NewBusinessException("Cannot serialize payment response")
	}
	rawStr := string(rawJSON)

	if err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		b, err := s.lockBookingForOwnedPaymentTx(txCtx, bookingID, userID)
		if err != nil {
			return err
		}
		if b.Status != domain.BookingStatusConfirmed && b.Status != domain.BookingStatusPending {
			return domain.NewBusinessException("Invalid booking status for payment")
		}
		if b.FinalAmount != snap.amount {
			return domain.NewConflictException("Booking amount changed while creating payment link, please retry")
		}

		now := s.now()
		existing, err := s.repo.LockPaymentByTxCode(txCtx, snap.txCode)
		if err != nil {
			return err
		}
		if existing != nil {
			if existing.BookingID != b.ID {
				return domain.NewConflictException("Payment order code collision, please retry")
			}
			if existing.Status == domain.PaymentStatusSuccess || existing.Status == domain.PaymentStatusRefunded {
				return domain.NewConflictException("Payment has already been finalized")
			}
			existing.Provider = domain.PaymentProviderVNPay
			existing.TransactionCode = strPtr(snap.txCode)
			existing.Amount = b.FinalAmount
			existing.Status = domain.PaymentStatusPending
			existing.PaidAt = nil
			existing.RawResponse = &rawStr
			existing.UpdatedAt = &now
			return s.repo.UpdatePayment(txCtx, existing)
		}

		_, err = s.repo.InsertPayment(txCtx, &PaymentRecord{
			BookingID:       b.ID,
			Provider:        domain.PaymentProviderVNPay,
			TransactionCode: strPtr(snap.txCode),
			Amount:          b.FinalAmount,
			Status:          domain.PaymentStatusPending,
			PaidAt:          nil,
			RawResponse:     &rawStr,
			CreatedAt:       &now,
			UpdatedAt:       &now,
		})
		return err
	}); err != nil {
		return "", err
	}

	return link.CheckoutURL, nil
}

// HandleLegacyWebhook verifies HMAC-SHA512 signature (fail-closed) and applies the payment result.
func (s *PaymentService) HandleLegacyWebhook(ctx context.Context, payload map[string]string) error {
	if err := s.verifyLegacyWebhookSignature(payload); err != nil {
		return err
	}
	txCode := strings.TrimSpace(payload["transactionCode"])
	vnpResponseCode := strings.TrimSpace(payload["vnp_ResponseCode"])
	if txCode == "" {
		return domain.NewBusinessException("transactionCode is required")
	}
	if vnpResponseCode == "" {
		return domain.NewBusinessException("vnp_ResponseCode is required")
	}

	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		bookingID, err := s.repo.FindPaymentBookingIDByTxCode(txCtx, txCode)
		if err != nil {
			return err
		}
		if bookingID == nil {
			return domain.NewResourceNotFoundException("Payment not found for transactionCode: " + txCode)
		}
		b, err := s.lockBookingOrNotFound(txCtx, *bookingID)
		if err != nil {
			return err
		}
		p, err := s.repo.LockPaymentByTxCode(txCtx, txCode)
		if err != nil {
			return err
		}
		if p == nil || p.BookingID != b.ID {
			return domain.NewResourceNotFoundException("Payment not found for transactionCode: " + txCode)
		}
		if p.Status == domain.PaymentStatusSuccess || p.Status == domain.PaymentStatusRefunded {
			return nil
		}
		if p.Status == domain.PaymentStatusFailed {
			s.log.Warn("Ignoring late legacy webhook for FAILED payment", "tx_code", txCode, "booking_id", b.ID, "vnp_code", vnpResponseCode)
			return nil
		}

		if vnpResponseCode == payOSSuccessCode {
			rawAmount := strings.TrimSpace(payload["vnp_Amount"])
			if rawAmount == "" {
				return domain.NewBusinessException("vnp_Amount is required")
			}
			paidAmount, parseErr := ParseWholeVNDString(rawAmount)
			if parseErr != nil {
				return domain.NewBusinessException("Invalid payment amount format")
			}
			if err := verifyWebhookAmount(paidAmount, b.FinalAmount); err != nil {
				return err
			}
		}

		now := s.now()
		p.UpdatedAt = &now
		if vnpResponseCode == payOSSuccessCode {
			p.Status = domain.PaymentStatusSuccess
			p.PaidAt = &now
			if err := s.repo.UpdatePayment(txCtx, p); err != nil {
				return err
			}
			return s.bookingHooks.FinalizeSuccessfulBookingTx(txCtx, b.ID)
		}

		p.Status = domain.PaymentStatusFailed
		if err := s.repo.UpdatePayment(txCtx, p); err != nil {
			return err
		}
		if b.Status == domain.BookingStatusPaid ||
			b.Status == domain.BookingStatusCheckedIn ||
			b.Status == domain.BookingStatusCompleted ||
			b.Status == domain.BookingStatusRefunded {
			s.log.Warn("Legacy webhook marked payment FAILED but booking is already terminal/paid", "tx_code", txCode, "booking_id", b.ID, "booking_status", b.Status)
			return nil
		}
		return s.bookingHooks.FinalizeFailedBookingTx(txCtx, b.ID)
	})
}

// HandlePayOSWebhook verifies HMAC-SHA256 signature (constant-time, UseNumber-safe),
// validates amount and booking lifecycle, and commits atomically.
func (s *PaymentService) HandlePayOSWebhook(ctx context.Context, payload map[string]any) error {
	if payload == nil {
		return domain.NewBusinessException("payOS webhook data is required")
	}
	data, ok := payload["data"].(map[string]any)
	if !ok || data == nil {
		return domain.NewBusinessException("payOS webhook data is required")
	}
	var signature string
	if rawSig, exists := payload["signature"]; exists && rawSig != nil {
		signature = fmt.Sprint(rawSig)
	}
	if s.payOSClient == nil || !s.payOSClient.IsValidWebhookSignature(data, signature) {
		return domain.NewForbiddenException("Invalid payOS webhook signature")
	}

	orderCode, err := s.payOSClient.ExtractOrderCode(data)
	if err != nil {
		return err
	}
	txCode := buildPayOSTxCode(orderCode)

	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		bookingID, err := s.repo.FindPaymentBookingIDByTxCode(txCtx, txCode)
		if err != nil {
			return err
		}
		if bookingID == nil {
			s.log.Warn("Received valid payOS webhook for unknown orderCode", "order_code", orderCode)
			return nil
		}
		b, err := s.lockBookingOrNotFound(txCtx, *bookingID)
		if err != nil {
			return err
		}
		p, err := s.repo.LockPaymentByTxCode(txCtx, txCode)
		if err != nil {
			return err
		}
		if p == nil || p.BookingID != b.ID {
			s.log.Warn("Received valid payOS webhook for unknown orderCode", "order_code", orderCode)
			return nil
		}
		if p.Status == domain.PaymentStatusSuccess || p.Status == domain.PaymentStatusRefunded {
			return nil
		}
		if p.Status == domain.PaymentStatusFailed {
			s.log.Warn("Ignoring late payOS webhook for FAILED payment", "order_code", orderCode, "booking_id", b.ID)
			return nil
		}

		success, hasSuccess := payload["success"].(bool)
		code := stringField(data, "code")
		if code == payOSSuccessCode {
			// Do not let unsigned payload["success"] == false cancel a booking when signed data.code == "00" (PM-4).
			if hasSuccess && !success {
				s.log.Warn("Received payOS webhook with signed data.code=00 but unsigned success=false; ignoring", "order_code", orderCode)
				return nil
			}
			rawAmt, exists := data["amount"]
			if !exists || rawAmt == nil {
				return domain.NewBusinessException("payOS webhook amount is required")
			}
			paidAmount, parseErr := parseAnyInt64(rawAmt)
			if parseErr != nil {
				return domain.NewBusinessException("Invalid payment amount format")
			}
			if err := verifyWebhookAmount(paidAmount, b.FinalAmount); err != nil {
				return err
			}
			if paidAmount > b.FinalAmount {
				s.log.Warn("PayOS webhook overpayment detected", "order_code", orderCode, "booking_id", b.ID, "expected", b.FinalAmount, "paid", paidAmount)
			}
			return s.applyPayOSStatusTx(txCtx, b, p, "PAID", data)
		}

		return s.applyPayOSStatusTx(txCtx, b, p, "FAILED", data)
	})
}

// CheckPayOSPaymentStatus runs a 2-phase status check against payOS without holding DB locks over HTTP.
func (s *PaymentService) CheckPayOSPaymentStatus(ctx context.Context, orderCode, userID int64) (string, error) {
	txCode := buildPayOSTxCode(orderCode)

	var terminal string
	if err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		bookingID, err := s.repo.FindPaymentBookingIDByTxCode(txCtx, txCode)
		if err != nil {
			return err
		}
		if bookingID == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Payment not found for payOS orderCode: %d", orderCode))
		}
		b, err := s.lockBookingOrNotFound(txCtx, *bookingID)
		if err != nil {
			return err
		}
		if err := assertBookingOwnedBy(b, userID); err != nil {
			return err
		}
		p, err := s.repo.LockPaymentByTxCode(txCtx, txCode)
		if err != nil {
			return err
		}
		if p == nil || p.BookingID != b.ID {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Payment not found for payOS orderCode: %d", orderCode))
		}
		switch p.Status {
		case domain.PaymentStatusSuccess:
			terminal = "SUCCESS"
		case domain.PaymentStatusFailed, domain.PaymentStatusRefunded:
			terminal = "FAILED"
		}
		return nil
	}); err != nil {
		return "", err
	}
	if terminal != "" {
		return terminal, nil
	}

	if s.payOSClient == nil {
		return "", domain.NewBusinessException("payOS is not configured")
	}
	details, err := s.payOSClient.GetPaymentDetails(ctx, orderCode)
	if err != nil {
		return "", err
	}
	status := details.Status

	result := "PENDING"
	if err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		bookingID, err := s.repo.FindPaymentBookingIDByTxCode(txCtx, txCode)
		if err != nil {
			return err
		}
		if bookingID == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Payment not found for payOS orderCode: %d", orderCode))
		}
		b, err := s.lockBookingOrNotFound(txCtx, *bookingID)
		if err != nil {
			return err
		}
		if err := assertBookingOwnedBy(b, userID); err != nil {
			return err
		}
		p, err := s.repo.LockPaymentByTxCode(txCtx, txCode)
		if err != nil {
			return err
		}
		if p == nil || p.BookingID != b.ID {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Payment not found for payOS orderCode: %d", orderCode))
		}
		if p.Status == domain.PaymentStatusSuccess {
			result = "SUCCESS"
			return nil
		}
		if p.Status == domain.PaymentStatusFailed || p.Status == domain.PaymentStatusRefunded {
			result = "FAILED"
			return nil
		}
		upperStatus := strings.ToUpper(strings.TrimSpace(status))
		if (upperStatus == "PAID" || upperStatus == "SUCCESS") && details.AmountPaid > 0 && details.AmountPaid < b.FinalAmount {
			s.log.Warn("Rejected underpaid payOS status poll", "order_code", orderCode, "expected", b.FinalAmount, "paid", details.AmountPaid)
			return nil
		}
		if err := s.applyPayOSStatusTx(txCtx, b, p, status, map[string]any{"payOsStatus": status, "amountPaid": details.AmountPaid}); err != nil {
			return err
		}
		if p.Status == domain.PaymentStatusSuccess {
			result = "SUCCESS"
		} else if p.Status == domain.PaymentStatusFailed {
			result = "FAILED"
		}
		return nil
	}); err != nil {
		return "", err
	}
	return result, nil
}

// CreateSePayQrPayment generates a VietQR / fallback QR payment and upserts SEPAY_{bookingCode}.
func (s *PaymentService) CreateSePayQrPayment(ctx context.Context, bookingID, userID int64) (*CreateSePayQrResponse, error) {
	return s.createSePayQrPaymentInternal(ctx, bookingID, userID, false)
}

// CreateSePayQrPaymentForStaff generates a SePay QR for counter POS bookings (guarded by STAFF/ADMIN RBAC).
func (s *PaymentService) CreateSePayQrPaymentForStaff(ctx context.Context, bookingID int64) (*CreateSePayQrResponse, error) {
	return s.createSePayQrPaymentInternal(ctx, bookingID, 0, true)
}

func (s *PaymentService) createSePayQrPaymentInternal(ctx context.Context, bookingID, userID int64, isStaff bool) (*CreateSePayQrResponse, error) {
	if s.sePayClient == nil {
		return nil, domain.NewBusinessException("SePay client is not configured")
	}
	var resp *CreateSePayQrResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		var (
			b   *BookingRecord
			err error
		)
		if isStaff {
			b, err = s.lockBookingOrNotFound(txCtx, bookingID)
		} else {
			b, err = s.lockBookingForOwnedPaymentTx(txCtx, bookingID, userID)
		}
		if err != nil {
			return err
		}
		if b.Status != domain.BookingStatusConfirmed && b.Status != domain.BookingStatusPending {
			return domain.NewBusinessException("Invalid booking status for payment")
		}
		if b.Status != domain.BookingStatusPending {
			if err := s.repo.UpdateBookingStatus(txCtx, b.ID, domain.BookingStatusPending); err != nil {
				return err
			}
		}

		txCode := sePayTxPrefix + b.BookingCode
		transferContent := s.sePayClient.BuildTransferContent(b.BookingCode)
		qrURL, err := s.sePayClient.GenerateQrURL(b.BookingCode, b.FinalAmount)
		if err != nil {
			return err
		}

		now := s.now()
		existing, err := s.repo.LockPaymentByTxCode(txCtx, txCode)
		if err != nil {
			return err
		}
		if existing != nil {
			if existing.BookingID != b.ID {
				return domain.NewConflictException("Payment order code collision, please retry")
			}
			if existing.Status == domain.PaymentStatusSuccess || existing.Status == domain.PaymentStatusRefunded {
				return domain.NewBusinessException("Booking is already paid or refunded")
			}
			existing.Provider = domain.PaymentProviderSePay
			existing.TransactionCode = strPtr(txCode)
			existing.Amount = b.FinalAmount
			existing.Status = domain.PaymentStatusPending
			existing.PaidAt = nil
			existing.UpdatedAt = &now
			if err := s.repo.UpdatePayment(txCtx, existing); err != nil {
				return err
			}
		} else {
			if _, err := s.repo.InsertPayment(txCtx, &PaymentRecord{
				BookingID:       b.ID,
				Provider:        domain.PaymentProviderSePay,
				TransactionCode: strPtr(txCode),
				Amount:          b.FinalAmount,
				Status:          domain.PaymentStatusPending,
				CreatedAt:       &now,
				UpdatedAt:       &now,
			}); err != nil {
				return err
			}
		}

		resp = &CreateSePayQrResponse{
			QrURL:           qrURL,
			OrderCode:       b.BookingCode,
			Amount:          b.FinalAmount,
			TransferContent: transferContent,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CheckSePayPaymentStatus runs a 2-phase throttled SePay bank poll with exact JSON duplicate-tx guarding.
func (s *PaymentService) CheckSePayPaymentStatus(ctx context.Context, orderCode string, userID int64) (string, error) {
	return s.checkSePayPaymentStatusInternal(ctx, orderCode, userID, false)
}

// CheckSePayPaymentStatusForStaff polls SePay transactions for counter POS bookings (guarded by STAFF/ADMIN RBAC).
func (s *PaymentService) CheckSePayPaymentStatusForStaff(ctx context.Context, orderCode string) (string, error) {
	return s.checkSePayPaymentStatusInternal(ctx, orderCode, 0, true)
}

func (s *PaymentService) checkSePayPaymentStatusInternal(ctx context.Context, orderCode string, userID int64, isStaff bool) (string, error) {
	cleanCode := strings.TrimPrefix(orderCode, movPrefix)

	var (
		candidate        *SePayCandidate
		terminal         string
		throttled        bool
		requiredAmount   int64
		bookingCode      string
		bookingCreatedAt time.Time
	)
	if err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		var err error
		candidate, err = s.repo.FindSePayCandidateByBookingCode(txCtx, cleanCode)
		if err != nil {
			return err
		}
		if candidate == nil {
			return domain.NewResourceNotFoundException("Payment not found for orderCode: " + orderCode)
		}
		b, err := s.lockBookingOrNotFound(txCtx, candidate.BookingID)
		if err != nil {
			return err
		}
		if !isStaff {
			if err := assertBookingOwnedBy(b, userID); err != nil {
				return err
			}
		}
		p, err := s.repo.LockPaymentByID(txCtx, candidate.PaymentID)
		if err != nil {
			return err
		}
		if p == nil || p.BookingID != b.ID {
			return domain.NewResourceNotFoundException("Payment not found for orderCode: " + orderCode)
		}
		if p.Status == domain.PaymentStatusSuccess {
			terminal = "SUCCESS"
			return nil
		}
		if p.Status == domain.PaymentStatusFailed || p.Status == domain.PaymentStatusRefunded ||
			b.Status == domain.BookingStatusExpired || b.Status == domain.BookingStatusCancelled ||
			b.Status == domain.BookingStatusRefunded {
			terminal = "FAILED"
			return nil
		}
		if b.Status == domain.BookingStatusPaid || b.Status == domain.BookingStatusCheckedIn || b.Status == domain.BookingStatusCompleted {
			terminal = "SUCCESS"
			return nil
		}
		now := s.now()
		lastChecked := p.UpdatedAt
		if lastChecked == nil {
			lastChecked = p.CreatedAt
		}
		if lastChecked != nil && lastChecked.After(now.Add(-sePayPollThrottle)) {
			throttled = true
			return nil
		}
		p.UpdatedAt = &now
		if err := s.repo.UpdatePayment(txCtx, p); err != nil {
			return err
		}
		bookingCode = b.BookingCode
		if b.CreatedAt != nil {
			bookingCreatedAt = *b.CreatedAt
		}
		requiredAmount = b.FinalAmount
		return nil
	}); err != nil {
		return "", err
	}
	if terminal != "" {
		return terminal, nil
	}
	if throttled {
		return "PENDING", nil
	}
	if s.sePayClient == nil {
		return "PENDING", nil
	}

	candidates := s.sePayClient.FindMatchingTransactions(ctx, bookingCode, requiredAmount, bookingCreatedAt)
	if len(candidates) == 0 {
		return "PENDING", nil
	}

	type sepayTxIDSetter interface {
		SetPaymentSePayTxID(ctx context.Context, paymentID int64, sePayTxID string) error
	}

	result := "PENDING"
	for _, matched := range candidates {
		// Fail-closed: require a numeric SePay transaction ID so deduplication & advisory locking always run (PM-5).
		if matched.ID == nil {
			s.log.Warn("Skipping SePay transaction without numeric ID (fail-closed dedup)", "booking_code", bookingCode)
			continue
		}
		mCopy := matched
		txBody := func(phaseCtx context.Context) error {
			return database.WithTx(phaseCtx, s.db, func(txCtx context.Context, _ *database.Tx) error {
				b, err := s.lockBookingOrNotFound(txCtx, candidate.BookingID)
				if err != nil {
					return err
				}
				if !isStaff {
					if err := assertBookingOwnedBy(b, userID); err != nil {
						return err
					}
				}
				p, err := s.repo.LockPaymentByID(txCtx, candidate.PaymentID)
				if err != nil {
					return err
				}
				if p == nil || p.BookingID != b.ID {
					return domain.NewResourceNotFoundException("Payment not found for orderCode: " + orderCode)
				}
				if p.Status == domain.PaymentStatusSuccess {
					result = "SUCCESS"
					return nil
				}
				if p.Status == domain.PaymentStatusFailed || p.Status == domain.PaymentStatusRefunded ||
					b.Status == domain.BookingStatusExpired || b.Status == domain.BookingStatusCancelled ||
					b.Status == domain.BookingStatusRefunded {
					result = "FAILED"
					return nil
				}
				if b.Status == domain.BookingStatusPaid || b.Status == domain.BookingStatusCheckedIn || b.Status == domain.BookingStatusCompleted {
					result = "SUCCESS"
					return nil
				}

				now := s.now()
				p.UpdatedAt = &now
				if mCopy.Amount == nil || *mCopy.Amount < b.FinalAmount {
					s.log.Warn("Rejected underpaid SePay transaction after booking re-lock", "booking_code", b.BookingCode, "expected", b.FinalAmount)
					return s.repo.UpdatePayment(txCtx, p)
				}
				dup, err := s.repo.ExistsSuccessSePayTxID(txCtx, *mCopy.ID)
				if err != nil {
					return err
				}
				if dup {
					s.log.Warn("Skipping already-claimed SePay transaction", "sepay_tx_id", *mCopy.ID, "booking_code", b.BookingCode)
					return nil
				}

				if *mCopy.Amount > b.FinalAmount {
					s.log.Warn("SePay overpayment recorded", "sepay_tx_id", *mCopy.ID, "booking_code", b.BookingCode, "expected", b.FinalAmount, "received", *mCopy.Amount)
				}
				rawJSON, err := json.Marshal(map[string]any{"sepayTransaction": mCopy})
				if err != nil {
					return domain.NewBusinessException("Cannot serialize payment response")
				}
				rawStr := string(rawJSON)
				p.Amount = *mCopy.Amount
				p.Status = domain.PaymentStatusSuccess
				p.PaidAt = &now
				p.RawResponse = &rawStr
				if err := s.repo.UpdatePayment(txCtx, p); err != nil {
					return err
				}
				if setter, ok := s.repo.(sepayTxIDSetter); ok {
					if err := setter.SetPaymentSePayTxID(txCtx, p.ID, strconv.FormatInt(*mCopy.ID, 10)); err != nil {
						return err
					}
				}
				if err := s.bookingHooks.FinalizeSuccessfulBookingTx(txCtx, b.ID); err != nil {
					return err
				}
				result = "SUCCESS"
				return nil
			})
		}
		if err := s.repo.WithSePayTxLock(ctx, *mCopy.ID, txBody); err != nil {
			return "", err
		}
		if result != "PENDING" {
			return result, nil
		}
	}
	return result, nil
}

// MockPaymentSuccess marks a booking PAID using MOCK_{bookingCode} (guarded by feature toggle at handler).
func (s *PaymentService) MockPaymentSuccess(ctx context.Context, bookingID, userID int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		b, err := s.lockBookingForOwnedPaymentTx(txCtx, bookingID, userID)
		if err != nil {
			return err
		}
		if b.Status == domain.BookingStatusPaid ||
			b.Status == domain.BookingStatusCheckedIn ||
			b.Status == domain.BookingStatusCompleted ||
			b.Status == domain.BookingStatusRefunded ||
			b.Status == domain.BookingStatusCancelled ||
			b.Status == domain.BookingStatusExpired {
			return domain.NewBusinessException("Booking is already paid or cannot accept mock payment")
		}
		now := s.now()
		txCode := mockTxPrefix + b.BookingCode
		existing, err := s.repo.LockPaymentByTxCode(txCtx, txCode)
		if err != nil {
			return err
		}
		if existing != nil {
			if existing.BookingID != b.ID {
				return domain.NewConflictException("Payment order code collision, please retry")
			}
			existing.TransactionCode = strPtr(txCode)
			existing.Amount = b.FinalAmount
			existing.Status = domain.PaymentStatusSuccess
			existing.PaidAt = &now
			existing.UpdatedAt = &now
			if err := s.repo.UpdatePayment(txCtx, existing); err != nil {
				return err
			}
		} else {
			if _, err := s.repo.InsertPayment(txCtx, &PaymentRecord{
				BookingID:       b.ID,
				Provider:        domain.PaymentProviderSePay,
				TransactionCode: strPtr(txCode),
				Amount:          b.FinalAmount,
				Status:          domain.PaymentStatusSuccess,
				PaidAt:          &now,
				CreatedAt:       &now,
				UpdatedAt:       &now,
			}); err != nil {
				return err
			}
		}
		return s.bookingHooks.FinalizeSuccessfulBookingTx(txCtx, b.ID)
	})
}

// --- Admin Payment CRUD ---

// GetAllPayments returns all payments joined with bookings and users ordered by created_at DESC.
func (s *PaymentService) GetAllPayments(ctx context.Context) ([]PaymentResponse, error) {
	rows, err := s.repo.FindAllPaymentsWithDetails(ctx)
	if err != nil {
		return nil, err
	}
	return mapPaymentsResponse(rows), nil
}

// GetPaymentByID returns a single joined PaymentResponse (404 if missing).
func (s *PaymentService) GetPaymentByID(ctx context.Context, id int64) (*PaymentResponse, error) {
	row, err := s.repo.FindPaymentByIDWithDetails(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, domain.NewResourceNotFoundException(fmt.Sprintf("Payment not found: %d", id))
	}
	resp := mapPaymentResponse(*row)
	return &resp, nil
}

// GetPaymentsByBookingID returns all payments for bookingID joined with booking/user display metadata.
func (s *PaymentService) GetPaymentsByBookingID(ctx context.Context, bookingID int64) ([]PaymentResponse, error) {
	rows, err := s.repo.FindPaymentsByBookingIDWithDetails(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	return mapPaymentsResponse(rows), nil
}

// CreatePayment inserts a manual admin payment and applies its requested status lifecycle.
func (s *PaymentService) CreatePayment(ctx context.Context, req *PaymentRequest) (*PaymentResponse, error) {
	parsedAmount, parsedPaidAt, err := req.Validate()
	if err != nil {
		return nil, err
	}
	if req.Status != nil && *req.Status == domain.PaymentStatusRefunded {
		return nil, domain.NewBusinessException("Use the refund endpoint to refund a payment")
	}
	rawResp, err := normalizeOptionalJSON(req.RawResponse)
	if err != nil {
		return nil, err
	}

	var resp *PaymentResponse
	err = database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		b, err := s.lockBookingOrNotFound(txCtx, *req.BookingID)
		if err != nil {
			return err
		}
		provider := domain.PaymentProviderVNPay
		if req.Provider != nil {
			provider = *req.Provider
		}
		amount := b.FinalAmount
		if parsedAmount != nil {
			amount = *parsedAmount
		}
		status := domain.PaymentStatusPending
		if req.Status != nil {
			status = *req.Status
		}
		now := s.now()
		txCode := req.TransactionCode
		rec := &PaymentRecord{
			BookingID:       b.ID,
			Provider:        provider,
			TransactionCode: &txCode,
			Amount:          amount,
			Status:          status,
			PaidAt:          parsedPaidAt,
			RawResponse:     rawResp,
			CreatedAt:       &now,
			UpdatedAt:       &now,
		}
		if status == domain.PaymentStatusSuccess && rec.PaidAt == nil {
			rec.PaidAt = &now
		}
		id, err := s.repo.InsertPayment(txCtx, rec)
		if err != nil {
			return err
		}
		rec.ID = id
		if err := s.applyAdminStatusHooksTx(txCtx, b.ID, status); err != nil {
			return err
		}
		loaded, err := s.repo.FindPaymentByIDWithDetails(txCtx, id)
		if err != nil {
			return err
		}
		if loaded != nil {
			mapped := mapPaymentResponse(*loaded)
			resp = &mapped
		} else {
			mapped := mapPaymentResponse(*rec)
			resp = &mapped
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// ConfirmFreeBooking finalizes an owned unexpired PENDING/CONFIRMED booking whose authoritative
// final_amount is exactly 0 VND (e.g., 100% promo + loyalty discount).
func (s *PaymentService) ConfirmFreeBooking(ctx context.Context, bookingID, userID int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		b, err := s.lockBookingForOwnedPaymentTx(txCtx, bookingID, userID)
		if err != nil {
			return err
		}
		if b.Status == domain.BookingStatusPaid {
			return nil
		}
		if b.Status != domain.BookingStatusPending && b.Status != domain.BookingStatusConfirmed {
			return domain.NewBusinessException("Invalid booking status for payment")
		}
		if b.FinalAmount != 0 {
			return domain.NewBusinessException("Booking still has a remaining balance to pay")
		}
		now := s.now()
		txCode := "FREE_" + b.BookingCode
		existing, err := s.repo.LockPaymentByTxCode(txCtx, txCode)
		if err != nil {
			return err
		}
		if existing != nil {
			if existing.BookingID != b.ID {
				return domain.NewConflictException("Payment order code collision, please retry")
			}
			existing.Amount = 0
			existing.Status = domain.PaymentStatusSuccess
			existing.PaidAt = &now
			existing.UpdatedAt = &now
			if err := s.repo.UpdatePayment(txCtx, existing); err != nil {
				return err
			}
		} else {
			if _, err := s.repo.InsertPayment(txCtx, &PaymentRecord{
				BookingID:       b.ID,
				Provider:        domain.PaymentProviderCash,
				TransactionCode: strPtr(txCode),
				Amount:          0,
				Status:          domain.PaymentStatusSuccess,
				PaidAt:          &now,
				CreatedAt:       &now,
				UpdatedAt:       &now,
			}); err != nil {
				return err
			}
		}
		return s.bookingHooks.FinalizeSuccessfulBookingTx(txCtx, b.ID)
	})
}

// CreateStaffCounterPayment records a counter POS payment (CASH/SEPAY only) enforcing exact booking amount.
func (s *PaymentService) CreateStaffCounterPayment(ctx context.Context, req *PaymentRequest) (*PaymentResponse, error) {
	if req == nil {
		return nil, &httpx.ValidationError{Errors: []string{"request body is required"}}
	}
	if req.Status != nil && *req.Status == domain.PaymentStatusRefunded {
		return nil, domain.NewForbiddenException("Chỉ ADMIN mới có quyền hoàn tiền")
	}
	if req.Status != nil && *req.Status == domain.PaymentStatusFailed {
		return nil, domain.NewForbiddenException("Nhân viên không được tạo giao dịch thất bại để hủy đơn")
	}
	if req.Provider != nil && *req.Provider != domain.PaymentProviderCash && *req.Provider != domain.PaymentProviderSePay {
		return nil, domain.NewForbiddenException("Nhân viên chỉ được phép ghi nhận thanh toán CASH hoặc SEPAY")
	}
	parsedAmount, parsedPaidAt, err := req.Validate()
	if err != nil {
		return nil, err
	}
	rawResp, err := normalizeOptionalJSON(req.RawResponse)
	if err != nil {
		return nil, err
	}

	var resp *PaymentResponse
	err = database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		b, err := s.lockBookingOrNotFound(txCtx, *req.BookingID)
		if err != nil {
			return err
		}
		if b.Status != domain.BookingStatusPending && b.Status != domain.BookingStatusConfirmed {
			return domain.NewBusinessException("Chỉ có thể ghi nhận thanh toán cho đơn PENDING hoặc CONFIRMED")
		}
		if !b.ExpiresAt.IsZero() && !b.ExpiresAt.After(s.now()) {
			return domain.NewBusinessException("Booking has expired")
		}
		amount := b.FinalAmount
		if parsedAmount != nil {
			if *parsedAmount != b.FinalAmount {
				return domain.NewBusinessException(fmt.Sprintf("Số tiền thanh toán (%d) phải khớp với tổng đơn (%d)", *parsedAmount, b.FinalAmount))
			}
			amount = *parsedAmount
		}
		provider := domain.PaymentProviderCash
		if req.Provider != nil {
			provider = *req.Provider
		}
		status := domain.PaymentStatusPending
		if req.Status != nil {
			status = *req.Status
		}
		now := s.now()
		txCode := req.TransactionCode
		rec := &PaymentRecord{
			BookingID:       b.ID,
			Provider:        provider,
			TransactionCode: &txCode,
			Amount:          amount,
			Status:          status,
			PaidAt:          parsedPaidAt,
			RawResponse:     rawResp,
			CreatedAt:       &now,
			UpdatedAt:       &now,
		}
		if status == domain.PaymentStatusSuccess && rec.PaidAt == nil {
			rec.PaidAt = &now
		}
		id, err := s.repo.InsertPayment(txCtx, rec)
		if err != nil {
			return err
		}
		rec.ID = id
		if err := s.applyAdminStatusHooksTx(txCtx, b.ID, status); err != nil {
			return err
		}
		loaded, err := s.repo.FindPaymentByIDWithDetails(txCtx, id)
		if err != nil {
			return err
		}
		if loaded != nil {
			mapped := mapPaymentResponse(*loaded)
			resp = &mapped
		} else {
			mapped := mapPaymentResponse(*rec)
			resp = &mapped
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateStaffCounterPayment enforces counter STAFF guardrails (no REFUNDED/SUCCESS tampering,
// CASH/SEPAY only, exact booking FinalAmount when marking SUCCESS).
func (s *PaymentService) UpdateStaffCounterPayment(ctx context.Context, id int64, req *PaymentRequest) (*PaymentResponse, error) {
	if req == nil {
		req = &PaymentRequest{}
	}
	if req.Status != nil && *req.Status == domain.PaymentStatusRefunded {
		return nil, domain.NewForbiddenException("Chỉ ADMIN mới có quyền hoàn tiền")
	}
	if req.Status != nil && *req.Status == domain.PaymentStatusFailed {
		return nil, domain.NewForbiddenException("Nhân viên không được phép đánh dấu giao dịch thất bại để hủy đơn")
	}
	if req.Provider != nil && *req.Provider != domain.PaymentProviderCash && *req.Provider != domain.PaymentProviderSePay {
		return nil, domain.NewForbiddenException("Nhân viên chỉ được phép ghi nhận thanh toán CASH hoặc SEPAY")
	}
	parsedAmount, parsedPaidAt, err := req.ValidatePartial()
	if err != nil {
		return nil, err
	}
	return s.updatePaymentValidatedWithRole(ctx, id, req, parsedAmount, parsedPaidAt, true)
}

// UpdatePayment updates an existing payment record under bookings -> payments lock order.
func (s *PaymentService) UpdatePayment(ctx context.Context, id int64, req *PaymentRequest) (*PaymentResponse, error) {
	parsedAmount, parsedPaidAt, err := req.Validate()
	if err != nil {
		return nil, err
	}
	return s.updatePaymentValidatedWithRole(ctx, id, req, parsedAmount, parsedPaidAt, false)
}

// UpdatePaymentPartial updates supplied fields of an existing payment record without requiring
// booking_id or transaction_code.
func (s *PaymentService) UpdatePaymentPartial(ctx context.Context, id int64, req *PaymentRequest) (*PaymentResponse, error) {
	if req == nil {
		req = &PaymentRequest{}
	}
	parsedAmount, parsedPaidAt, err := req.ValidatePartial()
	if err != nil {
		return nil, err
	}
	return s.updatePaymentValidatedWithRole(ctx, id, req, parsedAmount, parsedPaidAt, false)
}

func (s *PaymentService) updatePaymentValidatedWithRole(
	ctx context.Context,
	id int64,
	req *PaymentRequest,
	parsedAmount *int64,
	parsedPaidAt *time.Time,
	isStaff bool,
) (*PaymentResponse, error) {
	if req.Status != nil && *req.Status == domain.PaymentStatusRefunded {
		return nil, domain.NewBusinessException("Use the refund endpoint to refund a payment")
	}
	rawResp, err := normalizeOptionalJSON(req.RawResponse)
	if err != nil {
		return nil, err
	}

	var resp *PaymentResponse
	err = database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		bookingID, err := s.repo.FindPaymentBookingID(txCtx, id)
		if err != nil {
			return err
		}
		if bookingID == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Payment not found: %d", id))
		}
		b, err := s.lockBookingOrNotFound(txCtx, *bookingID)
		if err != nil {
			return err
		}
		p, err := s.repo.LockPaymentByID(txCtx, id)
		if err != nil {
			return err
		}
		if p == nil || p.BookingID != b.ID {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Payment not found: %d", id))
		}

		if p.Status == domain.PaymentStatusRefunded {
			return domain.NewBusinessException("Refunded payments cannot be modified")
		}
		if isStaff {
			if p.Provider != domain.PaymentProviderCash && p.Provider != domain.PaymentProviderSePay {
				return domain.NewForbiddenException("Nhân viên chỉ được phép chỉnh sửa giao dịch CASH hoặc SEPAY")
			}
			if b.Status != domain.BookingStatusPending && b.Status != domain.BookingStatusConfirmed {
				return domain.NewBusinessException("Chỉ có thể cập nhật thanh toán cho đơn PENDING hoặc CONFIRMED")
			}
			if !b.ExpiresAt.IsZero() && !b.ExpiresAt.After(s.now()) {
				return domain.NewBusinessException("Booking has expired")
			}
			if p.Status == domain.PaymentStatusSuccess {
				return domain.NewForbiddenException("Nhân viên không được phép chỉnh sửa giao dịch đã thành công")
			}
			if req.Status != nil && *req.Status == domain.PaymentStatusSuccess && p.Status == domain.PaymentStatusFailed {
				return domain.NewBusinessException("Không thể chuyển giao dịch đã thất bại sang thành công")
			}
		}
		if !isStaff && p.Status == domain.PaymentStatusSuccess {
			if (req.Provider != nil && *req.Provider != p.Provider) ||
				(parsedAmount != nil && *parsedAmount != p.Amount) ||
				(strings.TrimSpace(req.TransactionCode) != "" && (p.TransactionCode == nil || req.TransactionCode != *p.TransactionCode)) {
				return domain.NewBusinessException("Financial fields of a successful payment cannot be modified")
			}
		}
		if req.Status != nil && *req.Status == domain.PaymentStatusSuccess && p.Status != domain.PaymentStatusSuccess &&
			b.Status != domain.BookingStatusPending && b.Status != domain.BookingStatusConfirmed {
			return domain.NewBusinessException("Cannot mark another payment SUCCESS for a non-pending booking")
		}
		if req.Status != nil && p.Status == domain.PaymentStatusSuccess && (*req.Status == domain.PaymentStatusFailed || *req.Status == domain.PaymentStatusPending) {
			return domain.NewBusinessException("Successful payments cannot be reverted to pending or failed")
		}
		if isStaff && req.Status != nil && *req.Status == domain.PaymentStatusSuccess {
			effectiveAmt := p.Amount
			if parsedAmount != nil {
				effectiveAmt = *parsedAmount
			}
			if effectiveAmt != b.FinalAmount {
				return domain.NewBusinessException(fmt.Sprintf("Số tiền thanh toán (%d) phải khớp với tổng đơn (%d)", effectiveAmt, b.FinalAmount))
			}
		}
		if req.Provider != nil {
			p.Provider = *req.Provider
		}
		if strings.TrimSpace(req.TransactionCode) != "" {
			txCode := req.TransactionCode
			p.TransactionCode = &txCode
		}
		if parsedAmount != nil {
			p.Amount = *parsedAmount
		}
		if parsedPaidAt != nil {
			p.PaidAt = parsedPaidAt
		}
		if req.RawResponse != nil && !isStaff {
			p.RawResponse = rawResp
		}

		now := s.now()
		p.UpdatedAt = &now
		if req.Status != nil {
			p.Status = *req.Status
			if *req.Status == domain.PaymentStatusSuccess && p.PaidAt == nil {
				p.PaidAt = &now
			}
		}
		if err := s.repo.UpdatePayment(txCtx, p); err != nil {
			return err
		}
		if req.Status != nil {
			if err := s.applyAdminStatusHooksTx(txCtx, b.ID, *req.Status); err != nil {
				return err
			}
		}
		loaded, err := s.repo.FindPaymentByIDWithDetails(txCtx, id)
		if err != nil {
			return err
		}
		if loaded != nil {
			mapped := mapPaymentResponse(*loaded)
			resp = &mapped
		} else {
			mapped := mapPaymentResponse(*p)
			resp = &mapped
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// RefundPayment executes bookingHooks.RefundPaymentTx inside a transaction and returns the updated PaymentResponse.
func (s *PaymentService) RefundPayment(ctx context.Context, id int64, enforceShowtimeWindow bool, auditMessage string) (*PaymentResponse, error) {
	var resp *PaymentResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		if err := s.bookingHooks.RefundPaymentTx(txCtx, id, enforceShowtimeWindow, auditMessage); err != nil {
			return err
		}
		loaded, err := s.repo.FindPaymentByIDWithDetails(txCtx, id)
		if err != nil {
			return err
		}
		if loaded == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Payment not found: %d", id))
		}
		mapped := mapPaymentResponse(*loaded)
		resp = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeletePayment deletes a non-SUCCESS, non-REFUNDED payment under bookings -> payments lock order.
func (s *PaymentService) DeletePayment(ctx context.Context, id int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		bookingID, err := s.repo.FindPaymentBookingID(txCtx, id)
		if err != nil {
			return err
		}
		if bookingID == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Payment not found: %d", id))
		}
		b, err := s.lockBookingOrNotFound(txCtx, *bookingID)
		if err != nil {
			return err
		}
		p, err := s.repo.LockPaymentByID(txCtx, id)
		if err != nil {
			return err
		}
		if p == nil || p.BookingID != b.ID {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Payment not found: %d", id))
		}
		if p.Status == domain.PaymentStatusSuccess || p.Status == domain.PaymentStatusRefunded {
			return domain.NewBusinessException("Cannot delete a successful or refunded payment record")
		}
		return s.repo.DeletePaymentByID(txCtx, p.ID)
	})
}

// --- Internal helpers ---

func (s *PaymentService) applyAdminStatusHooksTx(ctx context.Context, bookingID int64, status domain.PaymentStatus) error {
	switch status {
	case domain.PaymentStatusSuccess:
		return s.bookingHooks.FinalizeSuccessfulBookingTx(ctx, bookingID)
	case domain.PaymentStatusFailed:
		return s.bookingHooks.FinalizeFailedBookingTx(ctx, bookingID)
	default:
		return nil
	}
}

func (s *PaymentService) applyPayOSStatusTx(
	ctx context.Context,
	b *BookingRecord,
	p *PaymentRecord,
	status string,
	rawData map[string]any,
) error {
	if p.Status == domain.PaymentStatusSuccess || p.Status == domain.PaymentStatusRefunded {
		return nil
	}
	msgBytes, err := marshalCompactNoEscape(map[string]any{"payOs": rawData})
	if err != nil {
		return domain.NewBusinessException("Cannot serialize payment response")
	}
	now := s.now()
	nextRaw, err := appendPaymentAuditJSON(p.RawResponse, msgBytes, now)
	if err != nil {
		return err
	}
	p.RawResponse = &nextRaw
	p.UpdatedAt = &now

	upper := strings.ToUpper(strings.TrimSpace(status))
	switch upper {
	case "PAID", "SUCCESS":
		p.Status = domain.PaymentStatusSuccess
		p.PaidAt = &now
		if err := s.repo.UpdatePayment(ctx, p); err != nil {
			return err
		}
		return s.bookingHooks.FinalizeSuccessfulBookingTx(ctx, b.ID)
	case "CANCELLED", "FAILED", "EXPIRED":
		p.Status = domain.PaymentStatusFailed
		if err := s.repo.UpdatePayment(ctx, p); err != nil {
			return err
		}
		if b.Status == domain.BookingStatusPaid ||
			b.Status == domain.BookingStatusCheckedIn ||
			b.Status == domain.BookingStatusCompleted ||
			b.Status == domain.BookingStatusRefunded {
			// Booking is already settled via another path; do NOT call FinalizeFailedBookingTx (prevents rollback loop, PM-3).
			return nil
		}
		hasOther, err := s.repo.HasOtherPendingPayment(ctx, b.ID, p.ID)
		if err != nil {
			return err
		}
		if hasOther {
			return nil
		}
		return s.bookingHooks.FinalizeFailedBookingTx(ctx, b.ID)
	default:
		p.Status = domain.PaymentStatusPending
		return s.repo.UpdatePayment(ctx, p)
	}
}

func (s *PaymentService) verifyLegacyWebhookSignature(payload map[string]string) error {
	if strings.TrimSpace(s.webhookSecret) == "" {
		return domain.NewForbiddenException("Payment webhook secret is not configured")
	}
	provided := ""
	if payload != nil {
		provided = payload["vnp_SecureHash"]
	}
	if strings.TrimSpace(provided) == "" {
		return domain.NewForbiddenException("Missing payment signature")
	}

	keys := make([]string, 0, len(payload))
	for k, v := range payload {
		if k == "vnp_SecureHash" || k == "vnp_SecureHashType" || strings.TrimSpace(v) == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(payload[k])
	}

	expected := hmacSHA512Hex(s.webhookSecret, b.String())
	if !hmac.Equal([]byte(strings.ToLower(strings.TrimSpace(provided))), []byte(expected)) {
		return domain.NewForbiddenException("Invalid payment signature")
	}
	return nil
}

func (s *PaymentService) validateRedirectURL(requested, defaultURL string) (string, error) {
	trimmed := strings.TrimSpace(requested)
	if trimmed == "" {
		return defaultURL, nil
	}
	candidate, err := url.Parse(trimmed)
	if err != nil {
		return "", domain.NewBusinessException("Invalid payment redirect URL")
	}
	scheme := strings.ToLower(candidate.Scheme)
	host := strings.ToLower(candidate.Hostname())
	if (scheme != "http" && scheme != "https") || host == "" || candidate.User != nil {
		return "", domain.NewBusinessException("Invalid payment redirect URL")
	}
	defaultParsed, err := url.Parse(defaultURL)
	defaultIsHTTPS := err == nil && strings.EqualFold(defaultParsed.Scheme, "https")
	if defaultIsHTTPS && scheme != "https" {
		return "", domain.NewBusinessException("Redirect URL must use HTTPS")
	}
	matchesDefault := err == nil && defaultParsed.Hostname() != "" && strings.EqualFold(defaultParsed.Hostname(), host)
	isLocalDev := !defaultIsHTTPS && (host == "localhost" || host == "127.0.0.1")
	if !matchesDefault && !isLocalDev {
		return "", domain.NewForbiddenException("Redirect URL domain is not allowed")
	}
	return candidate.String(), nil
}

func (s *PaymentService) allocateUniquePayOSOrderCode(ctx context.Context, bookingID int64) (int64, error) {
	const maxJSSafeInt = int64(9007199254740991) // 2^53 - 1
	baseSuffix := s.now().UnixMilli() % payOSOrderCodeBase
	for i := int64(0); i < maxOrderCodeAttempts; i++ {
		suffix := (baseSuffix + i) % payOSOrderCodeBase
		if bookingID > (maxJSSafeInt-suffix)/payOSOrderCodeBase {
			return 0, domain.NewConflictException("Unable to allocate unique payment order code, please retry")
		}
		candidate := bookingID*payOSOrderCodeBase + suffix
		exists, err := s.repo.ExistsTransactionCode(ctx, buildPayOSTxCode(candidate))
		if err != nil {
			return 0, err
		}
		if !exists {
			return candidate, nil
		}
	}
	return 0, domain.NewConflictException("Unable to allocate unique payment order code, please retry")
}

func (s *PaymentService) lockBookingOrNotFound(ctx context.Context, bookingID int64) (*BookingRecord, error) {
	b, err := s.repo.LockBookingByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, domain.NewResourceNotFoundException(fmt.Sprintf("Booking not found: %d", bookingID))
	}
	return b, nil
}

// lockBookingForOwnedPaymentTx locks booking (404), checks ownership BEFORE leaking status/expiry (403),
// then verifies unpaid bookings have not expired (400).
func (s *PaymentService) lockBookingForOwnedPaymentTx(ctx context.Context, bookingID, userID int64) (*BookingRecord, error) {
	b, err := s.lockBookingOrNotFound(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if err := assertBookingOwnedBy(b, userID); err != nil {
		return nil, err
	}
	if (b.Status == domain.BookingStatusPending || b.Status == domain.BookingStatusConfirmed) &&
		!b.ExpiresAt.IsZero() && !b.ExpiresAt.After(s.now()) {
		return nil, domain.NewBusinessException("Booking has expired")
	}
	return b, nil
}

func assertBookingOwnedBy(b *BookingRecord, userID int64) error {
	if b == nil || b.UserID == nil || *b.UserID != userID {
		return domain.NewForbiddenException("You do not own this booking")
	}
	return nil
}

func verifyWebhookAmount(paidAmount, expectedAmount int64) error {
	if paidAmount < expectedAmount {
		return domain.NewBusinessException("Paid amount does not match booking final amount")
	}
	return nil
}

func buildPayOSTxCode(orderCode int64) string {
	return fmt.Sprintf("%s%d", payOSTxPrefix, orderCode)
}

func appendBookingID(rawURL string, bookingID int64) string {
	if strings.TrimSpace(rawURL) == "" || strings.Contains(rawURL, "bookingId=") {
		return rawURL
	}
	sep := "?"
	if strings.Contains(rawURL, "?") {
		sep = "&"
	}
	return fmt.Sprintf("%s%sbookingId=%d", rawURL, sep, bookingID)
}

func extractPayOSCheckoutURL(rawResponse *string) string {
	if rawResponse == nil || strings.TrimSpace(*rawResponse) == "" {
		return ""
	}
	var root struct {
		PayOsPaymentLink struct {
			CheckoutURL string `json:"checkoutUrl"`
		} `json:"payOsPaymentLink"`
	}
	if err := json.Unmarshal([]byte(*rawResponse), &root); err != nil {
		return ""
	}
	return strings.TrimSpace(root.PayOsPaymentLink.CheckoutURL)
}

func appendPaymentAuditJSON(raw *string, message string, at time.Time) (string, error) {
	entry := map[string]any{
		"message": message,
		"at":      httpx.FormatTimestamp(at),
	}
	var root map[string]any
	if raw == nil || strings.TrimSpace(*raw) == "" {
		root = map[string]any{"audit": []any{entry}}
	} else {
		var parsed any
		if err := json.Unmarshal([]byte(*raw), &parsed); err != nil {
			root = map[string]any{
				"previousRawResponse": *raw,
				"audit":               []any{entry},
			}
		} else if obj, ok := parsed.(map[string]any); ok {
			root = obj
			existing, ok := root["audit"].([]any)
			if !ok {
				existing = []any{}
			}
			root["audit"] = append(existing, entry)
		} else {
			root = map[string]any{
				"previousRawResponse": parsed,
				"audit":               []any{entry},
			}
		}
	}
	encoded, err := json.Marshal(root)
	if err != nil {
		return "", domain.NewBusinessException("Cannot append payment audit info")
	}
	return string(encoded), nil
}

func normalizeOptionalJSON(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	if !json.Valid([]byte(trimmed)) {
		return nil, domain.NewBusinessException("raw_response must be valid JSON")
	}
	return &trimmed, nil
}

func hmacSHA512Hex(secret, data string) string {
	mac := hmac.New(sha512.New, []byte(secret))
	_, _ = mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

func mapPaymentsResponse(rows []PaymentRecord) []PaymentResponse {
	out := make([]PaymentResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapPaymentResponse(row))
	}
	return out
}

func mapPaymentResponse(p PaymentRecord) PaymentResponse {
	var bookingID *int64
	if p.BookingID != 0 {
		id := p.BookingID
		bookingID = &id
	}
	var status *domain.PaymentStatus
	if p.Status.IsValid() {
		st := p.Status
		status = &st
	}
	return PaymentResponse{
		ID:              p.ID,
		BookingID:       bookingID,
		BookingCode:     p.BookingCode,
		UserFullName:    p.UserFullName,
		UserEmail:       p.UserEmail,
		Provider:        p.Provider,
		TransactionCode: p.TransactionCode,
		Amount:          p.Amount,
		Status:          status,
		PaidAt:          formatTimePtr(p.PaidAt),
		RawResponse:     p.RawResponse,
		CreatedAt:       formatTimePtr(p.CreatedAt),
	}
}

func formatTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := httpx.FormatTimestamp(*t)
	return &s
}

func strPtr(s string) *string {
	v := s
	return &v
}
