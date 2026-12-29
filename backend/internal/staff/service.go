package staff

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/adminops"
	"cinema-hub-backend-go/internal/booking"
	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/security"

	"github.com/go-sql-driver/mysql"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

const mysqlErrDuplicateEntry = 1062

// ServiceOption customizes optional Service dependencies.
type ServiceOption func(*Service)

// WithNow overrides the wall clock used by Service.
func WithNow(nowFn func() time.Time) ServiceOption {
	return func(s *Service) {
		if nowFn != nil {
			s.now = nowFn
		}
	}
}

// WithLogger overrides the structured logger used by Service.
func WithLogger(log *slog.Logger) ServiceOption {
	return func(s *Service) {
		if log != nil {
			s.log = log
		}
	}
}

// Service implements Wave 5B business logic: QR check-in, counter walk-in bookings,
// counter combo add-ons, customer lookup, and quick ROLE_USER creation.
type Service struct {
	db         *sql.DB
	repo       Repository
	bookingSvc BookingService
	userSvc    UserService
	password   security.PasswordEncoder
	log        *slog.Logger
	now        func() time.Time
}

// NewService constructs a Wave 5B Service.
func NewService(
	db *sql.DB,
	repo Repository,
	bookingSvc BookingService,
	userSvc UserService,
	password security.PasswordEncoder,
	opts ...ServiceOption,
) *Service {
	s := &Service{
		db:         db,
		repo:       repo,
		bookingSvc: bookingSvc,
		userSvc:    userSvc,
		password:   password,
		log:        slog.Default(),
		now:        time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// CheckInTicket resolves a scanned QR token/URL (never raw ticket_code), locks bookings FIRST
// then tickets (deadlock-safe against Waves 4/5A), validates lifecycle, and records a SCAN row.
func (s *Service) CheckInTicket(ctx context.Context, rawValue string, staffID int64) (*booking.TicketResponse, error) {
	target, err := s.findTicketFromScanValue(ctx, rawValue)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, domain.NewResourceNotFoundException("Không tìm thấy vé hợp lệ")
	}

	var resp *booking.TicketResponse
	err = database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		now := s.now()

		// Deadlock-safe global lock order: bookings FIRST -> tickets SECOND.
		var lockedBooking *LockedBooking
		if target.BookingID != nil {
			lockedBooking, err = s.repo.LockBookingByID(txCtx, *target.BookingID)
			if err != nil {
				return err
			}
		}

		ticket, err := s.repo.LockTicketByID(txCtx, target.TicketID)
		if err != nil {
			return err
		}
		if ticket == nil {
			return domain.NewResourceNotFoundException("Không tìm thấy vé hợp lệ")
		}

		var currentBookingID *int64
		if ticket.BookingDetailID != nil {
			currentBookingID, err = s.repo.FindBookingDetailBookingID(txCtx, *ticket.BookingDetailID)
			if err != nil {
				return err
			}
		}
		if bookingIDMismatch(target.BookingID, currentBookingID) {
			return domain.NewConflictException("Trạng thái vé vừa thay đổi, vui lòng quét lại")
		}
		if target.BookingID != nil && lockedBooking == nil {
			return domain.NewConflictException("Trạng thái vé vừa thay đổi, vui lòng quét lại")
		}

		staffExists, err := s.repo.UserExistsByID(txCtx, staffID)
		if err != nil {
			return err
		}
		if !staffExists {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Không tìm thấy nhân viên: %d", staffID))
		}

		if ticket.CheckedIn != nil && *ticket.CheckedIn {
			checkedAt := ""
			if ticket.CheckedInAt != nil {
				checkedAt = ticket.CheckedInAt.Format("15:04:05 02/01/2006")
			}
			if checkedAt != "" {
				return domain.NewBusinessException("Vé đã được check-in trước đó lúc " + checkedAt)
			}
			return domain.NewBusinessException("Vé đã được check-in trước đó")
		}
		if ticket.Status != domain.TicketStatusValid {
			return domain.NewBusinessException("Không thể check-in vé với trạng thái: " + string(ticket.Status))
		}
		if lockedBooking == nil {
			return domain.NewBusinessException("Vé không liên kết với đơn đặt vé hợp lệ")
		}
		if lockedBooking.Status != domain.BookingStatusPaid && lockedBooking.Status != domain.BookingStatusCheckedIn {
			return domain.NewBusinessException("Chỉ có thể check-in đơn đặt vé đã thanh toán")
		}

		if lockedBooking.ShowtimeID != nil {
			showtime, err := s.repo.FindShowtimeCheckInfo(txCtx, *lockedBooking.ShowtimeID)
			if err != nil {
				return err
			}
			if showtime != nil {
				if showtime.Status == domain.ShowtimeStatusCancelled {
					return domain.NewBusinessException("Không thể check-in vé cho suất chiếu đã bị hủy")
				}
				if showtime.Status == domain.ShowtimeStatusEnded {
					return domain.NewBusinessException("Không thể check-in vé vì suất chiếu đã kết thúc")
				}
				if showtime.EndTime != nil && showtime.EndTime.Before(now) {
					return domain.NewBusinessException("Không thể check-in vé vì suất chiếu đã kết thúc")
				}
			}
		}

		if err := s.repo.MarkTicketCheckedIn(txCtx, ticket.ID, now); err != nil {
			return err
		}
		if err := s.repo.UpdateBookingStatus(txCtx, lockedBooking.ID, domain.BookingStatusCheckedIn); err != nil {
			return err
		}
		if err := s.repo.InsertTicketScan(txCtx, ticket.ID, staffID, domain.ScanActionScan, now); err != nil {
			return err
		}

		checkedIn := true
		checkedInAt := httpx.FormatTimestamp(now)
		resp = &booking.TicketResponse{
			ID:              ticket.ID,
			BookingDetailID: ticket.BookingDetailID,
			TicketCode:      ticket.TicketCode,
			QRToken:         ticket.QRToken,
			QRURL:           ticket.QRURL,
			Status:          domain.TicketStatusUsed,
			CheckedIn:       &checkedIn,
			CheckedInAt:     &checkedInAt,
			CreatedAt:       formatNullTimestamp(ticket.CreatedAt),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CheckInTicketImage validates uploaded QR image bytes (size <= 5 MiB, magic-byte MIME PNG/JPEG/GIF,
// pre-decode dimensions <= 4096x4096), decodes the QR payload in memory with gozxing, and checks in.
func (s *Service) CheckInTicketImage(ctx context.Context, imageBytes []byte, staffID int64) (*booking.TicketResponse, error) {
	qrText, err := decodeQRImageBytes(imageBytes)
	if err != nil {
		return nil, err
	}
	return s.CheckInTicket(ctx, qrText, staffID)
}

func decodeQRImageBytes(data []byte) (string, error) {
	if len(data) == 0 {
		return "", domain.NewBusinessException(MsgQRImageRequired)
	}
	if len(data) > MaxQRImageBytes {
		return "", newQRImageTooLargeError()
	}

	mime := http.DetectContentType(data)
	if !isSupportedQRImageMIME(mime) {
		return "", domain.NewBusinessException(MsgQRImageUnsupportedFormat)
	}

	// Bomb prevention: inspect image dimensions from headers BEFORE full pixel decode.
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", domain.NewBusinessException(MsgQRImageInvalid)
	}
	if !isSupportedQRImageFormat(format) {
		return "", domain.NewBusinessException(MsgQRImageUnsupportedFormat)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > MaxQRImageDimension || cfg.Height > MaxQRImageDimension {
		return "", domain.NewBusinessException(MsgQRImageDimensionsExceeded)
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", domain.NewBusinessException(MsgQRImageInvalid)
	}
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return "", domain.NewBusinessException(MsgQRImageInvalid)
	}
	result, err := qrcode.NewQRCodeReader().Decode(bmp, nil)
	if err != nil {
		var readerErr gozxing.ReaderException
		if errors.As(err, &readerErr) {
			return "", domain.NewBusinessException(MsgQRCodeNotFoundInImage)
		}
		return "", domain.NewBusinessException(MsgQRCodeNotFoundInImage)
	}
	if result == nil || strings.TrimSpace(result.GetText()) == "" {
		return "", domain.NewBusinessException(MsgQRCodeNotFoundInImage)
	}
	return result.GetText(), nil
}

func isSupportedQRImageMIME(mime string) bool {
	switch mime {
	case "image/png", "image/jpeg", "image/gif":
		return true
	default:
		return false
	}
}

func isSupportedQRImageFormat(format string) bool {
	switch strings.ToLower(format) {
	case "png", "jpeg", "gif":
		return true
	default:
		return false
	}
}

// findTicketFromScanValue searches qr_token -> qr_url -> URL query params (ticketCode+qrToken or qrToken).
// SECURITY INVARIANT: NEVER looks up by bare ticket_code alone.
func (s *Service) findTicketFromScanValue(ctx context.Context, rawValue string) (*TicketScanTarget, error) {
	value := strings.TrimSpace(rawValue)
	if value == "" {
		return nil, nil
	}

	if target, err := s.repo.FindTicketByQRToken(ctx, value); err != nil {
		return nil, err
	} else if target != nil {
		return target, nil
	}

	if target, err := s.repo.FindTicketByQRURL(ctx, value); err != nil {
		return nil, err
	} else if target != nil {
		return target, nil
	}

	parsed, err := url.Parse(value)
	if err != nil {
		return nil, nil
	}
	params := parsed.Query()
	ticketCode := strings.TrimSpace(params.Get("ticketCode"))
	qrToken := strings.TrimSpace(params.Get("qrToken"))
	if ticketCode != "" && qrToken != "" {
		return s.repo.FindTicketByCodeAndQRToken(ctx, ticketCode, qrToken)
	}
	if qrToken != "" {
		return s.repo.FindTicketByQRToken(ctx, qrToken)
	}
	return nil, nil
}

// CreateCounterBooking delegates counter POS booking creation to booking.Service,
// using the shared walk-in customer account when req.UserID is omitted/null.
func (s *Service) CreateCounterBooking(ctx context.Context, req *booking.BookingRequest) (*booking.BookingResponse, error) {
	if req == nil {
		return nil, &httpx.ValidationError{Errors: []string{"request body is required"}}
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}

	var effectiveUserID int64
	if req.UserID != nil {
		if s.userSvc != nil {
			targetUser, err := s.userSvc.GetUserByID(ctx, *req.UserID)
			if err != nil {
				return nil, err
			}
			if targetUser.Role != nil {
				upper := strings.ToUpper(strings.TrimSpace(*targetUser.Role))
				if upper == "ROLE_ADMIN" || upper == "ROLE_STAFF" {
					return nil, domain.NewForbiddenException("Không thể tạo đơn đặt vé tại quầy thay mặt tài khoản ADMIN hoặc STAFF")
				}
			}
		}
		effectiveUserID = *req.UserID
	} else {
		walkInID, err := s.GetOrCreateWalkInCustomer(ctx)
		if err != nil {
			return nil, err
		}
		effectiveUserID = walkInID
	}
	return s.bookingSvc.CreateBooking(ctx, effectiveUserID, *req.ShowtimeID, req.SeatIDValues())
}

// GetOrCreateWalkInCustomer returns the existing walkin@cinemahub.local user ID or creates it
// with ROLE_USER, is_active=true, auth_provider='LOCAL', and a random UUID v4 bcrypt hash.
// Handles concurrent first-time creation races via rollback + post-tx re-query on MySQL 1062.
func (s *Service) GetOrCreateWalkInCustomer(ctx context.Context) (int64, error) {
	existingID, err := s.repo.FindUserIDByEmail(ctx, WalkInEmail)
	if err != nil {
		return 0, err
	}
	if existingID != nil {
		return *existingID, nil
	}

	var createdID int64
	err = database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		idPtr, err := s.repo.FindUserIDByEmail(txCtx, WalkInEmail)
		if err != nil {
			return err
		}
		if idPtr != nil {
			createdID = *idPtr
			return nil
		}

		role, err := s.ensureRoleUser(txCtx)
		if err != nil {
			return err
		}
		if s.password == nil {
			return errors.New("password encoder is not configured")
		}
		rawPwd, err := generateUUIDv4()
		if err != nil {
			return err
		}
		hash, err := s.password.Hash(rawPwd)
		if err != nil {
			return err
		}
		userID, err := s.repo.CreateWalkInUser(txCtx, WalkInEmail, WalkInFullName, hash, s.now())
		if err != nil {
			return err
		}
		if err := s.repo.AssignUserRole(txCtx, userID, role.ID); err != nil {
			return err
		}
		createdID = userID
		return nil
	})
	if err != nil {
		if isMySQLDuplicateEntry(err) {
			// Rollback already completed; re-query outside the failed transaction.
			retryID, retryErr := s.repo.FindUserIDByEmail(ctx, WalkInEmail)
			if retryErr != nil {
				return 0, retryErr
			}
			if retryID != nil {
				return *retryID, nil
			}
		}
		return 0, err
	}
	return createdID, nil
}

func (s *Service) ensureRoleUser(ctx context.Context) (RoleRecord, error) {
	role, err := s.repo.FindRoleBySlug(ctx, defaultRoleUserSlug)
	if err != nil {
		return RoleRecord{}, err
	}
	if role != nil {
		return *role, nil
	}
	roleID, err := s.repo.CreateRole(ctx, defaultRoleUserName, defaultRoleUserSlug)
	if err != nil {
		if isMySQLDuplicateEntry(err) {
			role, retryErr := s.repo.FindRoleBySlug(ctx, defaultRoleUserSlug)
			if retryErr != nil {
				return RoleRecord{}, retryErr
			}
			if role != nil {
				return *role, nil
			}
		}
		return RoleRecord{}, err
	}
	return RoleRecord{ID: roleID, Name: defaultRoleUserName, Slug: defaultRoleUserSlug}, nil
}

// AddComboToBooking locks bookings FIRST then concessions (global lock order), decrements stock,
// inserts booking_concessions with authoritative DB unit_price, updates totals with overflow checks,
// and returns the refreshed BookingResponse after commit.
func (s *Service) AddComboToBooking(ctx context.Context, bookingID, concessionID int64, quantity int) (*booking.BookingResponse, error) {
	if quantity <= 0 {
		return nil, domain.NewBusinessException("Combo quantity must be greater than 0")
	}
	if quantity > MaxComboQuantity {
		return nil, domain.NewBusinessException("Combo quantity exceeds maximum allowed per request")
	}

	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		b, err := s.repo.LockBookingByID(txCtx, bookingID)
		if err != nil {
			return err
		}
		if b == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Booking not found: %d", bookingID))
		}
		if b.Status != domain.BookingStatusPending && b.Status != domain.BookingStatusConfirmed {
			return domain.NewBusinessException("Combos can only be added to pending or confirmed bookings")
		}
		if !b.ExpiresAt.IsZero() && !b.ExpiresAt.After(s.now()) {
			return domain.NewBusinessException("Cannot add combo to an expired booking")
		}
		if (b.DiscountAmount != nil && *b.DiscountAmount > 0) || b.PointsUsed > 0 {
			return domain.NewBusinessException("Không thể thêm combo sau khi đơn đã áp dụng mã giảm giá hoặc đổi điểm thưởng")
		}

		c, err := s.repo.LockConcessionByID(txCtx, concessionID)
		if err != nil {
			return err
		}
		if c == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Combo not found: %d", concessionID))
		}
		if c.IsActive == nil || !*c.IsActive {
			return domain.NewBusinessException("Combo is no longer available: " + c.Name)
		}
		if c.Stock < quantity {
			return domain.NewBusinessException("Combo hết hàng: " + c.Name)
		}
		if c.Price < 0 {
			return domain.NewBusinessException("Calculated amount overflows supported range")
		}

		added, ok := mulInt64Checked(c.Price, int64(quantity))
		if !ok {
			return domain.NewBusinessException("Calculated amount overflows supported range")
		}
		currentFood := int64(0)
		if b.SubtotalFood != nil {
			currentFood = *b.SubtotalFood
		}
		nextFood, ok := addInt64Checked(currentFood, added)
		if !ok {
			return domain.NewBusinessException("Calculated amount overflows supported range")
		}
		ticketSubtotal := int64(0)
		if b.SubtotalTicket != nil {
			ticketSubtotal = *b.SubtotalTicket
		}
		promoDiscount := int64(0)
		if b.DiscountAmount != nil {
			promoDiscount = *b.DiscountAmount
		}
		pointsDiscount := int64(0)
		if b.PointsDiscount != nil {
			pointsDiscount = *b.PointsDiscount
		}
		baseTotal, ok := addInt64Checked(ticketSubtotal, nextFood)
		if !ok {
			return domain.NewBusinessException("Calculated amount overflows supported range")
		}
		nextFinal := max(int64(0), baseTotal-promoDiscount-pointsDiscount)

		if err := s.repo.DecrementConcessionStock(txCtx, c.ID, quantity); err != nil {
			return err
		}
		if err := s.repo.InsertBookingConcession(txCtx, b.ID, c.ID, quantity, c.Price); err != nil {
			return err
		}
		if err := s.repo.UpdateBookingTotals(txCtx, b.ID, nextFood, nextFinal); err != nil {
			return err
		}
		if nextFinal != b.FinalAmount {
			return s.repo.FailPendingPaymentsByBookingID(txCtx, b.ID, s.now())
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.bookingSvc.GetBookingByID(ctx, bookingID)
}

// SearchCustomers returns non-ADMIN, non-STAFF users matching query (case-insensitive substring on full_name/email/phone).
func (s *Service) SearchCustomers(ctx context.Context, query string) ([]adminops.UserResponse, error) {
	rows, err := s.repo.SearchCustomers(ctx, query)
	if err != nil {
		return nil, err
	}
	out := make([]adminops.UserResponse, 0, len(rows))
	for _, row := range rows {
		if hasElevatedRole(row.Roles) {
			continue
		}
		out = append(out, toUserResponse(row))
	}
	return out, nil
}

// QuickCreateCustomer sanitizes role_id=nil, forces is_active=true, and generates a random UUID v4
// password when omitted/blank before delegating to adminops.Service.CreateUser (ROLE_USER only).
func (s *Service) QuickCreateCustomer(ctx context.Context, req adminops.UserRequest) (adminops.UserResponse, error) {
	sanitized := req
	if sanitized.Password == nil || strings.TrimSpace(*sanitized.Password) == "" {
		pwd, err := generateUUIDv4()
		if err != nil {
			return adminops.UserResponse{}, err
		}
		sanitized.Password = &pwd
	}
	sanitized.RoleID = nil
	active := true
	sanitized.IsActive = &active
	return s.userSvc.CreateUser(ctx, sanitized)
}

func hasElevatedRole(roles []RoleRecord) bool {
	for _, role := range roles {
		if strings.EqualFold(role.Slug, "ROLE_ADMIN") || strings.EqualFold(role.Slug, "ROLE_STAFF") {
			return true
		}
	}
	return false
}

func toUserResponse(rec UserRecord) adminops.UserResponse {
	var (
		roleID   *int
		roleSlug *string
	)
	if len(rec.Roles) > 0 {
		id := rec.Roles[0].ID
		slug := rec.Roles[0].Slug
		roleID = &id
		roleSlug = &slug
	}
	var dob *string
	if rec.DateOfBirth != nil {
		s := rec.DateOfBirth.Format("2006-01-02")
		dob = &s
	}
	return adminops.UserResponse{
		ID:              rec.ID,
		Email:           rec.Email,
		Phone:           rec.Phone,
		FullName:        rec.FullName,
		AvatarURL:       rec.AvatarURL,
		DateOfBirth:     dob,
		Gender:          rec.Gender,
		RoleID:          roleID,
		IsActive:        rec.IsActive,
		EmailVerifiedAt: formatNullTimestamp(rec.EmailVerifiedAt),
		LastLoginAt:     formatNullTimestamp(rec.LastLoginAt),
		CreatedAt:       formatNullTimestamp(rec.CreatedAt),
		UpdatedAt:       formatNullTimestamp(rec.UpdatedAt),
		Role:            roleSlug,
	}
}

func formatNullTimestamp(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := httpx.FormatTimestamp(*t)
	return &s
}

func bookingIDMismatch(expected, actual *int64) bool {
	if expected == nil && actual == nil {
		return false
	}
	if expected == nil || actual == nil {
		return true
	}
	return *expected != *actual
}

func mulInt64Checked(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	if a > 0 && b > 0 && a > math.MaxInt64/b {
		return 0, false
	}
	if a < 0 || b < 0 {
		return 0, false
	}
	return a * b, true
}

func addInt64Checked(a, b int64) (int64, bool) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, false
	}
	if b < 0 && a < math.MinInt64-b {
		return 0, false
	}
	return a + b, true
}

func isMySQLDuplicateEntry(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlErrDuplicateEntry
}

func generateUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate uuid: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
