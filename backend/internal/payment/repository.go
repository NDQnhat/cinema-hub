package payment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strconv"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/booking"
	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
)

const loyaltyConfigSingletonID int64 = 1

type queryExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// UserRecord holds user fields needed for PayOS buyer info, refunds, and loyalty.
type UserRecord struct {
	ID       int64
	Email    string
	FullName string
	Phone    *string
}

// BookingRecord holds booking fields required by Wave 5A services.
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
}

// PaymentRecord holds payment fields plus optional joined display metadata.
type PaymentRecord struct {
	ID                 int64
	BookingID          int64
	BookingCode        *string
	BookingFinalAmount *int64
	UserFullName       *string
	UserEmail          *string
	Provider           domain.PaymentProvider
	TransactionCode    *string
	Amount             int64
	Status             domain.PaymentStatus
	PaidAt             *time.Time
	RawResponse        *string
	CreatedAt          *time.Time
	UpdatedAt          *time.Time
}

// SePayCandidate identifies the payment and booking for a SePay lookup prior to locking.
type SePayCandidate struct {
	PaymentID int64
	BookingID int64
}

// AuditLogRecord represents a row to insert into audit_logs.
type AuditLogRecord struct {
	UserID     *int64
	Action     string
	EntityName string
	EntityID   int64
	OldData    *string
	NewData    *string
	CreatedAt  time.Time
}

// LoyaltyConfigRecord extends booking.LoyaltyConfigRecord with UpdatedAt.
type LoyaltyConfigRecord struct {
	booking.LoyaltyConfigRecord
	UpdatedAt *time.Time
}

// LoyaltyMemberRecord represents loyalty_points optionally joined with users.
type LoyaltyMemberRecord struct {
	UserID        int64
	FullName      *string
	Email         *string
	CurrentPoints int
	TotalEarned   int
	TotalSpend    int64
	TotalTickets  int
	Tier          domain.LoyaltyTier
	UpdatedAt     *time.Time
}

// PointLogRecord represents point_logs optionally joined with bookings.
type PointLogRecord struct {
	ID           int64
	UserID       int64
	BookingID    *int64
	BookingCode  *string
	ChangeAmount int
	ActionType   *domain.PointActionType
	Reason       *string
	CreatedAt    *time.Time
}

// Repository defines all parameterized SQL operations required by Wave 5A.
type Repository interface {
	FindUserByID(ctx context.Context, id int64) (*UserRecord, error)
	LockBookingByID(ctx context.Context, id int64) (*BookingRecord, error)
	UpdateBookingStatus(ctx context.Context, id int64, status domain.BookingStatus) error
	UpdateBookingRedemption(ctx context.Context, id int64, pointsUsed int, pointsDiscount, finalAmount int64) error
	FailPendingPaymentsByBookingID(ctx context.Context, bookingID int64, now time.Time) error

	FindPaymentBookingID(ctx context.Context, id int64) (*int64, error)
	FindPaymentBookingIDByTxCode(ctx context.Context, txCode string) (*int64, error)
	FindSePayCandidateByBookingCode(ctx context.Context, bookingCode string) (*SePayCandidate, error)
	HasOtherPendingPayment(ctx context.Context, bookingID, excludePaymentID int64) (bool, error)
	FindPaymentByTxCode(ctx context.Context, txCode string) (*PaymentRecord, error)
	LockPaymentByID(ctx context.Context, id int64) (*PaymentRecord, error)
	LockPaymentByTxCode(ctx context.Context, txCode string) (*PaymentRecord, error)
	ExistsTransactionCode(ctx context.Context, txCode string) (bool, error)
	WithSePayTxLock(ctx context.Context, sePayTxID int64, fn func(ctx context.Context) error) error
	ExistsSuccessSePayTxID(ctx context.Context, sePayTxID int64) (bool, error)
	FindFirstSuccessPaymentIDByBookingID(ctx context.Context, bookingID int64) (*int64, error)
	FindAllPaymentsWithDetails(ctx context.Context) ([]PaymentRecord, error)
	FindPaymentByIDWithDetails(ctx context.Context, id int64) (*PaymentRecord, error)
	FindPaymentsByBookingIDWithDetails(ctx context.Context, bookingID int64) ([]PaymentRecord, error)
	InsertPayment(ctx context.Context, p *PaymentRecord) (int64, error)
	UpdatePayment(ctx context.Context, p *PaymentRecord) error
	DeletePaymentByID(ctx context.Context, id int64) error

	LockRefundRequestByID(ctx context.Context, id int64) (*booking.RefundRequestRecord, error)
	FindPendingRefundRequestIDByBookingID(ctx context.Context, bookingID int64) (*int64, error)
	FindRefundRequestByIDWithDetails(ctx context.Context, id int64) (*booking.RefundRequestRecord, error)
	FindAllRefundRequestsWithDetails(ctx context.Context, status *domain.RefundRequestStatus) ([]booking.RefundRequestRecord, error)
	UpdateRefundRequestDecision(ctx context.Context, id int64, status domain.RefundRequestStatus, adminNote string, reviewedBy int64, reviewedAt time.Time) error
	UpdateRefundRejectionCode(ctx context.Context, id int64, code *string, updatedAt time.Time) error
	UpdateRefundProof(ctx context.Context, id int64, publicID, format string, uploadedAt time.Time) error
	InsertAuditLog(ctx context.Context, entry AuditLogRecord) error

	FindLoyaltyConfig(ctx context.Context) (*LoyaltyConfigRecord, error)
	InsertDefaultLoyaltyConfig(ctx context.Context, cfg booking.LoyaltyConfigRecord, now time.Time) error
	UpdateLoyaltyConfig(ctx context.Context, cfg booking.LoyaltyConfigRecord, now time.Time) error
	FindLoyaltyProfile(ctx context.Context, userID int64) (*LoyaltyMemberRecord, error)
	LockLoyaltyProfile(ctx context.Context, userID int64) (*LoyaltyMemberRecord, error)
	InsertLoyaltyProfile(ctx context.Context, p LoyaltyMemberRecord) error
	UpdateLoyaltyProfile(ctx context.Context, p LoyaltyMemberRecord) error
	FindAllLoyaltyMembersWithUser(ctx context.Context) ([]LoyaltyMemberRecord, error)
	FindPointLogsByUserID(ctx context.Context, userID int64, limit, offset int) ([]PointLogRecord, error)
	InsertPointLog(ctx context.Context, entry PointLogRecord) error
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
	const query = `SELECT id, email, full_name, phone FROM users WHERE id = ?`
	var (
		u     UserRecord
		phone sql.NullString
	)
	err := r.q(ctx).QueryRowContext(ctx, query, id).Scan(&u.ID, &u.Email, &u.FullName, &phone)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.Phone = nullStringPtr(phone)
	return &u, nil
}

// LockBookingByID acquires a single-table FOR UPDATE lock on bookings.
func (r *SQLRepository) LockBookingByID(ctx context.Context, id int64) (*BookingRecord, error) {
	const query = `
		SELECT id, booking_code, user_id, showtime_id, subtotal_ticket, subtotal_food,
		       discount_amount, final_amount, status, expires_at, created_at, points_used, points_discount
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
	rec.CreatedAt = nullTimePtr(createdAt)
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
	if pointsUsed.Valid {
		rec.PointsUsed = int(pointsUsed.Int64)
	}
	if rec.PointsDiscount, err = parseDecimalVND(pointsDiscRaw); err != nil {
		return nil, fmt.Errorf("parse points_discount: %w", err)
	}
	return &rec, nil
}

func (r *SQLRepository) UpdateBookingStatus(ctx context.Context, id int64, status domain.BookingStatus) error {
	_, err := r.q(ctx).ExecContext(ctx, `UPDATE bookings SET status = ? WHERE id = ?`, string(status), id)
	return err
}

func (r *SQLRepository) UpdateBookingRedemption(ctx context.Context, id int64, pointsUsed int, pointsDiscount, finalAmount int64) error {
	const query = `UPDATE bookings SET points_used = ?, points_discount = ?, final_amount = ? WHERE id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, pointsUsed, pointsDiscount, finalAmount, id)
	return err
}

func (r *SQLRepository) FailPendingPaymentsByBookingID(ctx context.Context, bookingID int64, now time.Time) error {
	_, err := r.q(ctx).ExecContext(ctx, `UPDATE payments SET status = 'FAILED', updated_at = ? WHERE booking_id = ? AND status = 'PENDING'`, now, bookingID)
	return err
}

func (r *SQLRepository) FindPaymentBookingID(ctx context.Context, id int64) (*int64, error) {
	var bookingID int64
	err := r.q(ctx).QueryRowContext(ctx, `SELECT booking_id FROM payments WHERE id = ?`, id).Scan(&bookingID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &bookingID, nil
}

func (r *SQLRepository) FindPaymentBookingIDByTxCode(ctx context.Context, txCode string) (*int64, error) {
	var bookingID int64
	err := r.q(ctx).QueryRowContext(ctx, `SELECT booking_id FROM payments WHERE transaction_code = ?`, txCode).Scan(&bookingID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &bookingID, nil
}

func (r *SQLRepository) FindSePayCandidateByBookingCode(ctx context.Context, bookingCode string) (*SePayCandidate, error) {
	const sePayQuery = `
		SELECT p.id, p.booking_id
		FROM payments p
		JOIN bookings b ON b.id = p.booking_id
		WHERE b.booking_code = ? AND p.provider = 'SEPAY'
		ORDER BY p.created_at DESC, p.id DESC
		LIMIT 1`
	var c SePayCandidate
	err := r.q(ctx).QueryRowContext(ctx, sePayQuery, bookingCode).Scan(&c.PaymentID, &c.BookingID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// HasOtherPendingPayment returns true if bookingID has another PENDING payment row distinct from excludePaymentID.
func (r *SQLRepository) HasOtherPendingPayment(ctx context.Context, bookingID, excludePaymentID int64) (bool, error) {
	const query = `
		SELECT 1
		FROM payments
		WHERE booking_id = ? AND id <> ? AND status = 'PENDING'
		LIMIT 1`
	var exists int
	err := r.q(ctx).QueryRowContext(ctx, query, bookingID, excludePaymentID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

const paymentSingleSelect = `
	SELECT id, booking_id, provider, transaction_code, amount, status,
	       paid_at, raw_response, created_at, updated_at
	FROM payments`

func (r *SQLRepository) FindPaymentByTxCode(ctx context.Context, txCode string) (*PaymentRecord, error) {
	rec, err := scanPaymentSingle(r.q(ctx).QueryRowContext(ctx, paymentSingleSelect+` WHERE transaction_code = ?`, txCode))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *SQLRepository) LockPaymentByID(ctx context.Context, id int64) (*PaymentRecord, error) {
	rec, err := scanPaymentSingle(r.q(ctx).QueryRowContext(ctx, paymentSingleSelect+` WHERE id = ? FOR UPDATE`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *SQLRepository) LockPaymentByTxCode(ctx context.Context, txCode string) (*PaymentRecord, error) {
	rec, err := scanPaymentSingle(r.q(ctx).QueryRowContext(ctx, paymentSingleSelect+` WHERE transaction_code = ? FOR UPDATE`, txCode))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *SQLRepository) ExistsTransactionCode(ctx context.Context, txCode string) (bool, error) {
	var exists int
	err := r.q(ctx).QueryRowContext(ctx, `SELECT 1 FROM payments WHERE transaction_code = ? LIMIT 1`, txCode).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// WithSePayTxLock acquires a MySQL session-level advisory lock (GET_LOCK) on a single
// dedicated connection and executes fn inside a transaction on that exact same connection.
// RELEASE_LOCK runs in defer strictly after Commit/Rollback completes so concurrent polls
// for different bookings cannot both pass ExistsSuccessSePayTxID under REPEATABLE READ.
// Must be called outside an active transaction.
func (r *SQLRepository) WithSePayTxLock(ctx context.Context, sePayTxID int64, fn func(ctx context.Context) error) error {
	if r.db == nil {
		return errors.New("database handle is nil")
	}
	if _, inTx := database.TxFromContext(ctx); inTx {
		return errors.New("WithSePayTxLock must be called outside an active transaction")
	}
	lockName := fmt.Sprintf("sepay_tx_%d", sePayTxID)
	conn, err := r.db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire connection for sepay advisory lock: %w", err)
	}
	defer func() { _ = conn.Close() }()

	var acquired sql.NullInt64
	if err := conn.QueryRowContext(ctx, `SELECT GET_LOCK(?, 5)`, lockName).Scan(&acquired); err != nil {
		return fmt.Errorf("acquire sepay advisory lock: %w", err)
	}
	if !acquired.Valid || acquired.Int64 != 1 {
		return domain.NewConflictException("SePay transaction is currently being processed, please retry")
	}
	defer func() {
		releaseCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		var released sql.NullInt64
		if err := conn.QueryRowContext(releaseCtx, `SELECT RELEASE_LOCK(?)`, lockName).Scan(&released); err != nil {
			slog.Warn("Failed to release SePay advisory lock", "lock", lockName, "error", err)
		} else if !released.Valid || released.Int64 != 1 {
			slog.Warn("SePay advisory lock was not held on release", "lock", lockName, "released_valid", released.Valid, "released", released.Int64)
		}
	}()

	return database.WithConnTx(ctx, conn, func(txCtx context.Context, _ *database.Tx) error {
		return fn(txCtx)
	})
}

// ExistsSuccessSePayTxID checks both the dedicated indexed sepay_tx_id column (V8)
// and legacy raw_response JSON (exact JSON_EXTRACT match) so IDs cannot collide.
func (r *SQLRepository) ExistsSuccessSePayTxID(ctx context.Context, sePayTxID int64) (bool, error) {
	const query = `
		SELECT 1
		FROM payments
		WHERE status = 'SUCCESS'
		  AND (sepay_tx_id = ? OR JSON_UNQUOTE(JSON_EXTRACT(raw_response, '$.sepayTransaction.id')) = ?)
		LIMIT 1`
	txIDStr := strconv.FormatInt(sePayTxID, 10)
	var exists int
	err := r.q(ctx).QueryRowContext(ctx, query, txIDStr, txIDStr).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// SetPaymentSePayTxID records the unique SePay transaction ID on payments.sepay_tx_id (V8).
func (r *SQLRepository) SetPaymentSePayTxID(ctx context.Context, paymentID int64, sePayTxID string) error {
	_, err := r.q(ctx).ExecContext(ctx, `UPDATE payments SET sepay_tx_id = ? WHERE id = ?`, sePayTxID, paymentID)
	return err
}

// LockPendingRefundRequestIDByBookingID locks a pending refund request row BEFORE bookings/payments
// to keep global lock order refund_requests -> bookings -> payments (prevents AB-BA deadlock, PM-2).
func (r *SQLRepository) LockPendingRefundRequestIDByBookingID(ctx context.Context, bookingID int64) (*int64, error) {
	var id int64
	err := r.q(ctx).QueryRowContext(
		ctx,
		`SELECT id FROM refund_requests WHERE booking_id = ? AND status = 'PENDING' ORDER BY id ASC LIMIT 1 FOR UPDATE`,
		bookingID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func (r *SQLRepository) FindFirstSuccessPaymentIDByBookingID(ctx context.Context, bookingID int64) (*int64, error) {
	var id int64
	err := r.q(ctx).QueryRowContext(
		ctx,
		`SELECT id FROM payments WHERE booking_id = ? AND status = 'SUCCESS' ORDER BY id ASC LIMIT 1`,
		bookingID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

const paymentWithDetailsSelect = `
	SELECT p.id, p.booking_id, b.booking_code, b.final_amount, u.full_name, u.email,
	       p.provider, p.transaction_code, p.amount, p.status,
	       p.paid_at, p.raw_response, p.created_at, p.updated_at
	FROM payments p
	LEFT JOIN bookings b ON b.id = p.booking_id
	LEFT JOIN users u ON u.id = b.user_id`

func (r *SQLRepository) FindAllPaymentsWithDetails(ctx context.Context) ([]PaymentRecord, error) {
	return r.queryPaymentsWithDetails(ctx, paymentWithDetailsSelect+` ORDER BY p.created_at DESC`)
}

func (r *SQLRepository) FindPaymentByIDWithDetails(ctx context.Context, id int64) (*PaymentRecord, error) {
	rec, err := scanPaymentWithDetails(r.q(ctx).QueryRowContext(ctx, paymentWithDetailsSelect+` WHERE p.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *SQLRepository) FindPaymentsByBookingIDWithDetails(ctx context.Context, bookingID int64) ([]PaymentRecord, error) {
	return r.queryPaymentsWithDetails(ctx, paymentWithDetailsSelect+` WHERE p.booking_id = ? ORDER BY p.created_at DESC`, bookingID)
}

func (r *SQLRepository) queryPaymentsWithDetails(ctx context.Context, query string, args ...any) ([]PaymentRecord, error) {
	rows, err := r.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]PaymentRecord, 0)
	for rows.Next() {
		rec, err := scanPaymentWithDetails(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) InsertPayment(ctx context.Context, p *PaymentRecord) (int64, error) {
	const query = `
		INSERT INTO payments (
			booking_id, provider, transaction_code, amount, status,
			paid_at, raw_response, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := r.q(ctx).ExecContext(
		ctx,
		query,
		p.BookingID,
		string(p.Provider),
		nullableString(p.TransactionCode),
		p.Amount,
		string(p.Status),
		nullableTime(p.PaidAt),
		nullableString(p.RawResponse),
		nullableTime(p.CreatedAt),
		nullableTime(p.UpdatedAt),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SQLRepository) UpdatePayment(ctx context.Context, p *PaymentRecord) error {
	const query = `
		UPDATE payments
		SET provider = ?, transaction_code = ?, amount = ?, status = ?,
		    paid_at = ?, raw_response = ?, updated_at = ?
		WHERE id = ?`
	_, err := r.q(ctx).ExecContext(
		ctx,
		query,
		string(p.Provider),
		nullableString(p.TransactionCode),
		p.Amount,
		string(p.Status),
		nullableTime(p.PaidAt),
		nullableString(p.RawResponse),
		nullableTime(p.UpdatedAt),
		p.ID,
	)
	return err
}

func (r *SQLRepository) DeletePaymentByID(ctx context.Context, id int64) error {
	_, err := r.q(ctx).ExecContext(ctx, `DELETE FROM payments WHERE id = ?`, id)
	return err
}

// LockRefundRequestByID acquires a single-table FOR UPDATE lock on refund_requests.
func (r *SQLRepository) LockRefundRequestByID(ctx context.Context, id int64) (*booking.RefundRequestRecord, error) {
	const query = `
		SELECT id, booking_id, user_id, payment_id, amount, reason, status,
		       admin_note, reviewed_by, reviewed_at, created_at
		FROM refund_requests
		WHERE id = ? FOR UPDATE`
	var (
		rec          booking.RefundRequestRecord
		bookingID    sql.NullInt64
		userID       sql.NullInt64
		paymentID    sql.NullInt64
		amountRaw    any
		statusRaw    string
		adminNote    sql.NullString
		reviewedByID sql.NullInt64
		reviewedAt   sql.NullTime
	)
	err := r.q(ctx).QueryRowContext(ctx, query, id).Scan(
		&rec.ID, &bookingID, &userID, &paymentID, &amountRaw,
		&rec.Reason, &statusRaw, &adminNote, &reviewedByID, &reviewedAt, &rec.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rec.BookingID = nullInt64Ptr(bookingID)
	rec.UserID = nullInt64Ptr(userID)
	rec.PaymentID = nullInt64Ptr(paymentID)
	if rec.Amount, err = parseDecimalVND(amountRaw); err != nil {
		return nil, fmt.Errorf("parse refund_requests.amount: %w", err)
	}
	parsedStatus, err := domain.ParseRefundRequestStatus(statusRaw)
	if err != nil {
		return nil, fmt.Errorf("parse refund_requests.status: %w", err)
	}
	rec.Status = parsedStatus
	rec.AdminNote = nullStringPtr(adminNote)
	rec.ReviewedByID = nullInt64Ptr(reviewedByID)
	rec.ReviewedAt = nullTimePtr(reviewedAt)
	return &rec, nil
}

const refundRequestWithDetailsSelect = `
	SELECT r.id, r.booking_id, b.booking_code, m.title, st.start_time,
	       r.user_id, u.full_name, u.email, r.payment_id, r.amount,
	       r.reason, r.status, r.admin_note, r.reviewed_by, rv.full_name,
	       r.reviewed_at, r.created_at,
	       r.bank_bin, r.bank_name, r.bank_short_name, r.bank_logo_url,
	       r.bank_account_no, r.bank_account_name,
	       r.proof_public_id, r.proof_format, r.proof_uploaded_at,
	       r.rejection_reason_code, r.updated_at
	FROM refund_requests r
	LEFT JOIN bookings b ON b.id = r.booking_id
	LEFT JOIN showtimes st ON st.id = b.showtime_id
	LEFT JOIN movies m ON m.id = st.movie_id
	LEFT JOIN users u ON u.id = r.user_id
	LEFT JOIN users rv ON rv.id = r.reviewed_by`

func (r *SQLRepository) FindPendingRefundRequestIDByBookingID(ctx context.Context, bookingID int64) (*int64, error) {
	var id int64
	err := r.q(ctx).QueryRowContext(
		ctx,
		`SELECT id FROM refund_requests WHERE booking_id = ? AND status = 'PENDING' ORDER BY id DESC LIMIT 1`,
		bookingID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func (r *SQLRepository) FindRefundRequestByIDWithDetails(ctx context.Context, id int64) (*booking.RefundRequestRecord, error) {
	rec, err := scanRefundRequestWithDetails(r.q(ctx).QueryRowContext(ctx, refundRequestWithDetailsSelect+` WHERE r.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *SQLRepository) FindAllRefundRequestsWithDetails(ctx context.Context, status *domain.RefundRequestStatus) ([]booking.RefundRequestRecord, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if status != nil {
		rows, err = r.q(ctx).QueryContext(ctx, refundRequestWithDetailsSelect+` WHERE r.status = ? ORDER BY r.created_at DESC`, string(*status))
	} else {
		rows, err = r.q(ctx).QueryContext(ctx, refundRequestWithDetailsSelect+` ORDER BY r.created_at DESC`)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]booking.RefundRequestRecord, 0)
	for rows.Next() {
		rec, err := scanRefundRequestWithDetails(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) UpdateRefundRequestDecision(
	ctx context.Context,
	id int64,
	status domain.RefundRequestStatus,
	adminNote string,
	reviewedBy int64,
	reviewedAt time.Time,
) error {
	const query = `
		UPDATE refund_requests
		SET status = ?, admin_note = ?, reviewed_by = ?, reviewed_at = ?
		WHERE id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, string(status), adminNote, reviewedBy, reviewedAt, id)
	return err
}

func (r *SQLRepository) UpdateRefundRejectionCode(ctx context.Context, id int64, code *string, updatedAt time.Time) error {
	var codeArg sql.NullString
	if code != nil && strings.TrimSpace(*code) != "" {
		codeArg = sql.NullString{String: strings.ToUpper(strings.TrimSpace(*code)), Valid: true}
	}
	const query = `UPDATE refund_requests SET rejection_reason_code = ?, updated_at = ? WHERE id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, codeArg, updatedAt, id)
	return err
}

func (r *SQLRepository) UpdateRefundProof(ctx context.Context, id int64, publicID, format string, uploadedAt time.Time) error {
	const query = `UPDATE refund_requests SET proof_public_id = ?, proof_format = ?, proof_uploaded_at = ?, updated_at = ? WHERE id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, publicID, format, uploadedAt, uploadedAt, id)
	return err
}

func (r *SQLRepository) InsertAuditLog(ctx context.Context, entry AuditLogRecord) error {
	const query = `
		INSERT INTO audit_logs (user_id, action, entity_name, entity_id, old_data, new_data, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`
	_, err := r.q(ctx).ExecContext(
		ctx,
		query,
		nullableInt64(entry.UserID),
		entry.Action,
		entry.EntityName,
		entry.EntityID,
		nullableString(entry.OldData),
		nullableString(entry.NewData),
		entry.CreatedAt,
	)
	return err
}

func (r *SQLRepository) FindLoyaltyConfig(ctx context.Context) (*LoyaltyConfigRecord, error) {
	const query = `
		SELECT id, vnd_per_point, point_redeem_value_vnd, max_redeem_percent,
		       silver_min_points, silver_min_spend, silver_min_tickets, silver_multiplier,
		       gold_min_points, gold_min_spend, gold_min_tickets, gold_multiplier,
		       platinum_min_points, platinum_min_spend, platinum_min_tickets, platinum_multiplier,
		       updated_at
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
		updatedAt sql.NullTime
	)
	err := r.q(ctx).QueryRowContext(ctx, query, loyaltyConfigSingletonID).Scan(
		&cfg.ID, &vndPerRaw, &redeemRaw, &cfg.MaxRedeemPercent,
		&cfg.SilverMinPoints, &sSpendRaw, &cfg.SilverMinTickets, &sMultRaw,
		&cfg.GoldMinPoints, &gSpendRaw, &cfg.GoldMinTickets, &gMultRaw,
		&cfg.PlatinumMinPoints, &pSpendRaw, &cfg.PlatinumMinTickets, &pMultRaw,
		&updatedAt,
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
	cfg.UpdatedAt = nullTimePtr(updatedAt)
	return &cfg, nil
}

func (r *SQLRepository) InsertDefaultLoyaltyConfig(ctx context.Context, cfg booking.LoyaltyConfigRecord, now time.Time) error {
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
		cfg.SilverMinPoints, cfg.SilverMinSpend, cfg.SilverMinTickets, booking.FormatMultiplierBps(cfg.SilverMultBps),
		cfg.GoldMinPoints, cfg.GoldMinSpend, cfg.GoldMinTickets, booking.FormatMultiplierBps(cfg.GoldMultBps),
		cfg.PlatinumMinPoints, cfg.PlatinumMinSpend, cfg.PlatinumMinTickets, booking.FormatMultiplierBps(cfg.PlatinumMultBps),
		now,
	)
	return err
}

func (r *SQLRepository) UpdateLoyaltyConfig(ctx context.Context, cfg booking.LoyaltyConfigRecord, now time.Time) error {
	const query = `
		UPDATE loyalty_configs
		SET vnd_per_point = ?, point_redeem_value_vnd = ?, max_redeem_percent = ?,
		    silver_min_points = ?, silver_min_spend = ?, silver_min_tickets = ?, silver_multiplier = ?,
		    gold_min_points = ?, gold_min_spend = ?, gold_min_tickets = ?, gold_multiplier = ?,
		    platinum_min_points = ?, platinum_min_spend = ?, platinum_min_tickets = ?, platinum_multiplier = ?,
		    updated_at = ?
		WHERE id = ?`
	_, err := r.q(ctx).ExecContext(
		ctx,
		query,
		cfg.VNDPerPoint, cfg.PointRedeemVND, cfg.MaxRedeemPercent,
		cfg.SilverMinPoints, cfg.SilverMinSpend, cfg.SilverMinTickets, booking.FormatMultiplierBps(cfg.SilverMultBps),
		cfg.GoldMinPoints, cfg.GoldMinSpend, cfg.GoldMinTickets, booking.FormatMultiplierBps(cfg.GoldMultBps),
		cfg.PlatinumMinPoints, cfg.PlatinumMinSpend, cfg.PlatinumMinTickets, booking.FormatMultiplierBps(cfg.PlatinumMultBps),
		now,
		loyaltyConfigSingletonID,
	)
	return err
}

func (r *SQLRepository) FindLoyaltyProfile(ctx context.Context, userID int64) (*LoyaltyMemberRecord, error) {
	const query = `
		SELECT user_id, current_points, total_earned, total_spend, total_tickets, tier, updated_at
		FROM loyalty_points
		WHERE user_id = ?`
	return r.scanLoyaltyMember(r.q(ctx).QueryRowContext(ctx, query, userID))
}

func (r *SQLRepository) LockLoyaltyProfile(ctx context.Context, userID int64) (*LoyaltyMemberRecord, error) {
	const query = `
		SELECT user_id, current_points, total_earned, total_spend, total_tickets, tier, updated_at
		FROM loyalty_points
		WHERE user_id = ? FOR UPDATE`
	return r.scanLoyaltyMember(r.q(ctx).QueryRowContext(ctx, query, userID))
}

func (r *SQLRepository) scanLoyaltyMember(row *sql.Row) (*LoyaltyMemberRecord, error) {
	var (
		rec       LoyaltyMemberRecord
		spendRaw  any
		tierRaw   sql.NullString
		updatedAt sql.NullTime
	)
	err := row.Scan(
		&rec.UserID, &rec.CurrentPoints, &rec.TotalEarned, &spendRaw, &rec.TotalTickets, &tierRaw, &updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if rec.TotalSpend, err = parseDecimalVND(spendRaw); err != nil {
		return nil, fmt.Errorf("parse loyalty_points.total_spend: %w", err)
	}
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

func (r *SQLRepository) InsertLoyaltyProfile(ctx context.Context, p LoyaltyMemberRecord) error {
	const query = `
		INSERT INTO loyalty_points (user_id, current_points, total_earned, total_spend, total_tickets, tier, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`
	_, err := r.q(ctx).ExecContext(ctx, query, p.UserID, p.CurrentPoints, p.TotalEarned, p.TotalSpend, p.TotalTickets, string(p.Tier), nullableTime(p.UpdatedAt))
	return err
}

func (r *SQLRepository) UpdateLoyaltyProfile(ctx context.Context, p LoyaltyMemberRecord) error {
	const query = `
		UPDATE loyalty_points
		SET current_points = ?, total_earned = ?, total_spend = ?, total_tickets = ?, tier = ?, updated_at = ?
		WHERE user_id = ?`
	_, err := r.q(ctx).ExecContext(ctx, query, p.CurrentPoints, p.TotalEarned, p.TotalSpend, p.TotalTickets, string(p.Tier), nullableTime(p.UpdatedAt), p.UserID)
	return err
}

func (r *SQLRepository) FindAllLoyaltyMembersWithUser(ctx context.Context) ([]LoyaltyMemberRecord, error) {
	const query = `
		SELECT lp.user_id, u.full_name, u.email, lp.current_points, lp.total_earned,
		       lp.total_spend, lp.total_tickets, lp.tier, lp.updated_at
		FROM loyalty_points lp
		JOIN users u ON u.id = lp.user_id
		ORDER BY lp.total_earned DESC`
	rows, err := r.q(ctx).QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]LoyaltyMemberRecord, 0)
	for rows.Next() {
		var (
			rec       LoyaltyMemberRecord
			fullName  sql.NullString
			email     sql.NullString
			spendRaw  any
			tierRaw   sql.NullString
			updatedAt sql.NullTime
		)
		if err := rows.Scan(
			&rec.UserID, &fullName, &email, &rec.CurrentPoints, &rec.TotalEarned,
			&spendRaw, &rec.TotalTickets, &tierRaw, &updatedAt,
		); err != nil {
			return nil, err
		}
		rec.FullName = nullStringPtr(fullName)
		rec.Email = nullStringPtr(email)
		if rec.TotalSpend, err = parseDecimalVND(spendRaw); err != nil {
			return nil, fmt.Errorf("parse loyalty_points.total_spend: %w", err)
		}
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
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) FindPointLogsByUserID(ctx context.Context, userID int64, limit, offset int) ([]PointLogRecord, error) {
	const query = `
		SELECT pl.id, pl.booking_id, b.booking_code, pl.change_amount,
		       pl.action_type, pl.reason, pl.created_at
		FROM point_logs pl
		LEFT JOIN bookings b ON b.id = pl.booking_id
		WHERE pl.user_id = ?
		ORDER BY pl.created_at DESC
		LIMIT ? OFFSET ?`
	rows, err := r.q(ctx).QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]PointLogRecord, 0)
	for rows.Next() {
		var (
			rec         PointLogRecord
			bookingID   sql.NullInt64
			bookingCode sql.NullString
			actionRaw   sql.NullString
			reason      sql.NullString
			createdAt   sql.NullTime
		)
		if err := rows.Scan(&rec.ID, &bookingID, &bookingCode, &rec.ChangeAmount, &actionRaw, &reason, &createdAt); err != nil {
			return nil, err
		}
		rec.UserID = userID
		rec.BookingID = nullInt64Ptr(bookingID)
		rec.BookingCode = nullStringPtr(bookingCode)
		if actionRaw.Valid {
			parsed, err := domain.ParsePointActionType(actionRaw.String)
			if err != nil {
				return nil, fmt.Errorf("parse point_logs.action_type: %w", err)
			}
			rec.ActionType = &parsed
		}
		rec.Reason = nullStringPtr(reason)
		rec.CreatedAt = nullTimePtr(createdAt)
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *SQLRepository) InsertPointLog(ctx context.Context, entry PointLogRecord) error {
	const query = `
		INSERT INTO point_logs (user_id, booking_id, change_amount, action_type, reason, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`
	var actionVal any
	if entry.ActionType != nil {
		actionVal = string(*entry.ActionType)
	}
	_, err := r.q(ctx).ExecContext(
		ctx,
		query,
		entry.UserID,
		nullableInt64(entry.BookingID),
		entry.ChangeAmount,
		actionVal,
		nullableString(entry.Reason),
		nullableTime(entry.CreatedAt),
	)
	return err
}

// --- Scanners & Helpers ---

type rowScanner interface {
	Scan(dest ...any) error
}

func scanPaymentSingle(s rowScanner) (PaymentRecord, error) {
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
	if err := s.Scan(
		&rec.ID, &rec.BookingID, &providerRaw, &txCode, &amountRaw,
		&statusRaw, &paidAt, &rawResp, &createdAt, &updatedAt,
	); err != nil {
		return rec, err
	}
	return finishPaymentScan(rec, providerRaw, txCode, amountRaw, statusRaw, paidAt, rawResp, createdAt, updatedAt)
}

func scanPaymentWithDetails(s rowScanner) (PaymentRecord, error) {
	var (
		rec                PaymentRecord
		bookingCode        sql.NullString
		bookingFinalAmtRaw any
		userFullName       sql.NullString
		userEmail          sql.NullString
		providerRaw        string
		txCode             sql.NullString
		amountRaw          any
		statusRaw          sql.NullString
		paidAt             sql.NullTime
		rawResp            sql.NullString
		createdAt          sql.NullTime
		updatedAt          sql.NullTime
	)
	if err := s.Scan(
		&rec.ID, &rec.BookingID, &bookingCode, &bookingFinalAmtRaw, &userFullName, &userEmail,
		&providerRaw, &txCode, &amountRaw, &statusRaw,
		&paidAt, &rawResp, &createdAt, &updatedAt,
	); err != nil {
		return rec, err
	}
	var err error
	rec.BookingCode = nullStringPtr(bookingCode)
	if rec.BookingFinalAmount, err = parseNullableDecimalVND(bookingFinalAmtRaw); err != nil {
		return rec, fmt.Errorf("parse booking final_amount: %w", err)
	}
	rec.UserFullName = nullStringPtr(userFullName)
	rec.UserEmail = nullStringPtr(userEmail)
	return finishPaymentScan(rec, providerRaw, txCode, amountRaw, statusRaw, paidAt, rawResp, createdAt, updatedAt)
}

func finishPaymentScan(
	rec PaymentRecord,
	providerRaw string,
	txCode sql.NullString,
	amountRaw any,
	statusRaw sql.NullString,
	paidAt sql.NullTime,
	rawResp sql.NullString,
	createdAt sql.NullTime,
	updatedAt sql.NullTime,
) (PaymentRecord, error) {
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

func scanRefundRequestWithDetails(s rowScanner) (booking.RefundRequestRecord, error) {
	var (
		rec                 booking.RefundRequestRecord
		bookingID           sql.NullInt64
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
	if err := s.Scan(
		&rec.ID, &bookingID, &bookingCode, &movieTitle, &startTime,
		&userID, &userFullName, &userEmail, &paymentID, &amountRaw,
		&rec.Reason, &statusRaw, &adminNote,
		&reviewedByID, &reviewedByNm, &reviewedAt, &rec.CreatedAt,
		&bankBIN, &bankName, &bankShortName, &bankLogoURL,
		&bankAccountNo, &bankAccountName,
		&proofPublicID, &proofFormat, &proofUploadedAt,
		&rejectionReasonCode, &updatedAt,
	); err != nil {
		return rec, err
	}
	rec.BookingID = nullInt64Ptr(bookingID)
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
		return rec, fmt.Errorf("parse refund_requests.amount: %w", err)
	}
	rec.Amount = amount
	parsedStatus, err := domain.ParseRefundRequestStatus(statusRaw)
	if err != nil {
		return rec, fmt.Errorf("parse refund_requests.status: %w", err)
	}
	rec.Status = parsedStatus
	rec.AdminNote = nullStringPtr(adminNote)
	rec.ReviewedByID = nullInt64Ptr(reviewedByID)
	rec.ReviewedByName = nullStringPtr(reviewedByNm)
	rec.ReviewedAt = nullTimePtr(reviewedAt)
	return rec, nil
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
	q := new(big.Int).Quo(rat.Num(), rat.Denom())
	if !q.IsInt64() {
		return 0, fmt.Errorf("decimal overflows int64: %q", raw)
	}
	return q.Int64(), nil
}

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
