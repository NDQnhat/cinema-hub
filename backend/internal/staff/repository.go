package staff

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

// Repository defines all parameterized SQL operations for Wave 5B.
type Repository interface {
	FindTicketByQRToken(ctx context.Context, qrToken string) (*TicketScanTarget, error)
	FindTicketByQRURL(ctx context.Context, qrURL string) (*TicketScanTarget, error)
	FindTicketByCodeAndQRToken(ctx context.Context, ticketCode, qrToken string) (*TicketScanTarget, error)
	LockBookingByID(ctx context.Context, id int64) (*LockedBooking, error)
	LockTicketByID(ctx context.Context, id int64) (*LockedTicket, error)
	FindBookingDetailBookingID(ctx context.Context, detailID int64) (*int64, error)
	FindShowtimeCheckInfo(ctx context.Context, showtimeID int64) (*ShowtimeCheckInfo, error)
	UserExistsByID(ctx context.Context, id int64) (bool, error)
	MarkTicketCheckedIn(ctx context.Context, ticketID int64, checkedInAt time.Time) error
	UpdateBookingStatus(ctx context.Context, bookingID int64, status domain.BookingStatus) error
	InsertTicketScan(ctx context.Context, ticketID, staffID int64, action domain.ScanAction, createdAt time.Time) error

	LockConcessionByID(ctx context.Context, id int64) (*LockedConcession, error)
	DecrementConcessionStock(ctx context.Context, id int64, quantity int) error
	InsertBookingConcession(ctx context.Context, bookingID, concessionID int64, quantity int, unitPrice int64) error
	UpdateBookingTotals(ctx context.Context, bookingID, subtotalFood, finalAmount int64) error
	FailPendingPaymentsByBookingID(ctx context.Context, bookingID int64, now time.Time) error

	FindUserIDByEmail(ctx context.Context, email string) (*int64, error)
	FindRoleBySlug(ctx context.Context, slug string) (*RoleRecord, error)
	CreateRole(ctx context.Context, name, slug string) (int, error)
	CreateWalkInUser(ctx context.Context, email, fullName, passwordHash string, now time.Time) (int64, error)
	AssignUserRole(ctx context.Context, userID int64, roleID int) error

	SearchCustomers(ctx context.Context, query string) ([]UserRecord, error)
}

type sqlExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// SQLRepository implements Repository using MySQL parameterized queries.
type SQLRepository struct {
	db *sql.DB
}

// NewSQLRepository creates a SQL-backed staff repository.
func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

func (r *SQLRepository) execer(ctx context.Context) sqlExecer {
	if tx, ok := database.TxFromContext(ctx); ok {
		return tx
	}
	return r.db
}

const (
	findTicketByQRTokenSQL = `SELECT t.id, bd.booking_id
FROM tickets t
LEFT JOIN booking_details bd ON bd.id = t.booking_detail_id
WHERE t.qr_token = ?
LIMIT 1`

	findTicketByQRURLSQL = `SELECT t.id, bd.booking_id
FROM tickets t
LEFT JOIN booking_details bd ON bd.id = t.booking_detail_id
WHERE t.qr_url = ?
LIMIT 1`

	findTicketByCodeAndQRTokenSQL = `SELECT t.id, bd.booking_id
FROM tickets t
LEFT JOIN booking_details bd ON bd.id = t.booking_detail_id
WHERE t.ticket_code = ? AND t.qr_token = ?
LIMIT 1`

	lockBookingByIDSQL = `SELECT id, showtime_id, status, subtotal_ticket, subtotal_food, discount_amount, points_used, points_discount, final_amount, expires_at
FROM bookings
WHERE id = ?
FOR UPDATE`

	lockTicketByIDSQL = `SELECT id, booking_detail_id, ticket_code, qr_token, qr_url, status,
       CASE WHEN checked_in IS NULL THEN NULL WHEN checked_in = b'1' THEN 1 ELSE 0 END AS checked_in,
       checked_in_at, created_at
FROM tickets
WHERE id = ?
FOR UPDATE`

	lockConcessionByIDSQL = `SELECT id, name, price, stock,
       CASE WHEN is_active IS NULL THEN NULL WHEN is_active = b'1' THEN 1 ELSE 0 END AS is_active
FROM concessions
WHERE id = ?
FOR UPDATE`

	searchCustomersBaseSQL = `SELECT u.id, u.email, u.phone, u.full_name, u.avatar_url, u.date_of_birth, u.gender,
       CASE WHEN u.is_active IS NULL THEN NULL WHEN u.is_active = b'1' THEN 1 ELSE 0 END AS is_active,
       u.email_verified_at, u.last_login_at, u.created_at, u.updated_at,
       r.id, r.name, r.slug
FROM users u
LEFT JOIN user_roles ur ON ur.user_id = u.id
LEFT JOIN roles r ON r.id = ur.role_id
WHERE NOT EXISTS (
    SELECT 1 FROM user_roles ur2
    JOIN roles r2 ON r2.id = ur2.role_id
    WHERE ur2.user_id = u.id
      AND UPPER(r2.slug) IN ('ROLE_ADMIN', 'ROLE_STAFF')
)`
)

func (r *SQLRepository) FindTicketByQRToken(ctx context.Context, qrToken string) (*TicketScanTarget, error) {
	return r.scanTicketTarget(ctx, findTicketByQRTokenSQL, qrToken)
}

func (r *SQLRepository) FindTicketByQRURL(ctx context.Context, qrURL string) (*TicketScanTarget, error) {
	return r.scanTicketTarget(ctx, findTicketByQRURLSQL, qrURL)
}

func (r *SQLRepository) FindTicketByCodeAndQRToken(ctx context.Context, ticketCode, qrToken string) (*TicketScanTarget, error) {
	return r.scanTicketTarget(ctx, findTicketByCodeAndQRTokenSQL, ticketCode, qrToken)
}

func (r *SQLRepository) scanTicketTarget(ctx context.Context, query string, args ...any) (*TicketScanTarget, error) {
	var (
		target    TicketScanTarget
		bookingID sql.NullInt64
	)
	err := r.execer(ctx).QueryRowContext(ctx, query, args...).Scan(&target.TicketID, &bookingID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if bookingID.Valid {
		v := bookingID.Int64
		target.BookingID = &v
	}
	return &target, nil
}

func (r *SQLRepository) LockBookingByID(ctx context.Context, id int64) (*LockedBooking, error) {
	var (
		rec            LockedBooking
		showtimeID     sql.NullInt64
		statusRaw      sql.NullString
		subtotalTicket nullDecimalInt64
		subtotalFood   nullDecimalInt64
		discountAmount nullDecimalInt64
		pointsUsed     sql.NullInt64
		pointsDiscount nullDecimalInt64
		finalAmount    decimalInt64
	)
	err := r.execer(ctx).QueryRowContext(ctx, lockBookingByIDSQL, id).Scan(
		&rec.ID,
		&showtimeID,
		&statusRaw,
		&subtotalTicket,
		&subtotalFood,
		&discountAmount,
		&pointsUsed,
		&pointsDiscount,
		&finalAmount,
		&rec.ExpiresAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if showtimeID.Valid {
		v := showtimeID.Int64
		rec.ShowtimeID = &v
	}
	if statusRaw.Valid {
		parsed, err := domain.ParseBookingStatus(statusRaw.String)
		if err != nil {
			return nil, err
		}
		rec.Status = parsed
	}
	if subtotalTicket.Valid {
		v := subtotalTicket.Int64
		rec.SubtotalTicket = &v
	}
	if subtotalFood.Valid {
		v := subtotalFood.Int64
		rec.SubtotalFood = &v
	}
	if discountAmount.Valid {
		v := discountAmount.Int64
		rec.DiscountAmount = &v
	}
	if pointsUsed.Valid {
		rec.PointsUsed = int(pointsUsed.Int64)
	}
	if pointsDiscount.Valid {
		v := pointsDiscount.Int64
		rec.PointsDiscount = &v
	}
	rec.FinalAmount = int64(finalAmount)
	return &rec, nil
}

func (r *SQLRepository) LockTicketByID(ctx context.Context, id int64) (*LockedTicket, error) {
	var (
		rec             LockedTicket
		bookingDetailID sql.NullInt64
		qrURL           sql.NullString
		statusRaw       sql.NullString
		checkedIn       nullBitBool
		checkedInAt     sql.NullTime
		createdAt       sql.NullTime
	)
	err := r.execer(ctx).QueryRowContext(ctx, lockTicketByIDSQL, id).Scan(
		&rec.ID,
		&bookingDetailID,
		&rec.TicketCode,
		&rec.QRToken,
		&qrURL,
		&statusRaw,
		&checkedIn,
		&checkedInAt,
		&createdAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if bookingDetailID.Valid {
		v := bookingDetailID.Int64
		rec.BookingDetailID = &v
	}
	rec.QRURL = nullStringPtr(qrURL)
	if statusRaw.Valid {
		parsed, err := domain.ParseTicketStatus(statusRaw.String)
		if err != nil {
			return nil, err
		}
		rec.Status = parsed
	}
	rec.CheckedIn = checkedIn.Ptr()
	rec.CheckedInAt = nullTimePtr(checkedInAt)
	rec.CreatedAt = nullTimePtr(createdAt)
	return &rec, nil
}

func (r *SQLRepository) FindBookingDetailBookingID(ctx context.Context, detailID int64) (*int64, error) {
	var bookingID sql.NullInt64
	err := r.execer(ctx).QueryRowContext(ctx, `SELECT booking_id FROM booking_details WHERE id = ?`, detailID).Scan(&bookingID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !bookingID.Valid {
		return nil, nil
	}
	v := bookingID.Int64
	return &v, nil
}

func (r *SQLRepository) FindShowtimeCheckInfo(ctx context.Context, showtimeID int64) (*ShowtimeCheckInfo, error) {
	var (
		info      ShowtimeCheckInfo
		statusRaw sql.NullString
		endTime   sql.NullTime
	)
	err := r.execer(ctx).QueryRowContext(ctx, `SELECT status, end_time FROM showtimes WHERE id = ?`, showtimeID).Scan(&statusRaw, &endTime)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if statusRaw.Valid {
		parsed, err := domain.ParseShowtimeStatus(statusRaw.String)
		if err != nil {
			return nil, err
		}
		info.Status = parsed
	}
	info.EndTime = nullTimePtr(endTime)
	return &info, nil
}

func (r *SQLRepository) UserExistsByID(ctx context.Context, id int64) (bool, error) {
	var foundID int64
	err := r.execer(ctx).QueryRowContext(ctx, `SELECT id FROM users WHERE id = ?`, id).Scan(&foundID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *SQLRepository) MarkTicketCheckedIn(ctx context.Context, ticketID int64, checkedInAt time.Time) error {
	_, err := r.execer(ctx).ExecContext(
		ctx,
		`UPDATE tickets SET checked_in = b'1', checked_in_at = ?, status = ? WHERE id = ?`,
		checkedInAt,
		string(domain.TicketStatusUsed),
		ticketID,
	)
	return err
}

func (r *SQLRepository) UpdateBookingStatus(ctx context.Context, bookingID int64, status domain.BookingStatus) error {
	_, err := r.execer(ctx).ExecContext(
		ctx,
		`UPDATE bookings SET status = ? WHERE id = ?`,
		string(status),
		bookingID,
	)
	return err
}

func (r *SQLRepository) InsertTicketScan(ctx context.Context, ticketID, staffID int64, action domain.ScanAction, createdAt time.Time) error {
	_, err := r.execer(ctx).ExecContext(
		ctx,
		`INSERT INTO ticket_scans (ticket_id, staff_id, action, gate, note, created_at) VALUES (?, ?, ?, NULL, NULL, ?)`,
		ticketID,
		staffID,
		string(action),
		createdAt,
	)
	return err
}

func (r *SQLRepository) LockConcessionByID(ctx context.Context, id int64) (*LockedConcession, error) {
	var (
		rec      LockedConcession
		price    decimalInt64
		isActive nullBitBool
	)
	err := r.execer(ctx).QueryRowContext(ctx, lockConcessionByIDSQL, id).Scan(
		&rec.ID,
		&rec.Name,
		&price,
		&rec.Stock,
		&isActive,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rec.Price = int64(price)
	rec.IsActive = isActive.Ptr()
	return &rec, nil
}

func (r *SQLRepository) DecrementConcessionStock(ctx context.Context, id int64, quantity int) error {
	_, err := r.execer(ctx).ExecContext(
		ctx,
		`UPDATE concessions SET stock = stock - ? WHERE id = ?`,
		quantity,
		id,
	)
	return err
}

func (r *SQLRepository) InsertBookingConcession(ctx context.Context, bookingID, concessionID int64, quantity int, unitPrice int64) error {
	var existingID int64
	err := r.execer(ctx).QueryRowContext(
		ctx,
		`SELECT id FROM booking_concessions WHERE booking_id = ? AND concession_id = ? ORDER BY id ASC LIMIT 1 FOR UPDATE`,
		bookingID,
		concessionID,
	).Scan(&existingID)
	if err == nil {
		_, updErr := r.execer(ctx).ExecContext(
			ctx,
			`UPDATE booking_concessions SET quantity = quantity + ?, unit_price = ? WHERE id = ?`,
			quantity,
			unitPrice,
			existingID,
		)
		return updErr
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	_, err = r.execer(ctx).ExecContext(
		ctx,
		`INSERT INTO booking_concessions (booking_id, concession_id, quantity, unit_price) VALUES (?, ?, ?, ?)`,
		bookingID,
		concessionID,
		quantity,
		unitPrice,
	)
	return err
}

func (r *SQLRepository) UpdateBookingTotals(ctx context.Context, bookingID, subtotalFood, finalAmount int64) error {
	_, err := r.execer(ctx).ExecContext(
		ctx,
		`UPDATE bookings SET subtotal_food = ?, final_amount = ? WHERE id = ?`,
		subtotalFood,
		finalAmount,
		bookingID,
	)
	return err
}

func (r *SQLRepository) FailPendingPaymentsByBookingID(ctx context.Context, bookingID int64, now time.Time) error {
	_, err := r.execer(ctx).ExecContext(
		ctx,
		`UPDATE payments SET status = 'FAILED', updated_at = ? WHERE booking_id = ? AND status = 'PENDING'`,
		now,
		bookingID,
	)
	return err
}

func (r *SQLRepository) FindUserIDByEmail(ctx context.Context, email string) (*int64, error) {
	var id int64
	err := r.execer(ctx).QueryRowContext(ctx, `SELECT id FROM users WHERE LOWER(email) = LOWER(?) LIMIT 1`, email).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func (r *SQLRepository) FindRoleBySlug(ctx context.Context, slug string) (*RoleRecord, error) {
	var role RoleRecord
	err := r.execer(ctx).QueryRowContext(ctx, `SELECT id, name, slug FROM roles WHERE slug = ?`, slug).Scan(&role.ID, &role.Name, &role.Slug)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *SQLRepository) CreateRole(ctx context.Context, name, slug string) (int, error) {
	res, err := r.execer(ctx).ExecContext(ctx, `INSERT INTO roles (name, slug) VALUES (?, ?)`, name, slug)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func (r *SQLRepository) CreateWalkInUser(ctx context.Context, email, fullName, passwordHash string, now time.Time) (int64, error) {
	res, err := r.execer(ctx).ExecContext(
		ctx,
		`INSERT INTO users (email, phone, password_hash, full_name, is_active, auth_provider, created_at, updated_at) VALUES (?, NULL, ?, ?, b'1', 'LOCAL', ?, ?)`,
		email,
		passwordHash,
		fullName,
		now,
		now,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SQLRepository) AssignUserRole(ctx context.Context, userID int64, roleID int) error {
	_, err := r.execer(ctx).ExecContext(ctx, `INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)`, userID, roleID)
	return err
}

func (r *SQLRepository) SearchCustomers(ctx context.Context, query string) ([]UserRecord, error) {
	trimmed := strings.TrimSpace(query)
	sqlText := searchCustomersBaseSQL
	var args []any
	if trimmed != "" {
		pattern := "%" + escapeLike(strings.ToLower(trimmed)) + "%"
		sqlText += ` AND (LOWER(u.full_name) LIKE ? ESCAPE '\\' OR LOWER(u.email) LIKE ? ESCAPE '\\' OR COALESCE(LOWER(u.phone), '') LIKE ? ESCAPE '\\')`
		args = append(args, pattern, pattern, pattern)
	}
	sqlText += ` ORDER BY u.id ASC, r.id ASC`

	rows, err := r.execer(ctx).QueryContext(ctx, sqlText, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return collectJoinedUsers(rows)
}

func collectJoinedUsers(rows *sql.Rows) ([]UserRecord, error) {
	out := make([]UserRecord, 0)
	indexByID := make(map[int64]int)
	for rows.Next() {
		var (
			rec             UserRecord
			phone           sql.NullString
			avatarURL       sql.NullString
			dob             sql.NullTime
			genderRaw       sql.NullString
			isActive        nullBitBool
			emailVerifiedAt sql.NullTime
			lastLoginAt     sql.NullTime
			createdAt       sql.NullTime
			updatedAt       sql.NullTime
			roleID          sql.NullInt64
			roleName        sql.NullString
			roleSlug        sql.NullString
		)
		if err := rows.Scan(
			&rec.ID,
			&rec.Email,
			&phone,
			&rec.FullName,
			&avatarURL,
			&dob,
			&genderRaw,
			&isActive,
			&emailVerifiedAt,
			&lastLoginAt,
			&createdAt,
			&updatedAt,
			&roleID,
			&roleName,
			&roleSlug,
		); err != nil {
			return nil, err
		}
		idx, exists := indexByID[rec.ID]
		if !exists {
			gender, err := domain.GenderFromNullString(genderRaw)
			if err != nil {
				return nil, err
			}
			rec.Phone = nullStringPtr(phone)
			rec.AvatarURL = nullStringPtr(avatarURL)
			rec.DateOfBirth = nullTimePtr(dob)
			rec.Gender = gender
			rec.IsActive = isActive.Ptr()
			rec.EmailVerifiedAt = nullTimePtr(emailVerifiedAt)
			rec.LastLoginAt = nullTimePtr(lastLoginAt)
			rec.CreatedAt = nullTimePtr(createdAt)
			rec.UpdatedAt = nullTimePtr(updatedAt)
			rec.Roles = make([]RoleRecord, 0)
			indexByID[rec.ID] = len(out)
			idx = len(out)
			out = append(out, rec)
		}
		if roleID.Valid {
			out[idx].Roles = append(out[idx].Roles, RoleRecord{
				ID:   int(roleID.Int64),
				Name: roleName.String,
				Slug: roleSlug.String,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func escapeLike(raw string) string {
	return likeEscaper.Replace(raw)
}

type nullBitBool struct {
	Valid bool
	Bool  bool
}

func (n *nullBitBool) Scan(src any) error {
	if src == nil {
		n.Valid = false
		n.Bool = false
		return nil
	}
	var bb database.BitBool
	if err := bb.Scan(src); err != nil {
		return err
	}
	n.Valid = true
	n.Bool = bb.Bool()
	return nil
}

func (n nullBitBool) Ptr() *bool {
	if !n.Valid {
		return nil
	}
	v := n.Bool
	return &v
}

type decimalInt64 int64

func (d *decimalInt64) Scan(src any) error {
	v, err := parseDecimalInt64(src)
	if err != nil {
		return err
	}
	*d = decimalInt64(v)
	return nil
}

type nullDecimalInt64 struct {
	Valid bool
	Int64 int64
}

func (n *nullDecimalInt64) Scan(src any) error {
	if src == nil {
		n.Valid = false
		n.Int64 = 0
		return nil
	}
	v, err := parseDecimalInt64(src)
	if err != nil {
		return err
	}
	n.Valid = true
	n.Int64 = v
	return nil
}

func parseDecimalInt64(src any) (int64, error) {
	switch v := src.(type) {
	case int64:
		return v, nil
	case uint64:
		if v > (1<<63 - 1) {
			return 0, fmt.Errorf("decimal overflows int64: %d", v)
		}
		return int64(v), nil
	case []byte:
		return parseWholeDecimalString(string(v))
	case string:
		return parseWholeDecimalString(v)
	default:
		return 0, fmt.Errorf("cannot scan %T into decimalInt64", src)
	}
}

func parseWholeDecimalString(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, fmt.Errorf("empty decimal value")
	}
	if v, err := strconv.ParseInt(s, 10, 64); err == nil {
		return v, nil
	}
	rat, ok := new(big.Rat).SetString(s)
	if !ok || !rat.IsInt() || !rat.Num().IsInt64() {
		return 0, fmt.Errorf("invalid whole decimal value: %q", raw)
	}
	return rat.Num().Int64(), nil
}

func nullStringPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}

func nullTimePtr(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	v := nt.Time
	return &v
}
