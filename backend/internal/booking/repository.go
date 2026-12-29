package booking

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
)

type queryExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// UserRecord holds minimal user fields required for bookings, emails, and notifications.
type UserRecord struct {
	ID       int64
	Email    string
	FullName string
	IsActive *bool
}

// RoomRecord holds room metadata needed for lazy seat map init and pricing.
type RoomRecord struct {
	ID         int64
	CinemaID   *int64
	CinemaName *string
	Name       *string
	RoomType   *string
}

// SeatRecord holds seat metadata for room initialization and locking enrichment.
type SeatRecord struct {
	ID         int64
	RoomID     int64
	Row        string
	SeatNumber int
	SeatTypeID *int64
	SeatType   *string
	ExtraPrice int64
	IsActive   *bool
	IsDeleted  bool
}

// ShowtimeRecord holds showtime metadata joined with movie, room, and cinema.
type ShowtimeRecord struct {
	ID          int64
	MovieID     *int64
	MovieTitle  *string
	MoviePoster *string
	RoomID      *int64
	RoomName    *string
	RoomType    *string
	CinemaID    *int64
	CinemaName  *string
	StartTime   *time.Time
	BasePrice   int64
	Status      domain.ShowtimeStatus
}

// ShowtimeSeatRecord represents showtime_seats joined with seats & seat_types metadata.
type ShowtimeSeatRecord struct {
	ID            int64
	ShowtimeID    int64
	SeatID        int64
	Status        domain.ShowtimeSeatStatus
	Price         int64
	HeldBy        *int64
	HeldUntil     *time.Time
	BookedAt      *time.Time
	HasSeat       bool
	SeatRoomID    int64
	SeatRow       string
	SeatNumber    int
	SeatTypeID    *int64
	SeatTypeName  *string
	SeatExtra     int64
	SeatIsActive  *bool
	SeatIsDeleted bool
}

// NewShowtimeSeat represents a row to bulk-insert into showtime_seats.
type NewShowtimeSeat struct {
	ShowtimeID int64
	SeatID     int64
	Status     domain.ShowtimeSeatStatus
	Price      int64
}

// BookingRecord represents a booking row plus optional eagerly loaded relations.
type BookingRecord struct {
	ID             int64
	BookingCode    string
	UserID         *int64
	ShowtimeID     *int64
	SubtotalTicket int64
	SubtotalFood   *int64
	DiscountAmount *int64
	FinalAmount    int64
	Status         domain.BookingStatus
	ExpiresAt      time.Time
	CreatedAt      *time.Time
	PointsUsed     int
	PointsDiscount int64

	// Joined display fields (optional depending on query).
	UserFullName      *string
	UserEmail         *string
	MovieID           *int64
	MovieTitle        *string
	MoviePoster       *string
	CinemaID          *int64
	CinemaName        *string
	RoomID            *int64
	RoomName          *string
	ShowtimeStartTime *time.Time
}

// BookingDetailRecord represents booking_details joined with showtime_seats and seats.
type BookingDetailRecord struct {
	ID             int64
	BookingID      int64
	ShowtimeSeatID int64
	TicketPrice    int64
	CreatedAt      *time.Time
	SeatRow        string
	SeatNumber     int
}

// TicketRecord represents a row in tickets.
type TicketRecord struct {
	ID              int64
	BookingID       int64
	BookingDetailID *int64
	TicketCode      string
	QRToken         string
	QRURL           *string
	Status          domain.TicketStatus
	CheckedIn       *bool
	CheckedInAt     *time.Time
	CreatedAt       *time.Time
}

// PaymentRecord represents a row in payments.
type PaymentRecord struct {
	ID              int64
	BookingID       int64
	Provider        domain.PaymentProvider
	TransactionCode *string
	Amount          int64
	Status          domain.PaymentStatus
	PaidAt          *time.Time
	RawResponse     *string
	CreatedAt       *time.Time
	UpdatedAt       *time.Time
}

// PromotionUsageRecord represents a row in promotion_usages.
type PromotionUsageRecord struct {
	ID          int64
	BookingID   int64
	PromotionID int64
}

// BookingConcessionRecord represents booking_concessions joined with concessions.
type BookingConcessionRecord struct {
	ID           int64
	BookingID    int64
	ConcessionID *int64
	ComboName    *string
	Quantity     int
	UnitPrice    int64
}

// ConcessionStockRecord represents a locked row in concessions.
type ConcessionStockRecord struct {
	ID    int64
	Stock int
}

// LoyaltyProfileRecord represents a row in loyalty_points.
type LoyaltyProfileRecord struct {
	UserID        int64
	CurrentPoints int
	TotalEarned   int
	TotalSpend    int64
	TotalTickets  int
	Tier          domain.LoyaltyTier
	UpdatedAt     *time.Time
}

// PointLogRecord represents a row in point_logs.
type PointLogRecord struct {
	UserID       int64
	BookingID    *int64
	ChangeAmount int
	ActionType   domain.PointActionType
	Reason       string
	CreatedAt    time.Time
}

// RefundRequestRecord represents a row in refund_requests with joined display fields.
type RefundRequestRecord struct {
	ID                  int64
	BookingID           *int64
	BookingCode         *string
	MovieTitle          *string
	ShowtimeStartTime   *time.Time
	UserID              *int64
	UserFullName        *string
	UserEmail           *string
	PaymentID           *int64
	Amount              int64
	Reason              string
	Status              domain.RefundRequestStatus
	AdminNote           *string
	ReviewedByID        *int64
	ReviewedByName      *string
	ReviewedAt          *time.Time
	CreatedAt           time.Time
	BankBIN             *string
	BankName            *string
	BankShortName       *string
	BankLogoURL         *string
	BankAccountNo       *string
	BankAccountName     *string
	ProofPublicID       *string
	ProofFormat         *string
	ProofUploadedAt     *time.Time
	RejectionReasonCode *string
	UpdatedAt           *time.Time
}

// NotificationRecord represents a row in notifications.
type NotificationRecord struct {
	ID        int64
	UserID    *int64
	Title     string
	Message   string
	Type      domain.NotificationType
	Metadata  *string
	IsRead    *bool
	CreatedAt *time.Time
}

// UpcomingBookingRecord holds fields needed by sendUpcomingShowtimeReminders.
type UpcomingBookingRecord struct {
	BookingID   int64
	BookingCode string
	UserID      *int64
	StartTime   *time.Time
	MovieTitle  *string
	RoomName    *string
	CinemaName  *string
}

// Repository defines all parameterized SQL operations required by Wave 4.
type Repository interface {
	FindUserByID(ctx context.Context, id int64) (*UserRecord, error)
	FindShowtimeWithDetails(ctx context.Context, id int64) (*ShowtimeRecord, error)
	LockActiveRoom(ctx context.Context, roomID int64) (*RoomRecord, error)
	ListActiveRoomSeats(ctx context.Context, roomID int64) ([]SeatRecord, error)
	FindPriceSurcharge(ctx context.Context, dayType domain.PriceDayType, timeSlot domain.TimeSlot, seatTypeID int64, hallTypeDB string) (int64, error)

	FindShowtimeSeatsWithDetails(ctx context.Context, showtimeID int64) ([]ShowtimeSeatRecord, error)
	InsertShowtimeSeats(ctx context.Context, rows []NewShowtimeSeat) error
	LockShowtimeSeatsBySeatIDs(ctx context.Context, showtimeID int64, seatIDs []int64) ([]ShowtimeSeatRecord, error)
	LockShowtimeSeatsByIDs(ctx context.Context, ids []int64) ([]ShowtimeSeatRecord, error)
	LockExpiredHeldSeats(ctx context.Context, now time.Time) ([]ShowtimeSeatRecord, error)
	UpdateShowtimeSeats(ctx context.Context, seats []ShowtimeSeatRecord) error
	ReleaseSeatsByIDs(ctx context.Context, ids []int64) error
	MarkSeatsBookedByIDs(ctx context.Context, ids []int64, bookedAt time.Time) error

	InsertBooking(ctx context.Context, b *BookingRecord) (int64, error)
	UpdateBookingStatus(ctx context.Context, id int64, status domain.BookingStatus) error
	UpdateBookingPoints(ctx context.Context, id int64, pointsUsed int, pointsDiscount int64) error
	DeleteBookingByID(ctx context.Context, id int64) error
	LockBookingByID(ctx context.Context, id int64) (*BookingRecord, error)
	FindBookingByIDWithDetails(ctx context.Context, id int64) (*BookingRecord, error)
	FindAllBookingsWithDetails(ctx context.Context) ([]BookingRecord, error)
	FindBookingsByUserIDWithDetails(ctx context.Context, userID int64) ([]BookingRecord, error)
	FindExpiredBookingIDs(ctx context.Context, now time.Time) ([]int64, error)
	FindUpcomingPaidBookings(ctx context.Context, start, end time.Time) ([]UpcomingBookingRecord, error)

	InsertBookingDetail(ctx context.Context, d *BookingDetailRecord) (int64, error)
	FindBookingDetailsByBookingID(ctx context.Context, bookingID int64) ([]BookingDetailRecord, error)
	FindBookingDetailsByBookingIDs(ctx context.Context, bookingIDs []int64) ([]BookingDetailRecord, error)
	DeleteBookingDetailsByBookingID(ctx context.Context, bookingID int64) error
	ExistsActiveBookingForSeatExcl(ctx context.Context, showtimeSeatID, excludeBookingID int64, now time.Time) (bool, error)

	FindTicketsByBookingID(ctx context.Context, bookingID int64) ([]TicketRecord, error)
	FindTicketsByBookingIDs(ctx context.Context, bookingIDs []int64) ([]TicketRecord, error)
	ExistsTicketByBookingDetailID(ctx context.Context, bookingDetailID int64) (bool, error)
	InsertTicket(ctx context.Context, t *TicketRecord) (int64, error)
	UpdateTicketStatus(ctx context.Context, id int64, status domain.TicketStatus) error

	FindPaymentsByBookingID(ctx context.Context, bookingID int64) ([]PaymentRecord, error)
	FindPaymentBookingID(ctx context.Context, id int64) (*int64, error)
	LockPaymentByID(ctx context.Context, id int64) (*PaymentRecord, error)
	UpdatePayment(ctx context.Context, p *PaymentRecord) error

	FindPromotionUsagesByBookingID(ctx context.Context, bookingID int64) ([]PromotionUsageRecord, error)
	DecrementPromotionUsedCount(ctx context.Context, promotionID int64) error
	DeletePromotionUsagesByBookingID(ctx context.Context, bookingID int64) error

	FindBookingConcessionsByBookingID(ctx context.Context, bookingID int64) ([]BookingConcessionRecord, error)
	FindBookingConcessionsByBookingIDs(ctx context.Context, bookingIDs []int64) ([]BookingConcessionRecord, error)
	LockConcessionsByIDs(ctx context.Context, ids []int64) ([]ConcessionStockRecord, error)
	IncrementConcessionStock(ctx context.Context, id int64, qty int) error
	DeleteBookingConcessionsByBookingID(ctx context.Context, bookingID int64) error

	FindLoyaltyConfig(ctx context.Context) (*LoyaltyConfigRecord, error)
	InsertDefaultLoyaltyConfig(ctx context.Context, cfg LoyaltyConfigRecord, now time.Time) error
	LockLoyaltyProfile(ctx context.Context, userID int64) (*LoyaltyProfileRecord, error)
	InsertLoyaltyProfile(ctx context.Context, p LoyaltyProfileRecord) error
	UpdateLoyaltyProfile(ctx context.Context, p LoyaltyProfileRecord) error
	ExistsPointLogByBookingAndAction(ctx context.Context, bookingID int64, action domain.PointActionType) (bool, error)
	SumPointLogsByBookingAndAction(ctx context.Context, bookingID int64, action domain.PointActionType) (int, error)
	InsertPointLog(ctx context.Context, entry PointLogRecord) error

	ExistsActiveRefundRequest(ctx context.Context, bookingID int64) (bool, error)
	InsertRefundRequest(ctx context.Context, req *RefundRequestRecord) (int64, error)
	UpdateRefundRequestForResubmit(ctx context.Context, req *RefundRequestRecord) error
	FindLatestRefundRequestByBookingID(ctx context.Context, bookingID int64) (*RefundRequestRecord, error)

	InsertNotification(ctx context.Context, n *NotificationRecord) (int64, error)
	FindNotificationByID(ctx context.Context, id int64) (*NotificationRecord, error)
	ListNotificationsByUserID(ctx context.Context, userID int64, limit, offset int) ([]NotificationRecord, error)
	CountUnreadNotifications(ctx context.Context, userID int64) (int64, error)
	MarkNotificationRead(ctx context.Context, id int64) error
	MarkAllNotificationsRead(ctx context.Context, userID int64) (int64, error)
	DeleteNotification(ctx context.Context, id int64) error
	ExistsReminderForBooking(ctx context.Context, userID, bookingID int64) (bool, error)
}

// SQLRepository implements Repository using database/sql and parameterized queries only.
type SQLRepository struct {
	db *sql.DB
}

// NewSQLRepository creates a SQLRepository backed by db.
func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

func (r *SQLRepository) q(ctx context.Context) queryExecer {
	if tx, ok := database.TxFromContext(ctx); ok {
		return tx
	}
	return r.db
}

func (r *SQLRepository) FindUserByID(ctx context.Context, id int64) (*UserRecord, error) {
	const query = `SELECT id, email, full_name, is_active FROM users WHERE id = ?`
	var (
		u        UserRecord
		isActive any
	)
	err := r.q(ctx).QueryRowContext(ctx, query, id).Scan(&u.ID, &u.Email, &u.FullName, &isActive)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	activePtr, err := scanNullableBitBool(isActive)
	if err != nil {
		return nil, fmt.Errorf("parse users.is_active: %w", err)
	}
	u.IsActive = activePtr
	return &u, nil
}

func (r *SQLRepository) FindShowtimeWithDetails(ctx context.Context, id int64) (*ShowtimeRecord, error) {
	const query = `
		SELECT st.id, st.movie_id, m.title, m.poster_url,
		       st.room_id, rm.name, rm.room_type,
		       rm.cinema_id, c.name,
		       st.start_time, st.base_price, st.status
		FROM showtimes st
		LEFT JOIN movies m ON m.id = st.movie_id
		LEFT JOIN rooms rm ON rm.id = st.room_id
		LEFT JOIN cinemas c ON c.id = rm.cinema_id
		WHERE st.id = ?`
	var (
		rec         ShowtimeRecord
		movieID     sql.NullInt64
		movieTitle  sql.NullString
		moviePoster sql.NullString
		roomID      sql.NullInt64
		roomName    sql.NullString
		roomType    sql.NullString
		cinemaID    sql.NullInt64
		cinemaName  sql.NullString
		startTime   sql.NullTime
		baseRaw     any
		statusRaw   sql.NullString
	)
	err := r.q(ctx).QueryRowContext(ctx, query, id).Scan(
		&rec.ID, &movieID, &movieTitle, &moviePoster,
		&roomID, &roomName, &roomType,
		&cinemaID, &cinemaName,
		&startTime, &baseRaw, &statusRaw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rec.MovieID = nullInt64Ptr(movieID)
	rec.MovieTitle = nullStringPtr(movieTitle)
	rec.MoviePoster = nullStringPtr(moviePoster)
	rec.RoomID = nullInt64Ptr(roomID)
	rec.RoomName = nullStringPtr(roomName)
	rec.RoomType = nullStringPtr(roomType)
	rec.CinemaID = nullInt64Ptr(cinemaID)
	rec.CinemaName = nullStringPtr(cinemaName)
	rec.StartTime = nullTimePtr(startTime)
	basePrice, err := parseDecimalVND(baseRaw)
	if err != nil {
		return nil, fmt.Errorf("parse showtime base_price: %w", err)
	}
	rec.BasePrice = basePrice
	if statusRaw.Valid {
		parsed, err := domain.ParseShowtimeStatus(statusRaw.String)
		if err != nil {
			return nil, fmt.Errorf("parse showtime status: %w", err)
		}
		rec.Status = parsed
	}
	return &rec, nil
}

func (r *SQLRepository) LockActiveRoom(ctx context.Context, roomID int64) (*RoomRecord, error) {
	const query = `SELECT id, cinema_id, name, room_type FROM rooms WHERE id = ? AND is_deleted = b'0' FOR UPDATE`
	var (
		rec      RoomRecord
		cinemaID sql.NullInt64
		name     sql.NullString
		roomType sql.NullString
	)
	err := r.q(ctx).QueryRowContext(ctx, query, roomID).Scan(&rec.ID, &cinemaID, &name, &roomType)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rec.CinemaID = nullInt64Ptr(cinemaID)
	rec.Name = nullStringPtr(name)
	rec.RoomType = nullStringPtr(roomType)
	return &rec, nil
}

func (r *SQLRepository) ListActiveRoomSeats(ctx context.Context, roomID int64) ([]SeatRecord, error) {
	const query = `
		SELECT s.id, s.room_id, s.seat_row, s.seat_number, s.seat_type_id,
		       st.name, st.extra_price, s.is_active, s.is_deleted
		FROM seats s
		LEFT JOIN seat_types st ON st.id = s.seat_type_id
		WHERE s.room_id = ? AND s.is_deleted = b'0' AND (s.is_active IS NULL OR s.is_active != b'0')
		ORDER BY s.seat_row ASC, s.seat_number ASC`
	rows, err := r.q(ctx).QueryContext(ctx, query, roomID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []SeatRecord
	for rows.Next() {
		var (
			rec        SeatRecord
			seatTypeID sql.NullInt64
			seatType   sql.NullString
			extraRaw   any
			isActive   any
			isDeleted  any
		)
		if err := rows.Scan(&rec.ID, &rec.RoomID, &rec.Row, &rec.SeatNumber, &seatTypeID, &seatType, &extraRaw, &isActive, &isDeleted); err != nil {
			return nil, err
		}
		rec.SeatTypeID = nullInt64Ptr(seatTypeID)
		rec.SeatType = nullStringPtr(seatType)
		extra, err := parseDecimalVND(extraRaw)
		if err != nil {
			return nil, fmt.Errorf("parse seat_type extra_price: %w", err)
		}
		rec.ExtraPrice = extra
		activePtr, err := scanNullableBitBool(isActive)
		if err != nil {
			return nil, fmt.Errorf("parse seats.is_active: %w", err)
		}
		rec.IsActive = activePtr
		delPtr, err := scanNullableBitBool(isDeleted)
		if err != nil {
			return nil, fmt.Errorf("parse seats.is_deleted: %w", err)
		}
		rec.IsDeleted = delPtr != nil && *delPtr
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) FindPriceSurcharge(
	ctx context.Context,
	dayType domain.PriceDayType,
	timeSlot domain.TimeSlot,
	seatTypeID int64,
	hallTypeDB string,
) (int64, error) {
	const query = `SELECT surcharge_amount FROM price_configs WHERE day_type = ? AND time_slot = ? AND seat_type_id = ? AND hall_type = ? LIMIT 1`
	var raw any
	err := r.q(ctx).QueryRowContext(ctx, query, string(dayType), string(timeSlot), seatTypeID, hallTypeDB).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return parseDecimalVND(raw)
}

func (r *SQLRepository) FindShowtimeSeatsWithDetails(ctx context.Context, showtimeID int64) ([]ShowtimeSeatRecord, error) {
	const query = `
		SELECT ss.id, ss.showtime_id, ss.seat_id, ss.status, ss.price,
		       ss.held_by, ss.held_until, ss.booked_at,
		       s.id, s.room_id, s.seat_row, s.seat_number, s.is_active, s.is_deleted,
		       st.id, st.name, st.extra_price
		FROM showtime_seats ss
		JOIN seats s ON s.id = ss.seat_id
		LEFT JOIN seat_types st ON st.id = s.seat_type_id
		WHERE ss.showtime_id = ?
		ORDER BY s.seat_row ASC, s.seat_number ASC`
	rows, err := r.q(ctx).QueryContext(ctx, query, showtimeID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []ShowtimeSeatRecord
	for rows.Next() {
		rec, err := scanShowtimeSeatWithDetails(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) InsertShowtimeSeats(ctx context.Context, rows []NewShowtimeSeat) error {
	if len(rows) == 0 {
		return nil
	}
	var b strings.Builder
	b.WriteString("INSERT INTO showtime_seats (showtime_id, seat_id, status, price) VALUES ")
	args := make([]any, 0, len(rows)*4)
	for i, row := range rows {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString("(?, ?, ?, ?)")
		args = append(args, row.ShowtimeID, row.SeatID, string(row.Status), row.Price)
	}
	_, err := r.q(ctx).ExecContext(ctx, b.String(), args...)
	return err
}

// LockShowtimeSeatsBySeatIDs acquires single-table FOR UPDATE locks ordered strictly by id ASC
// (deadlock prevention), without outer joins inside FOR UPDATE.
func (r *SQLRepository) LockShowtimeSeatsBySeatIDs(ctx context.Context, showtimeID int64, seatIDs []int64) ([]ShowtimeSeatRecord, error) {
	if len(seatIDs) == 0 {
		return nil, nil
	}
	placeholders, idArgs := int64Placeholders(seatIDs)
	query := fmt.Sprintf(`
		SELECT id, showtime_id, seat_id, status, price, held_by, held_until, booked_at
		FROM showtime_seats
		WHERE showtime_id = ? AND seat_id IN (%s)
		ORDER BY id ASC FOR UPDATE`, placeholders)
	args := make([]any, 0, 1+len(idArgs))
	args = append(args, showtimeID)
	args = append(args, idArgs...)
	return r.queryLockedShowtimeSeats(ctx, query, args...)
}

// LockShowtimeSeatsByIDs acquires single-table FOR UPDATE locks ordered strictly by id ASC.
func (r *SQLRepository) LockShowtimeSeatsByIDs(ctx context.Context, ids []int64) ([]ShowtimeSeatRecord, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	placeholders, args := int64Placeholders(ids)
	query := fmt.Sprintf(`
		SELECT id, showtime_id, seat_id, status, price, held_by, held_until, booked_at
		FROM showtime_seats
		WHERE id IN (%s)
		ORDER BY id ASC FOR UPDATE`, placeholders)
	return r.queryLockedShowtimeSeats(ctx, query, args...)
}

func (r *SQLRepository) LockExpiredHeldSeats(ctx context.Context, now time.Time) ([]ShowtimeSeatRecord, error) {
	const query = `
		SELECT id, showtime_id, seat_id, status, price, held_by, held_until, booked_at
		FROM showtime_seats
		WHERE status = 'HELD' AND held_until <= ?
		ORDER BY id ASC LIMIT 500 FOR UPDATE`
	return r.queryLockedShowtimeSeats(ctx, query, now)
}

func (r *SQLRepository) queryLockedShowtimeSeats(ctx context.Context, query string, args ...any) ([]ShowtimeSeatRecord, error) {
	rows, err := r.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []ShowtimeSeatRecord
	for rows.Next() {
		var (
			rec       ShowtimeSeatRecord
			statusRaw string
			priceRaw  any
			heldBy    sql.NullInt64
			heldUntil sql.NullTime
			bookedAt  sql.NullTime
		)
		if err := rows.Scan(&rec.ID, &rec.ShowtimeID, &rec.SeatID, &statusRaw, &priceRaw, &heldBy, &heldUntil, &bookedAt); err != nil {
			return nil, err
		}
		parsed, err := domain.ParseShowtimeSeatStatus(statusRaw)
		if err != nil {
			return nil, fmt.Errorf("parse showtime_seat status: %w", err)
		}
		rec.Status = parsed
		price, err := parseDecimalVND(priceRaw)
		if err != nil {
			return nil, fmt.Errorf("parse showtime_seat price: %w", err)
		}
		rec.Price = price
		rec.HeldBy = nullInt64Ptr(heldBy)
		rec.HeldUntil = nullTimePtr(heldUntil)
		rec.BookedAt = nullTimePtr(bookedAt)
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) UpdateShowtimeSeats(ctx context.Context, seats []ShowtimeSeatRecord) error {
	const query = `UPDATE showtime_seats SET status = ?, price = ?, held_by = ?, held_until = ?, booked_at = ? WHERE id = ?`
	for _, s := range seats {
		if _, err := r.q(ctx).ExecContext(ctx, query, string(s.Status), s.Price, nullableInt64(s.HeldBy), nullableTime(s.HeldUntil), nullableTime(s.BookedAt), s.ID); err != nil {
			return err
		}
	}
	return nil
}

func (r *SQLRepository) ReleaseSeatsByIDs(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	placeholders, args := int64Placeholders(ids)
	query := fmt.Sprintf(`UPDATE showtime_seats SET status = 'AVAILABLE', booked_at = NULL, held_by = NULL, held_until = NULL WHERE id IN (%s)`, placeholders)
	_, err := r.q(ctx).ExecContext(ctx, query, args...)
	return err
}

func (r *SQLRepository) MarkSeatsBookedByIDs(ctx context.Context, ids []int64, bookedAt time.Time) error {
	if len(ids) == 0 {
		return nil
	}
	placeholders, idArgs := int64Placeholders(ids)
	query := fmt.Sprintf(`UPDATE showtime_seats SET status = 'BOOKED', booked_at = ?, held_by = NULL, held_until = NULL WHERE id IN (%s)`, placeholders)
	args := make([]any, 0, 1+len(idArgs))
	args = append(args, bookedAt)
	args = append(args, idArgs...)
	_, err := r.q(ctx).ExecContext(ctx, query, args...)
	return err
}

func (r *SQLRepository) InsertBooking(ctx context.Context, b *BookingRecord) (int64, error) {
	const query = `
		INSERT INTO bookings (
			booking_code, user_id, showtime_id, subtotal_ticket, subtotal_food,
			discount_amount, final_amount, status, expires_at, created_at,
			points_used, points_discount
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := r.q(ctx).ExecContext(
		ctx,
		query,
		b.BookingCode,
		nullableInt64(b.UserID),
		nullableInt64(b.ShowtimeID),
		b.SubtotalTicket,
		nullableInt64(b.SubtotalFood),
		nullableInt64(b.DiscountAmount),
		b.FinalAmount,
		string(b.Status),
		b.ExpiresAt,
		nullableTime(b.CreatedAt),
		b.PointsUsed,
		b.PointsDiscount,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SQLRepository) UpdateBookingStatus(ctx context.Context, id int64, status domain.BookingStatus) error {
	const query = `UPDATE bookings SET status = ? WHERE id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, string(status), id)
	return err
}

func (r *SQLRepository) UpdateBookingPoints(ctx context.Context, id int64, pointsUsed int, pointsDiscount int64) error {
	const query = `UPDATE bookings SET points_used = ?, points_discount = ? WHERE id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, pointsUsed, pointsDiscount, id)
	return err
}

func (r *SQLRepository) DeleteBookingByID(ctx context.Context, id int64) error {
	const query = `DELETE FROM bookings WHERE id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, id)
	return err
}

// LockBookingByID acquires a single-table FOR UPDATE lock on bookings.
func (r *SQLRepository) LockBookingByID(ctx context.Context, id int64) (*BookingRecord, error) {
	const query = `
		SELECT id, booking_code, user_id, showtime_id, subtotal_ticket, subtotal_food,
		       discount_amount, final_amount, status, expires_at, created_at,
		       points_used, points_discount
		FROM bookings
		WHERE id = ? FOR UPDATE`
	var (
		rec           BookingRecord
		userID        sql.NullInt64
		showtimeID    sql.NullInt64
		subTicketRaw  any
		subFoodRaw    any
		discountRaw   any
		finalRaw      any
		statusRaw     sql.NullString
		createdAt     sql.NullTime
		pointsUsed    sql.NullInt64
		pointsDiscRaw any
	)
	err := r.q(ctx).QueryRowContext(ctx, query, id).Scan(
		&rec.ID, &rec.BookingCode, &userID, &showtimeID,
		&subTicketRaw, &subFoodRaw, &discountRaw, &finalRaw,
		&statusRaw, &rec.ExpiresAt, &createdAt, &pointsUsed, &pointsDiscRaw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rec.UserID = nullInt64Ptr(userID)
	rec.ShowtimeID = nullInt64Ptr(showtimeID)
	if rec.SubtotalTicket, err = parseDecimalVND(subTicketRaw); err != nil {
		return nil, fmt.Errorf("parse subtotal_ticket: %w", err)
	}
	if rec.SubtotalFood, err = parseNullableDecimalVND(subFoodRaw); err != nil {
		return nil, fmt.Errorf("parse subtotal_food: %w", err)
	}
	if rec.DiscountAmount, err = parseNullableDecimalVND(discountRaw); err != nil {
		return nil, fmt.Errorf("parse discount_amount: %w", err)
	}
	if rec.FinalAmount, err = parseDecimalVND(finalRaw); err != nil {
		return nil, fmt.Errorf("parse final_amount: %w", err)
	}
	if statusRaw.Valid {
		parsed, err := domain.ParseBookingStatus(statusRaw.String)
		if err != nil {
			return nil, fmt.Errorf("parse booking status: %w", err)
		}
		rec.Status = parsed
	}
	rec.CreatedAt = nullTimePtr(createdAt)
	if pointsUsed.Valid {
		rec.PointsUsed = int(pointsUsed.Int64)
	}
	if rec.PointsDiscount, err = parseDecimalVND(pointsDiscRaw); err != nil {
		return nil, fmt.Errorf("parse points_discount: %w", err)
	}
	return &rec, nil
}

const bookingWithDetailsSelect = `
	SELECT b.id, b.booking_code, b.user_id, b.showtime_id,
	       b.subtotal_ticket, b.subtotal_food, b.discount_amount, b.final_amount,
	       b.status, b.expires_at, b.created_at, b.points_used, b.points_discount,
	       u.full_name, u.email,
	       m.id, m.title, m.poster_url,
	       c.id, c.name, rm.id, rm.name, st.start_time
	FROM bookings b
	LEFT JOIN users u ON u.id = b.user_id
	LEFT JOIN showtimes st ON st.id = b.showtime_id
	LEFT JOIN movies m ON m.id = st.movie_id
	LEFT JOIN rooms rm ON rm.id = st.room_id
	LEFT JOIN cinemas c ON c.id = rm.cinema_id`

func (r *SQLRepository) FindBookingByIDWithDetails(ctx context.Context, id int64) (*BookingRecord, error) {
	query := bookingWithDetailsSelect + ` WHERE b.id = ?`
	rec, err := scanBookingWithDetailsRow(r.q(ctx).QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *SQLRepository) FindAllBookingsWithDetails(ctx context.Context) ([]BookingRecord, error) {
	query := bookingWithDetailsSelect + ` ORDER BY b.created_at DESC, b.id DESC`
	return r.queryBookingsWithDetails(ctx, query)
}

func (r *SQLRepository) FindBookingsByUserIDWithDetails(ctx context.Context, userID int64) ([]BookingRecord, error) {
	query := bookingWithDetailsSelect + ` WHERE b.user_id = ? ORDER BY b.created_at DESC, b.id DESC`
	return r.queryBookingsWithDetails(ctx, query, userID)
}

func (r *SQLRepository) queryBookingsWithDetails(ctx context.Context, query string, args ...any) ([]BookingRecord, error) {
	rows, err := r.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []BookingRecord
	for rows.Next() {
		rec, err := scanBookingWithDetailsRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) FindExpiredBookingIDs(ctx context.Context, now time.Time) ([]int64, error) {
	const query = `SELECT id FROM bookings WHERE status IN ('PENDING', 'CONFIRMED') AND expires_at <= ? ORDER BY id ASC LIMIT 500`
	rows, err := r.q(ctx).QueryContext(ctx, query, now)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *SQLRepository) FindUpcomingPaidBookings(ctx context.Context, start, end time.Time) ([]UpcomingBookingRecord, error) {
	const query = `
		SELECT b.id, b.booking_code, b.user_id, st.start_time, m.title, rm.name, c.name
		FROM bookings b
		JOIN showtimes st ON st.id = b.showtime_id
		LEFT JOIN users u ON u.id = b.user_id
		LEFT JOIN movies m ON m.id = st.movie_id
		LEFT JOIN rooms rm ON rm.id = st.room_id
		LEFT JOIN cinemas c ON c.id = rm.cinema_id
		WHERE b.status = 'PAID'
		  AND st.start_time BETWEEN ? AND ?
		  AND (u.email IS NULL OR LOWER(u.email) <> 'walkin@cinemahub.local')
		ORDER BY b.id ASC`
	rows, err := r.q(ctx).QueryContext(ctx, query, start, end)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []UpcomingBookingRecord
	for rows.Next() {
		var (
			rec        UpcomingBookingRecord
			userID     sql.NullInt64
			startTime  sql.NullTime
			movieTitle sql.NullString
			roomName   sql.NullString
			cinemaName sql.NullString
		)
		if err := rows.Scan(&rec.BookingID, &rec.BookingCode, &userID, &startTime, &movieTitle, &roomName, &cinemaName); err != nil {
			return nil, err
		}
		rec.UserID = nullInt64Ptr(userID)
		rec.StartTime = nullTimePtr(startTime)
		rec.MovieTitle = nullStringPtr(movieTitle)
		rec.RoomName = nullStringPtr(roomName)
		rec.CinemaName = nullStringPtr(cinemaName)
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) InsertBookingDetail(ctx context.Context, d *BookingDetailRecord) (int64, error) {
	const query = `INSERT INTO booking_details (booking_id, showtime_seat_id, ticket_price, created_at) VALUES (?, ?, ?, ?)`
	res, err := r.q(ctx).ExecContext(ctx, query, d.BookingID, d.ShowtimeSeatID, d.TicketPrice, nullableTime(d.CreatedAt))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SQLRepository) FindBookingDetailsByBookingID(ctx context.Context, bookingID int64) ([]BookingDetailRecord, error) {
	return r.FindBookingDetailsByBookingIDs(ctx, []int64{bookingID})
}

func (r *SQLRepository) FindBookingDetailsByBookingIDs(ctx context.Context, bookingIDs []int64) ([]BookingDetailRecord, error) {
	if len(bookingIDs) == 0 {
		return nil, nil
	}
	placeholders, args := int64Placeholders(bookingIDs)
	query := fmt.Sprintf(`
		SELECT bd.id, bd.booking_id, bd.showtime_seat_id, bd.ticket_price, bd.created_at,
		       s.seat_row, s.seat_number
		FROM booking_details bd
		JOIN showtime_seats ss ON ss.id = bd.showtime_seat_id
		JOIN seats s ON s.id = ss.seat_id
		WHERE bd.booking_id IN (%s)
		ORDER BY bd.id ASC`, placeholders)
	rows, err := r.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []BookingDetailRecord
	for rows.Next() {
		var (
			rec       BookingDetailRecord
			priceRaw  any
			createdAt sql.NullTime
		)
		if err := rows.Scan(&rec.ID, &rec.BookingID, &rec.ShowtimeSeatID, &priceRaw, &createdAt, &rec.SeatRow, &rec.SeatNumber); err != nil {
			return nil, err
		}
		price, err := parseDecimalVND(priceRaw)
		if err != nil {
			return nil, fmt.Errorf("parse booking_details.ticket_price: %w", err)
		}
		rec.TicketPrice = price
		rec.CreatedAt = nullTimePtr(createdAt)
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) DeleteBookingDetailsByBookingID(ctx context.Context, bookingID int64) error {
	const query = `DELETE FROM booking_details WHERE booking_id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, bookingID)
	return err
}

func (r *SQLRepository) ExistsActiveBookingForSeatExcl(ctx context.Context, showtimeSeatID, excludeBookingID int64, now time.Time) (bool, error) {
	const query = `
		SELECT 1
		FROM booking_details bd
		JOIN bookings b ON b.id = bd.booking_id
		WHERE bd.showtime_seat_id = ?
		  AND b.id <> ?
		  AND (
		    b.status IN ('PAID', 'CHECKED_IN', 'COMPLETED')
		    OR (b.status IN ('PENDING', 'CONFIRMED') AND b.expires_at > ?)
		  )
		LIMIT 1`
	var exists int
	err := r.q(ctx).QueryRowContext(ctx, query, showtimeSeatID, excludeBookingID, now).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *SQLRepository) FindTicketsByBookingID(ctx context.Context, bookingID int64) ([]TicketRecord, error) {
	return r.FindTicketsByBookingIDs(ctx, []int64{bookingID})
}

func (r *SQLRepository) FindTicketsByBookingIDs(ctx context.Context, bookingIDs []int64) ([]TicketRecord, error) {
	if len(bookingIDs) == 0 {
		return nil, nil
	}
	placeholders, args := int64Placeholders(bookingIDs)
	query := fmt.Sprintf(`
		SELECT t.id, bd.booking_id, t.booking_detail_id, t.ticket_code, t.qr_token,
		       t.qr_url, t.status, t.checked_in, t.checked_in_at, t.created_at
		FROM tickets t
		JOIN booking_details bd ON bd.id = t.booking_detail_id
		WHERE bd.booking_id IN (%s)
		ORDER BY t.id ASC`, placeholders)
	rows, err := r.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []TicketRecord
	for rows.Next() {
		var (
			rec             TicketRecord
			bookingDetailID sql.NullInt64
			qrURL           sql.NullString
			statusRaw       sql.NullString
			checkedInRaw    any
			checkedInAt     sql.NullTime
			createdAt       sql.NullTime
		)
		if err := rows.Scan(&rec.ID, &rec.BookingID, &bookingDetailID, &rec.TicketCode, &rec.QRToken, &qrURL, &statusRaw, &checkedInRaw, &checkedInAt, &createdAt); err != nil {
			return nil, err
		}
		rec.BookingDetailID = nullInt64Ptr(bookingDetailID)
		rec.QRURL = nullStringPtr(qrURL)
		if statusRaw.Valid {
			parsed, err := domain.ParseTicketStatus(statusRaw.String)
			if err != nil {
				return nil, fmt.Errorf("parse ticket status: %w", err)
			}
			rec.Status = parsed
		}
		checkedInPtr, err := scanNullableBitBool(checkedInRaw)
		if err != nil {
			return nil, fmt.Errorf("parse tickets.checked_in: %w", err)
		}
		rec.CheckedIn = checkedInPtr
		rec.CheckedInAt = nullTimePtr(checkedInAt)
		rec.CreatedAt = nullTimePtr(createdAt)
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) ExistsTicketByBookingDetailID(ctx context.Context, bookingDetailID int64) (bool, error) {
	const query = `SELECT 1 FROM tickets WHERE booking_detail_id = ? LIMIT 1`
	var exists int
	err := r.q(ctx).QueryRowContext(ctx, query, bookingDetailID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *SQLRepository) InsertTicket(ctx context.Context, t *TicketRecord) (int64, error) {
	const query = `
		INSERT INTO tickets (booking_detail_id, ticket_code, qr_token, qr_url, status, checked_in, checked_in_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	var checkedIn any
	if t.CheckedIn != nil {
		checkedIn = database.BitBool(*t.CheckedIn)
	}
	res, err := r.q(ctx).ExecContext(
		ctx,
		query,
		nullableInt64(t.BookingDetailID),
		t.TicketCode,
		t.QRToken,
		nullableString(t.QRURL),
		string(t.Status),
		checkedIn,
		nullableTime(t.CheckedInAt),
		nullableTime(t.CreatedAt),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SQLRepository) UpdateTicketStatus(ctx context.Context, id int64, status domain.TicketStatus) error {
	const query = `UPDATE tickets SET status = ? WHERE id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, string(status), id)
	return err
}

func (r *SQLRepository) FindPaymentsByBookingID(ctx context.Context, bookingID int64) ([]PaymentRecord, error) {
	const query = `
		SELECT id, booking_id, provider, transaction_code, amount, status, paid_at, raw_response, created_at, updated_at
		FROM payments
		WHERE booking_id = ?
		ORDER BY id ASC`
	rows, err := r.q(ctx).QueryContext(ctx, query, bookingID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []PaymentRecord
	for rows.Next() {
		rec, err := scanPaymentRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) FindPaymentBookingID(ctx context.Context, id int64) (*int64, error) {
	const query = `SELECT booking_id FROM payments WHERE id = ?`
	var bookingID int64
	err := r.q(ctx).QueryRowContext(ctx, query, id).Scan(&bookingID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &bookingID, nil
}

func (r *SQLRepository) LockPaymentByID(ctx context.Context, id int64) (*PaymentRecord, error) {
	const query = `
		SELECT id, booking_id, provider, transaction_code, amount, status, paid_at, raw_response, created_at, updated_at
		FROM payments
		WHERE id = ? FOR UPDATE`
	rec, err := scanPaymentRow(r.q(ctx).QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *SQLRepository) UpdatePayment(ctx context.Context, p *PaymentRecord) error {
	const query = `UPDATE payments SET status = ?, paid_at = ?, raw_response = ?, updated_at = ? WHERE id = ?`
	_, err := r.q(ctx).ExecContext(
		ctx,
		query,
		string(p.Status),
		nullableTime(p.PaidAt),
		nullableString(p.RawResponse),
		nullableTime(p.UpdatedAt),
		p.ID,
	)
	return err
}

func (r *SQLRepository) FindPromotionUsagesByBookingID(ctx context.Context, bookingID int64) ([]PromotionUsageRecord, error) {
	const query = `SELECT id, booking_id, promotion_id FROM promotion_usages WHERE booking_id = ? ORDER BY id ASC`
	rows, err := r.q(ctx).QueryContext(ctx, query, bookingID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []PromotionUsageRecord
	for rows.Next() {
		var rec PromotionUsageRecord
		if err := rows.Scan(&rec.ID, &rec.BookingID, &rec.PromotionID); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) DecrementPromotionUsedCount(ctx context.Context, promotionID int64) error {
	const query = `UPDATE promotions SET used_count = GREATEST(COALESCE(used_count, 0) - 1, 0), version = COALESCE(version, 0) + 1 WHERE id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, promotionID)
	return err
}

func (r *SQLRepository) DeletePromotionUsagesByBookingID(ctx context.Context, bookingID int64) error {
	const query = `DELETE FROM promotion_usages WHERE booking_id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, bookingID)
	return err
}

func (r *SQLRepository) FindBookingConcessionsByBookingID(ctx context.Context, bookingID int64) ([]BookingConcessionRecord, error) {
	return r.FindBookingConcessionsByBookingIDs(ctx, []int64{bookingID})
}

func (r *SQLRepository) FindBookingConcessionsByBookingIDs(ctx context.Context, bookingIDs []int64) ([]BookingConcessionRecord, error) {
	if len(bookingIDs) == 0 {
		return nil, nil
	}
	placeholders, args := int64Placeholders(bookingIDs)
	query := fmt.Sprintf(`
		SELECT bc.id, bc.booking_id, bc.concession_id, c.name, bc.quantity, bc.unit_price
		FROM booking_concessions bc
		LEFT JOIN concessions c ON c.id = bc.concession_id
		WHERE bc.booking_id IN (%s)
		ORDER BY bc.concession_id ASC, bc.id ASC`, placeholders)
	rows, err := r.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []BookingConcessionRecord
	for rows.Next() {
		var (
			rec          BookingConcessionRecord
			concessionID sql.NullInt64
			comboName    sql.NullString
			unitPriceRaw any
		)
		if err := rows.Scan(&rec.ID, &rec.BookingID, &concessionID, &comboName, &rec.Quantity, &unitPriceRaw); err != nil {
			return nil, err
		}
		rec.ConcessionID = nullInt64Ptr(concessionID)
		rec.ComboName = nullStringPtr(comboName)
		price, err := parseDecimalVND(unitPriceRaw)
		if err != nil {
			return nil, fmt.Errorf("parse booking_concessions.unit_price: %w", err)
		}
		rec.UnitPrice = price
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) LockConcessionsByIDs(ctx context.Context, ids []int64) ([]ConcessionStockRecord, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	placeholders, args := int64Placeholders(ids)
	query := fmt.Sprintf(`SELECT id, stock FROM concessions WHERE id IN (%s) ORDER BY id ASC FOR UPDATE`, placeholders)
	rows, err := r.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []ConcessionStockRecord
	for rows.Next() {
		var rec ConcessionStockRecord
		if err := rows.Scan(&rec.ID, &rec.Stock); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) IncrementConcessionStock(ctx context.Context, id int64, qty int) error {
	const query = `UPDATE concessions SET stock = stock + ? WHERE id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, qty, id)
	return err
}

func (r *SQLRepository) DeleteBookingConcessionsByBookingID(ctx context.Context, bookingID int64) error {
	const query = `DELETE FROM booking_concessions WHERE booking_id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, bookingID)
	return err
}

func (r *SQLRepository) FindLoyaltyConfig(ctx context.Context) (*LoyaltyConfigRecord, error) {
	const query = `
		SELECT id, vnd_per_point, point_redeem_value_vnd, max_redeem_percent,
		       silver_min_points, silver_min_spend, silver_min_tickets, silver_multiplier,
		       gold_min_points, gold_min_spend, gold_min_tickets, gold_multiplier,
		       platinum_min_points, platinum_min_spend, platinum_min_tickets, platinum_multiplier
		FROM loyalty_configs
		WHERE id = ?`
	var (
		cfg       LoyaltyConfigRecord
		vndPerRaw any
		redeemRaw any
		sSpendRaw any
		sMultRaw  any
		gSpendRaw any
		gMultRaw  any
		pSpendRaw any
		pMultRaw  any
	)
	err := r.q(ctx).QueryRowContext(ctx, query, loyaltyConfigSingletonID).Scan(
		&cfg.ID, &vndPerRaw, &redeemRaw, &cfg.MaxRedeemPercent,
		&cfg.SilverMinPoints, &sSpendRaw, &cfg.SilverMinTickets, &sMultRaw,
		&cfg.GoldMinPoints, &gSpendRaw, &cfg.GoldMinTickets, &gMultRaw,
		&cfg.PlatinumMinPoints, &pSpendRaw, &cfg.PlatinumMinTickets, &pMultRaw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if cfg.VNDPerPoint, err = parseDecimalVND(vndPerRaw); err != nil {
		return nil, fmt.Errorf("parse vnd_per_point: %w", err)
	}
	if cfg.PointRedeemVND, err = parseDecimalVND(redeemRaw); err != nil {
		return nil, fmt.Errorf("parse point_redeem_value_vnd: %w", err)
	}
	if cfg.SilverMinSpend, err = parseDecimalVND(sSpendRaw); err != nil {
		return nil, fmt.Errorf("parse silver_min_spend: %w", err)
	}
	if cfg.SilverMultBps, err = parseDecimalBps(sMultRaw, 110); err != nil {
		return nil, fmt.Errorf("parse silver_multiplier: %w", err)
	}
	if cfg.GoldMinSpend, err = parseDecimalVND(gSpendRaw); err != nil {
		return nil, fmt.Errorf("parse gold_min_spend: %w", err)
	}
	if cfg.GoldMultBps, err = parseDecimalBps(gMultRaw, 125); err != nil {
		return nil, fmt.Errorf("parse gold_multiplier: %w", err)
	}
	if cfg.PlatinumMinSpend, err = parseDecimalVND(pSpendRaw); err != nil {
		return nil, fmt.Errorf("parse platinum_min_spend: %w", err)
	}
	if cfg.PlatinumMultBps, err = parseDecimalBps(pMultRaw, 150); err != nil {
		return nil, fmt.Errorf("parse platinum_multiplier: %w", err)
	}
	return &cfg, nil
}

func (r *SQLRepository) InsertDefaultLoyaltyConfig(ctx context.Context, cfg LoyaltyConfigRecord, now time.Time) error {
	const query = `
		INSERT IGNORE INTO loyalty_configs (
			id, vnd_per_point, point_redeem_value_vnd, max_redeem_percent,
			silver_min_points, silver_min_spend, silver_min_tickets, silver_multiplier,
			gold_min_points, gold_min_spend, gold_min_tickets, gold_multiplier,
			platinum_min_points, platinum_min_spend, platinum_min_tickets, platinum_multiplier,
			updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := r.q(ctx).ExecContext(
		ctx,
		query,
		cfg.ID, cfg.VNDPerPoint, cfg.PointRedeemVND, cfg.MaxRedeemPercent,
		cfg.SilverMinPoints, cfg.SilverMinSpend, cfg.SilverMinTickets, FormatMultiplierBps(cfg.SilverMultBps),
		cfg.GoldMinPoints, cfg.GoldMinSpend, cfg.GoldMinTickets, FormatMultiplierBps(cfg.GoldMultBps),
		cfg.PlatinumMinPoints, cfg.PlatinumMinSpend, cfg.PlatinumMinTickets, FormatMultiplierBps(cfg.PlatinumMultBps),
		now,
	)
	return err
}

func (r *SQLRepository) LockLoyaltyProfile(ctx context.Context, userID int64) (*LoyaltyProfileRecord, error) {
	const query = `
		SELECT user_id, current_points, total_earned, total_spend, total_tickets, tier, updated_at
		FROM loyalty_points
		WHERE user_id = ? FOR UPDATE`
	var (
		rec       LoyaltyProfileRecord
		spendRaw  any
		tierRaw   sql.NullString
		updatedAt sql.NullTime
	)
	err := r.q(ctx).QueryRowContext(ctx, query, userID).Scan(
		&rec.UserID, &rec.CurrentPoints, &rec.TotalEarned, &spendRaw, &rec.TotalTickets, &tierRaw, &updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	spend, err := parseDecimalVND(spendRaw)
	if err != nil {
		return nil, fmt.Errorf("parse loyalty_points.total_spend: %w", err)
	}
	rec.TotalSpend = spend
	if tierRaw.Valid {
		parsed, err := domain.ParseLoyaltyTier(tierRaw.String)
		if err != nil {
			return nil, fmt.Errorf("parse loyalty tier: %w", err)
		}
		rec.Tier = parsed
	} else {
		rec.Tier = domain.LoyaltyTierBronze
	}
	rec.UpdatedAt = nullTimePtr(updatedAt)
	return &rec, nil
}

func (r *SQLRepository) InsertLoyaltyProfile(ctx context.Context, p LoyaltyProfileRecord) error {
	const query = `
		INSERT INTO loyalty_points (user_id, current_points, total_earned, total_spend, total_tickets, tier, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`
	_, err := r.q(ctx).ExecContext(ctx, query, p.UserID, p.CurrentPoints, p.TotalEarned, p.TotalSpend, p.TotalTickets, string(p.Tier), nullableTime(p.UpdatedAt))
	return err
}

func (r *SQLRepository) UpdateLoyaltyProfile(ctx context.Context, p LoyaltyProfileRecord) error {
	const query = `
		UPDATE loyalty_points
		SET current_points = ?, total_earned = ?, total_spend = ?, total_tickets = ?, tier = ?, updated_at = ?
		WHERE user_id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, p.CurrentPoints, p.TotalEarned, p.TotalSpend, p.TotalTickets, string(p.Tier), nullableTime(p.UpdatedAt), p.UserID)
	return err
}

func (r *SQLRepository) ExistsPointLogByBookingAndAction(ctx context.Context, bookingID int64, action domain.PointActionType) (bool, error) {
	const query = `SELECT 1 FROM point_logs WHERE booking_id = ? AND action_type = ? LIMIT 1`
	var exists int
	err := r.q(ctx).QueryRowContext(ctx, query, bookingID, string(action)).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *SQLRepository) SumPointLogsByBookingAndAction(ctx context.Context, bookingID int64, action domain.PointActionType) (int, error) {
	const query = `SELECT COALESCE(SUM(change_amount), 0) FROM point_logs WHERE booking_id = ? AND action_type = ?`
	var total int64
	if err := r.q(ctx).QueryRowContext(ctx, query, bookingID, string(action)).Scan(&total); err != nil {
		return 0, err
	}
	return int(total), nil
}

func (r *SQLRepository) InsertPointLog(ctx context.Context, entry PointLogRecord) error {
	const query = `
		INSERT INTO point_logs (user_id, booking_id, change_amount, action_type, reason, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`
	_, err := r.q(ctx).ExecContext(ctx, query, entry.UserID, nullableInt64(entry.BookingID), entry.ChangeAmount, string(entry.ActionType), entry.Reason, entry.CreatedAt)
	return err
}

func (r *SQLRepository) ExistsActiveRefundRequest(ctx context.Context, bookingID int64) (bool, error) {
	const query = `SELECT 1 FROM refund_requests WHERE booking_id = ? AND status IN ('PENDING', 'APPROVED') LIMIT 1`
	var exists int
	err := r.q(ctx).QueryRowContext(ctx, query, bookingID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *SQLRepository) InsertRefundRequest(ctx context.Context, req *RefundRequestRecord) (int64, error) {
	const query = `
		INSERT INTO refund_requests (
			booking_id, user_id, payment_id, amount, reason, status, created_at,
			bank_bin, bank_name, bank_short_name, bank_logo_url, bank_account_no, bank_account_name, updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := r.q(ctx).ExecContext(
		ctx,
		query,
		nullableInt64(req.BookingID),
		nullableInt64(req.UserID),
		nullableInt64(req.PaymentID),
		req.Amount,
		req.Reason,
		string(req.Status),
		req.CreatedAt,
		nullableString(req.BankBIN),
		nullableString(req.BankName),
		nullableString(req.BankShortName),
		nullableString(req.BankLogoURL),
		nullableString(req.BankAccountNo),
		nullableString(req.BankAccountName),
		req.CreatedAt,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SQLRepository) UpdateRefundRequestForResubmit(ctx context.Context, req *RefundRequestRecord) error {
	const query = `
		UPDATE refund_requests
		SET reason = ?,
		    status = ?,
		    bank_bin = ?,
		    bank_name = ?,
		    bank_short_name = ?,
		    bank_logo_url = ?,
		    bank_account_no = ?,
		    bank_account_name = ?,
		    proof_public_id = NULL,
		    proof_format = NULL,
		    proof_uploaded_at = NULL,
		    admin_note = NULL,
		    rejection_reason_code = NULL,
		    reviewed_by = NULL,
		    reviewed_at = NULL,
		    updated_at = ?
		WHERE id = ? AND status = 'REJECTED'`
	res, err := r.q(ctx).ExecContext(
		ctx,
		query,
		req.Reason,
		string(req.Status),
		nullableString(req.BankBIN),
		nullableString(req.BankName),
		nullableString(req.BankShortName),
		nullableString(req.BankLogoURL),
		nullableString(req.BankAccountNo),
		nullableString(req.BankAccountName),
		req.UpdatedAt,
		req.ID,
	)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.NewConflictException("Chỉ có thể chỉnh sửa và gửi lại yêu cầu hoàn tiền đã bị từ chối")
	}
	return nil
}

// LockShowtimeForBooking serializes concurrent CreateBooking/UpdateShowtime calls on the same showtime
// (prevents InnoDB REPEATABLE READ write skew bypassing anti-single-seat-gap and concurrent cancellation).
func (r *SQLRepository) LockShowtimeForBooking(ctx context.Context, showtimeID int64) (bool, error) {
	var id int64
	err := r.q(ctx).QueryRowContext(ctx, `SELECT id FROM showtimes WHERE id = ? FOR UPDATE`, showtimeID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// IsShowtimeVenueActive verifies movie, room, and cinema are non-deleted and active.
func (r *SQLRepository) IsShowtimeVenueActive(ctx context.Context, showtimeID int64) (bool, error) {
	const query = `
		SELECT COALESCE(rm.is_deleted = b'0', 0)
		   AND COALESCE(rm.is_active = b'1', 0)
		   AND COALESCE(c.is_deleted = b'0', 0)
		   AND COALESCE(c.is_active = b'1', 0)
		FROM showtimes st
		LEFT JOIN rooms rm ON rm.id = st.room_id
		LEFT JOIN cinemas c ON c.id = rm.cinema_id
		WHERE st.id = ?`
	var ok bool
	err := r.q(ctx).QueryRowContext(ctx, query, showtimeID).Scan(&ok)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return ok, nil
}

// CountActiveBookingsByUser counts unexpired PENDING/CONFIRMED bookings for seat-hoarding protection.
func (r *SQLRepository) CountActiveBookingsByUser(ctx context.Context, userID int64, now time.Time) (int64, error) {
	var count int64
	err := r.q(ctx).QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM bookings WHERE user_id = ? AND status IN ('PENDING', 'CONFIRMED') AND expires_at > ?`,
		userID,
		now,
	).Scan(&count)
	return count, err
}

// HasBookingHistoryRows reports whether payments, tickets, refund_requests, or point_logs reference bookingID.
func (r *SQLRepository) HasBookingHistoryRows(ctx context.Context, bookingID int64) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM payments WHERE booking_id = ?)
		OR EXISTS(SELECT 1 FROM tickets t JOIN booking_details bd ON bd.id = t.booking_detail_id WHERE bd.booking_id = ?)
		OR EXISTS(SELECT 1 FROM refund_requests WHERE booking_id = ?)
		OR EXISTS(SELECT 1 FROM point_logs WHERE booking_id = ?)`
	var exists bool
	if err := r.q(ctx).QueryRowContext(ctx, query, bookingID, bookingID, bookingID, bookingID).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

// LockRefundRequestForResubmit locks a refund_requests row by ID before bookings to match global refund lock order.
func (r *SQLRepository) LockRefundRequestForResubmit(ctx context.Context, bookingID int64) (int64, bool, error) {
	var id int64
	err := r.q(ctx).QueryRowContext(
		ctx,
		`SELECT id FROM refund_requests WHERE booking_id = ? ORDER BY id DESC LIMIT 1 FOR UPDATE`,
		bookingID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

// ClosePendingRefundRequestsForBookingTx marks any PENDING refund requests APPROVED when admin refunds directly.
func (r *SQLRepository) ClosePendingRefundRequestsForBooking(ctx context.Context, bookingID int64, note string, now time.Time) error {
	_, err := r.q(ctx).ExecContext(
		ctx,
		`UPDATE refund_requests SET status = 'APPROVED', admin_note = ?, reviewed_at = ?, updated_at = ? WHERE booking_id = ? AND status = 'PENDING'`,
		note,
		now,
		now,
		bookingID,
	)
	return err
}

// ShowtimeExists reports whether a showtime row exists for SSE stream admission control.
func (r *SQLRepository) ShowtimeExists(ctx context.Context, showtimeID int64) (bool, error) {
	var exists bool
	err := r.q(ctx).QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM showtimes WHERE id = ?)`, showtimeID).Scan(&exists)
	return exists, err
}

func (r *SQLRepository) FindLatestRefundRequestByBookingID(ctx context.Context, bookingID int64) (*RefundRequestRecord, error) {
	const query = `
		SELECT rr.id, rr.booking_id, b.booking_code, m.title, st.start_time,
		       rr.user_id, u.full_name, u.email, rr.payment_id, rr.amount,
		       rr.reason, rr.status, rr.admin_note,
		       rr.reviewed_by, rev.full_name, rr.reviewed_at, rr.created_at,
		       rr.bank_bin, rr.bank_name, rr.bank_short_name, rr.bank_logo_url,
		       rr.bank_account_no, rr.bank_account_name,
		       rr.proof_public_id, rr.proof_format, rr.proof_uploaded_at,
		       rr.rejection_reason_code, rr.updated_at
		FROM refund_requests rr
		LEFT JOIN bookings b ON b.id = rr.booking_id
		LEFT JOIN showtimes st ON st.id = b.showtime_id
		LEFT JOIN movies m ON m.id = st.movie_id
		LEFT JOIN users u ON u.id = rr.user_id
		LEFT JOIN users rev ON rev.id = rr.reviewed_by
		WHERE rr.booking_id = ?
		ORDER BY rr.created_at DESC, rr.id DESC
		LIMIT 1`
	var (
		rec                 RefundRequestRecord
		bookingIDCol        sql.NullInt64
		bookingCode         sql.NullString
		movieTitle          sql.NullString
		startTime           sql.NullTime
		userID              sql.NullInt64
		userFullName        sql.NullString
		userEmail           sql.NullString
		paymentID           sql.NullInt64
		amountRaw           any
		statusRaw           string
		adminNote           sql.NullString
		reviewedByID        sql.NullInt64
		reviewedByNm        sql.NullString
		reviewedAt          sql.NullTime
		bankBIN             sql.NullString
		bankName            sql.NullString
		bankShortName       sql.NullString
		bankLogoURL         sql.NullString
		bankAccountNo       sql.NullString
		bankAccountName     sql.NullString
		proofPublicID       sql.NullString
		proofFormat         sql.NullString
		proofUploadedAt     sql.NullTime
		rejectionReasonCode sql.NullString
		updatedAt           sql.NullTime
	)
	err := r.q(ctx).QueryRowContext(ctx, query, bookingID).Scan(
		&rec.ID, &bookingIDCol, &bookingCode, &movieTitle, &startTime,
		&userID, &userFullName, &userEmail, &paymentID, &amountRaw,
		&rec.Reason, &statusRaw, &adminNote,
		&reviewedByID, &reviewedByNm, &reviewedAt, &rec.CreatedAt,
		&bankBIN, &bankName, &bankShortName, &bankLogoURL,
		&bankAccountNo, &bankAccountName,
		&proofPublicID, &proofFormat, &proofUploadedAt,
		&rejectionReasonCode, &updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rec.BookingID = nullInt64Ptr(bookingIDCol)
	rec.BookingCode = nullStringPtr(bookingCode)
	rec.MovieTitle = nullStringPtr(movieTitle)
	rec.ShowtimeStartTime = nullTimePtr(startTime)
	rec.UserID = nullInt64Ptr(userID)
	rec.UserFullName = nullStringPtr(userFullName)
	rec.UserEmail = nullStringPtr(userEmail)
	rec.PaymentID = nullInt64Ptr(paymentID)
	rec.BankBIN = nullStringPtr(bankBIN)
	rec.BankName = nullStringPtr(bankName)
	rec.BankShortName = nullStringPtr(bankShortName)
	rec.BankLogoURL = nullStringPtr(bankLogoURL)
	rec.BankAccountNo = nullStringPtr(bankAccountNo)
	rec.BankAccountName = nullStringPtr(bankAccountName)
	rec.ProofPublicID = nullStringPtr(proofPublicID)
	rec.ProofFormat = nullStringPtr(proofFormat)
	rec.ProofUploadedAt = nullTimePtr(proofUploadedAt)
	rec.RejectionReasonCode = nullStringPtr(rejectionReasonCode)
	rec.UpdatedAt = nullTimePtr(updatedAt)
	amount, err := parseDecimalVND(amountRaw)
	if err != nil {
		return nil, fmt.Errorf("parse refund_requests.amount: %w", err)
	}
	rec.Amount = amount
	parsedStatus, err := domain.ParseRefundRequestStatus(statusRaw)
	if err != nil {
		return nil, fmt.Errorf("parse refund_requests.status: %w", err)
	}
	rec.Status = parsedStatus
	rec.AdminNote = nullStringPtr(adminNote)
	rec.ReviewedByID = nullInt64Ptr(reviewedByID)
	rec.ReviewedByName = nullStringPtr(reviewedByNm)
	rec.ReviewedAt = nullTimePtr(reviewedAt)
	return &rec, nil
}

func (r *SQLRepository) InsertNotification(ctx context.Context, n *NotificationRecord) (int64, error) {
	const query = `
		INSERT INTO notifications (user_id, title, message, type, metadata, is_read, created_at)
		VALUES (?, ?, ?, ?, ?, b'0', ?)`
	res, err := r.q(ctx).ExecContext(
		ctx,
		query,
		nullableInt64(n.UserID),
		n.Title,
		n.Message,
		string(n.Type),
		nullableString(n.Metadata),
		nullableTime(n.CreatedAt),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SQLRepository) FindNotificationByID(ctx context.Context, id int64) (*NotificationRecord, error) {
	const query = `SELECT id, user_id, title, message, type, metadata, is_read, created_at FROM notifications WHERE id = ?`
	rec, err := scanNotificationRow(r.q(ctx).QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *SQLRepository) ListNotificationsByUserID(ctx context.Context, userID int64, limit, offset int) ([]NotificationRecord, error) {
	const query = `
		SELECT id, user_id, title, message, type, metadata, is_read, created_at
		FROM notifications
		WHERE user_id = ?
		ORDER BY created_at DESC, id DESC
		LIMIT ? OFFSET ?`
	rows, err := r.q(ctx).QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []NotificationRecord
	for rows.Next() {
		rec, err := scanNotificationRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) CountUnreadNotifications(ctx context.Context, userID int64) (int64, error) {
	const query = `SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = b'0'`
	var count int64
	if err := r.q(ctx).QueryRowContext(ctx, query, userID).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *SQLRepository) MarkNotificationRead(ctx context.Context, id int64) error {
	const query = `UPDATE notifications SET is_read = b'1' WHERE id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, id)
	return err
}

func (r *SQLRepository) MarkAllNotificationsRead(ctx context.Context, userID int64) (int64, error) {
	const query = `UPDATE notifications SET is_read = b'1' WHERE user_id = ? AND is_read = b'0'`
	res, err := r.q(ctx).ExecContext(ctx, query, userID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *SQLRepository) DeleteNotification(ctx context.Context, id int64) error {
	const query = `DELETE FROM notifications WHERE id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, id)
	return err
}

// ExistsReminderForBooking uses JSON_UNQUOTE(JSON_EXTRACT(...)) so bookingId 10 never collides with 100.
func (r *SQLRepository) ExistsReminderForBooking(ctx context.Context, userID, bookingID int64) (bool, error) {
	const query = `
		SELECT 1
		FROM notifications
		WHERE user_id = ?
		  AND type = 'REMINDER'
		  AND metadata IS NOT NULL
		  AND JSON_UNQUOTE(JSON_EXTRACT(metadata, '$.bookingId')) = ?
		LIMIT 1`
	var exists int
	err := r.q(ctx).QueryRowContext(ctx, query, userID, strconv.FormatInt(bookingID, 10)).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanShowtimeSeatWithDetails(s rowScanner) (ShowtimeSeatRecord, error) {
	var (
		rec          ShowtimeSeatRecord
		statusRaw    string
		priceRaw     any
		heldBy       sql.NullInt64
		heldUntil    sql.NullTime
		bookedAt     sql.NullTime
		seatIDJoin   sql.NullInt64
		seatRoomID   sql.NullInt64
		seatRow      sql.NullString
		seatNum      sql.NullInt64
		isActiveRaw  any
		isDeletedRaw any
		seatTypeID   sql.NullInt64
		seatTypeName sql.NullString
		seatExtraRaw any
	)
	if err := s.Scan(
		&rec.ID, &rec.ShowtimeID, &rec.SeatID, &statusRaw, &priceRaw,
		&heldBy, &heldUntil, &bookedAt,
		&seatIDJoin, &seatRoomID, &seatRow, &seatNum, &isActiveRaw, &isDeletedRaw,
		&seatTypeID, &seatTypeName, &seatExtraRaw,
	); err != nil {
		return rec, err
	}
	status, err := domain.ParseShowtimeSeatStatus(statusRaw)
	if err != nil {
		return rec, fmt.Errorf("parse showtime_seats.status: %w", err)
	}
	rec.Status = status
	if rec.Price, err = parseDecimalVND(priceRaw); err != nil {
		return rec, fmt.Errorf("parse showtime_seats.price: %w", err)
	}
	rec.HeldBy = nullInt64Ptr(heldBy)
	rec.HeldUntil = nullTimePtr(heldUntil)
	rec.BookedAt = nullTimePtr(bookedAt)
	if seatIDJoin.Valid {
		rec.HasSeat = true
		rec.SeatRoomID = seatRoomID.Int64
		rec.SeatRow = seatRow.String
		rec.SeatNumber = int(seatNum.Int64)
		activePtr, err := scanNullableBitBool(isActiveRaw)
		if err != nil {
			return rec, fmt.Errorf("parse seats.is_active: %w", err)
		}
		rec.SeatIsActive = activePtr
		delPtr, err := scanNullableBitBool(isDeletedRaw)
		if err != nil {
			return rec, fmt.Errorf("parse seats.is_deleted: %w", err)
		}
		rec.SeatIsDeleted = delPtr != nil && *delPtr
	}
	rec.SeatTypeID = nullInt64Ptr(seatTypeID)
	rec.SeatTypeName = nullStringPtr(seatTypeName)
	if rec.SeatExtra, err = parseDecimalVND(seatExtraRaw); err != nil {
		return rec, fmt.Errorf("parse seat_types.extra_price: %w", err)
	}
	return rec, nil
}

func scanBookingWithDetailsRow(s rowScanner) (BookingRecord, error) {
	var (
		rec           BookingRecord
		userID        sql.NullInt64
		showtimeID    sql.NullInt64
		subTicketRaw  any
		subFoodRaw    any
		discountRaw   any
		finalRaw      any
		statusRaw     sql.NullString
		createdAt     sql.NullTime
		pointsUsed    sql.NullInt64
		pointsDiscRaw any
		userFullName  sql.NullString
		userEmail     sql.NullString
		movieID       sql.NullInt64
		movieTitle    sql.NullString
		moviePoster   sql.NullString
		cinemaID      sql.NullInt64
		cinemaName    sql.NullString
		roomID        sql.NullInt64
		roomName      sql.NullString
		showtimeStart sql.NullTime
	)
	if err := s.Scan(
		&rec.ID, &rec.BookingCode, &userID, &showtimeID,
		&subTicketRaw, &subFoodRaw, &discountRaw, &finalRaw,
		&statusRaw, &rec.ExpiresAt, &createdAt, &pointsUsed, &pointsDiscRaw,
		&userFullName, &userEmail,
		&movieID, &movieTitle, &moviePoster,
		&cinemaID, &cinemaName, &roomID, &roomName, &showtimeStart,
	); err != nil {
		return rec, err
	}
	var err error
	rec.UserID = nullInt64Ptr(userID)
	rec.ShowtimeID = nullInt64Ptr(showtimeID)
	if rec.SubtotalTicket, err = parseDecimalVND(subTicketRaw); err != nil {
		return rec, fmt.Errorf("parse subtotal_ticket: %w", err)
	}
	if rec.SubtotalFood, err = parseNullableDecimalVND(subFoodRaw); err != nil {
		return rec, fmt.Errorf("parse subtotal_food: %w", err)
	}
	if rec.DiscountAmount, err = parseNullableDecimalVND(discountRaw); err != nil {
		return rec, fmt.Errorf("parse discount_amount: %w", err)
	}
	if rec.FinalAmount, err = parseDecimalVND(finalRaw); err != nil {
		return rec, fmt.Errorf("parse final_amount: %w", err)
	}
	if statusRaw.Valid {
		parsed, err := domain.ParseBookingStatus(statusRaw.String)
		if err != nil {
			return rec, fmt.Errorf("parse booking status: %w", err)
		}
		rec.Status = parsed
	}
	rec.CreatedAt = nullTimePtr(createdAt)
	if pointsUsed.Valid {
		rec.PointsUsed = int(pointsUsed.Int64)
	}
	if rec.PointsDiscount, err = parseDecimalVND(pointsDiscRaw); err != nil {
		return rec, fmt.Errorf("parse points_discount: %w", err)
	}
	rec.UserFullName = nullStringPtr(userFullName)
	rec.UserEmail = nullStringPtr(userEmail)
	rec.MovieID = nullInt64Ptr(movieID)
	rec.MovieTitle = nullStringPtr(movieTitle)
	rec.MoviePoster = nullStringPtr(moviePoster)
	rec.CinemaID = nullInt64Ptr(cinemaID)
	rec.CinemaName = nullStringPtr(cinemaName)
	rec.RoomID = nullInt64Ptr(roomID)
	rec.RoomName = nullStringPtr(roomName)
	rec.ShowtimeStartTime = nullTimePtr(showtimeStart)
	return rec, nil
}

func scanPaymentRow(s rowScanner) (PaymentRecord, error) {
	var (
		rec         PaymentRecord
		providerRaw string
		txCode      sql.NullString
		amountRaw   any
		statusRaw   sql.NullString
		paidAt      sql.NullTime
		rawResp     sql.NullString
		createdAt   sql.NullTime
		updatedAt   sql.NullTime
	)
	if err := s.Scan(&rec.ID, &rec.BookingID, &providerRaw, &txCode, &amountRaw, &statusRaw, &paidAt, &rawResp, &createdAt, &updatedAt); err != nil {
		return rec, err
	}
	prov, err := domain.ParsePaymentProvider(providerRaw)
	if err != nil {
		return rec, fmt.Errorf("parse payment provider: %w", err)
	}
	rec.Provider = prov
	rec.TransactionCode = nullStringPtr(txCode)
	if rec.Amount, err = parseDecimalVND(amountRaw); err != nil {
		return rec, fmt.Errorf("parse payment amount: %w", err)
	}
	if statusRaw.Valid {
		st, err := domain.ParsePaymentStatus(statusRaw.String)
		if err != nil {
			return rec, fmt.Errorf("parse payment status: %w", err)
		}
		rec.Status = st
	}
	rec.PaidAt = nullTimePtr(paidAt)
	rec.RawResponse = nullStringPtr(rawResp)
	rec.CreatedAt = nullTimePtr(createdAt)
	rec.UpdatedAt = nullTimePtr(updatedAt)
	return rec, nil
}

func scanNotificationRow(s rowScanner) (NotificationRecord, error) {
	var (
		rec       NotificationRecord
		userID    sql.NullInt64
		typeRaw   string
		metadata  sql.NullString
		isReadRaw any
		createdAt sql.NullTime
	)
	if err := s.Scan(&rec.ID, &userID, &rec.Title, &rec.Message, &typeRaw, &metadata, &isReadRaw, &createdAt); err != nil {
		return rec, err
	}
	rec.UserID = nullInt64Ptr(userID)
	parsedType, err := domain.ParseNotificationType(typeRaw)
	if err != nil {
		return rec, fmt.Errorf("parse notification type: %w", err)
	}
	rec.Type = parsedType
	rec.Metadata = nullStringPtr(metadata)
	isReadPtr, err := scanNullableBitBool(isReadRaw)
	if err != nil {
		return rec, fmt.Errorf("parse notifications.is_read: %w", err)
	}
	rec.IsRead = isReadPtr
	rec.CreatedAt = nullTimePtr(createdAt)
	return rec, nil
}

// scanNullableBitBool preserves SQL NULL as nil while supporting MySQL BIT(1) ([]byte{0}/[]byte{1}), bool, ints, and strings.
func scanNullableBitBool(src any) (*bool, error) {
	if src == nil {
		return nil, nil
	}
	var bb database.BitBool
	if err := bb.Scan(src); err != nil {
		return nil, err
	}
	v := bb.Bool()
	return &v, nil
}

func parseNullableDecimalVND(src any) (*int64, error) {
	if src == nil {
		return nil, nil
	}
	v, err := parseDecimalVND(src)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// parseDecimalVND parses DECIMAL(10/12/14,0) values without float64.
func parseDecimalVND(src any) (int64, error) {
	if src == nil {
		return 0, nil
	}
	switch v := src.(type) {
	case int64:
		return v, nil
	case uint64:
		if v > uint64(^uint64(0)>>1) {
			return 0, fmt.Errorf("uint64 decimal overflow: %d", v)
		}
		return int64(v), nil
	case []byte:
		return parseDecimalStringVND(string(v))
	case string:
		return parseDecimalStringVND(v)
	default:
		return 0, fmt.Errorf("unsupported decimal type %T", src)
	}
}

func parseDecimalStringVND(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, nil
	}
	if val, err := strconv.ParseInt(s, 10, 64); err == nil {
		return val, nil
	}
	rat, ok := new(big.Rat).SetString(s)
	if !ok {
		return 0, fmt.Errorf("invalid decimal %q", raw)
	}
	num := rat.Num()
	denom := rat.Denom()
	q := new(big.Int).Quo(num, denom)
	if !q.IsInt64() {
		return 0, fmt.Errorf("decimal overflows int64: %q", raw)
	}
	return q.Int64(), nil
}

// parseDecimalBps parses DECIMAL(4,2) loyalty multipliers into integer basis points (x100) without float64.
func parseDecimalBps(src any, fallback int64) (int64, error) {
	if src == nil {
		return fallback, nil
	}
	var raw string
	switch v := src.(type) {
	case int64:
		return v * 100, nil
	case []byte:
		raw = string(v)
	case string:
		raw = v
	default:
		return 0, fmt.Errorf("unsupported multiplier type %T", src)
	}
	s := strings.TrimSpace(raw)
	if s == "" {
		return fallback, nil
	}
	rat, ok := new(big.Rat).SetString(s)
	if !ok {
		return 0, fmt.Errorf("invalid multiplier %q", raw)
	}
	scaled := new(big.Rat).Mul(rat, big.NewRat(100, 1))
	q := new(big.Int).Quo(scaled.Num(), scaled.Denom())
	if !q.IsInt64() {
		return 0, fmt.Errorf("multiplier overflows int64: %q", raw)
	}
	return q.Int64(), nil
}

func int64Placeholders(ids []int64) (string, []any) {
	var b strings.Builder
	args := make([]any, len(ids))
	for i, id := range ids {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('?')
		args[i] = id
	}
	return b.String(), args
}

func nullInt64Ptr(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	val := v.Int64
	return &val
}

func nullStringPtr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	val := v.String
	return &val
}

func nullTimePtr(v sql.NullTime) *time.Time {
	if !v.Valid {
		return nil
	}
	val := v.Time
	return &val
}

func nullableInt64(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullableString(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullableTime(p *time.Time) any {
	if p == nil {
		return nil
	}
	return *p
}
