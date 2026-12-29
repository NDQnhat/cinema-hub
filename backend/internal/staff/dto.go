package staff

import (
	"context"
	"time"

	"cinema-hub-backend-go/internal/adminops"
	"cinema-hub-backend-go/internal/booking"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/payment"
)

const (
	// WalkInEmail identifies the shared counter walk-in customer record.
	WalkInEmail = "walkin@cinemahub.local"
	// WalkInFullName matches UserServiceImpl.getOrCreateWalkInCustomer verbatim.
	WalkInFullName = "Khách vãng lai (Tại quầy)"

	defaultRoleUserSlug = "ROLE_USER"
	defaultRoleUserName = "Customer"

	// MaxComboQuantity mirrors ComboServiceImpl.addComboToBookingInternal per-request cap.
	MaxComboQuantity = 50

	// MaxQRImageBytes caps uploaded QR image payloads at 5 MiB.
	MaxQRImageBytes = 5 << 20
	// MaxQRImageEnvelopeBytes caps total multipart request body size at 6 MiB (5 MiB image + framing overhead).
	MaxQRImageEnvelopeBytes = MaxQRImageBytes + (1 << 20)
	// MaxQRImageDimension caps uploaded QR image width and height before full decode to block decompression bombs.
	MaxQRImageDimension = 4096

	// Exact error messages preserved from Java controllers/services.
	MsgQRImageRequired           = "QR image is required"
	MsgQRImageTooLarge           = "QR image exceeds maximum allowed size of 5MB"
	MsgQRImageUnsupportedFormat  = "Uploaded file is not a supported image format"
	MsgQRImageInvalid            = "Uploaded file is not a valid image"
	MsgQRImageDimensionsExceeded = "QR image dimensions exceed maximum allowed limits"
	MsgQRCodeNotFoundInImage     = "No QR code found in uploaded image"
	MsgStaffBookingRefundBlocked = "Chỉ ADMIN mới có quyền hoàn tiền đơn đặt vé"
	MsgStaffPaymentRefundBlocked = "Chỉ ADMIN mới có quyền hoàn tiền"
)

// BookingService abstracts the reused booking.Service methods needed by Wave 5B.
type BookingService interface {
	GetAllBookings(ctx context.Context) ([]booking.BookingResponse, error)
	GetBookingByID(ctx context.Context, id int64) (*booking.BookingResponse, error)
	CreateBooking(ctx context.Context, userID, showtimeID int64, seatIDs []int64) (*booking.BookingResponse, error)
	UpdateBookingStatusByStaff(ctx context.Context, bookingID int64, status *domain.BookingStatus) error
}

// PaymentService abstracts the reused payment.PaymentService methods needed by Wave 5B.
type PaymentService interface {
	GetAllPayments(ctx context.Context) ([]payment.PaymentResponse, error)
	GetPaymentByID(ctx context.Context, id int64) (*payment.PaymentResponse, error)
	GetPaymentsByBookingID(ctx context.Context, bookingID int64) ([]payment.PaymentResponse, error)
	CreateStaffCounterPayment(ctx context.Context, req *payment.PaymentRequest) (*payment.PaymentResponse, error)
	UpdateStaffCounterPayment(ctx context.Context, id int64, req *payment.PaymentRequest) (*payment.PaymentResponse, error)
}

// UserService abstracts the reused adminops.Service methods needed by Wave 5B.
type UserService interface {
	GetUserByID(ctx context.Context, id int64) (adminops.UserResponse, error)
	CreateUser(ctx context.Context, req adminops.UserRequest) (adminops.UserResponse, error)
}

// TicketScanTarget holds unlocked ticket lookup IDs so transactions lock bookings BEFORE tickets.
type TicketScanTarget struct {
	TicketID  int64
	BookingID *int64
}

// LockedBooking captures the subset of bookings columns locked via FOR UPDATE in Wave 5B.
type LockedBooking struct {
	ID             int64
	ShowtimeID     *int64
	Status         domain.BookingStatus
	SubtotalTicket *int64
	SubtotalFood   *int64
	DiscountAmount *int64
	PointsUsed     int
	PointsDiscount *int64
	FinalAmount    int64
	ExpiresAt      time.Time
}

// LockedTicket captures the subset of tickets columns locked via FOR UPDATE during check-in.
type LockedTicket struct {
	ID              int64
	BookingDetailID *int64
	TicketCode      string
	QRToken         string
	QRURL           *string
	Status          domain.TicketStatus
	CheckedIn       *bool
	CheckedInAt     *time.Time
	CreatedAt       *time.Time
}

// ShowtimeCheckInfo holds showtime status and end_time read during ticket check-in.
type ShowtimeCheckInfo struct {
	Status  domain.ShowtimeStatus
	EndTime *time.Time
}

// LockedConcession captures concessions columns locked via FOR UPDATE when adding counter combos.
type LockedConcession struct {
	ID       int64
	Name     string
	Price    int64
	Stock    int
	IsActive *bool
}

// RoleRecord maps rows in roles.
type RoleRecord struct {
	ID   int
	Name string
	Slug string
}

// UserRecord maps joined users + roles rows for customer search without exposing password_hash or provider_id.
type UserRecord struct {
	ID              int64
	Email           string
	Phone           *string
	FullName        string
	AvatarURL       *string
	DateOfBirth     *time.Time
	Gender          *domain.Gender
	IsActive        *bool
	EmailVerifiedAt *time.Time
	LastLoginAt     *time.Time
	CreatedAt       *time.Time
	UpdatedAt       *time.Time
	Roles           []RoleRecord
}

func newQRImageTooLargeError() error {
	return domain.NewBusinessException(MsgQRImageTooLarge)
}
