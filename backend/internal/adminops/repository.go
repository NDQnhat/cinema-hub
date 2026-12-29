package adminops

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
	"cinema-hub-backend-go/internal/httpx"
)

const localDateDBLayout = "2006-01-02"

type queryExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// PriceConfigRecord represents a row in price_configs.
type PriceConfigRecord struct {
	ID              int32
	DayType         domain.PriceDayType
	TimeSlot        domain.TimeSlot
	SeatTypeID      *int64
	HallType        domain.HallType
	SurchargeAmount *int64
}

// ConcessionRecord represents a row in concessions.
type ConcessionRecord struct {
	ID          int64
	Name        string
	Description *string
	Price       int64
	ImageURL    *string
	Category    domain.ConcessionCategory
	IsActive    *bool
	Stock       *int
}

// PromotionRecord represents a row in promotions.
type PromotionRecord struct {
	ID            int64
	Code          string
	Description   *string
	DiscountType  domain.DiscountType
	DiscountValue int64
	MinOrderValue *int64
	MaxDiscount   *int64
	UsageLimit    *int
	UsedCount     *int
	Version       *int64
	StartTime     time.Time
	EndTime       time.Time
	IsActive      *bool
	CreatedAt     *time.Time
}

// RoleRecord represents a row in roles.
type RoleRecord struct {
	ID   int
	Name string
	Slug string
}

// UserRecord represents a row in users with eagerly joined roles (never holds password_hash or provider_id).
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

// RevenueRow represents one grouped date/revenue aggregate row from payments.
type RevenueRow struct {
	Date    string
	Revenue int64
}

// TopMovieRow represents one grouped movie ticket/revenue aggregate row.
type TopMovieRow struct {
	MovieID     int64
	Title       string
	TicketCount int64
	Revenue     int64
}

// Repository defines all Wave 3B2 parameterized SQL operations.
type Repository interface {
	// Price configs
	ListPriceConfigs(ctx context.Context) ([]PriceConfigRecord, error)
	GetPriceConfigByID(ctx context.Context, id int32) (*PriceConfigRecord, error)
	GetPriceConfigByIDForUpdate(ctx context.Context, id int32) (*PriceConfigRecord, error)
	SeatTypeExists(ctx context.Context, seatTypeID int64) (bool, error)
	ExistsPriceConfigDuplicate(ctx context.Context, dayType domain.PriceDayType, timeSlot domain.TimeSlot, seatTypeID int64, hallType domain.HallType) (bool, error)
	ExistsPriceConfigDuplicateExclID(ctx context.Context, dayType domain.PriceDayType, timeSlot domain.TimeSlot, seatTypeID int64, hallType domain.HallType, exclID int32) (bool, error)
	CreatePriceConfig(ctx context.Context, rec PriceConfigRecord) (int32, error)
	UpdatePriceConfig(ctx context.Context, rec PriceConfigRecord) error
	DeletePriceConfig(ctx context.Context, id int32) error

	// Combos / concessions
	ListConcessions(ctx context.Context) ([]ConcessionRecord, error)
	GetConcessionByIDForUpdate(ctx context.Context, id int64) (*ConcessionRecord, error)
	HasBookingConcessions(ctx context.Context, concessionID int64) (bool, error)
	CreateConcession(ctx context.Context, rec ConcessionRecord) (int64, error)
	UpdateConcession(ctx context.Context, rec ConcessionRecord) error
	UpdateConcessionStock(ctx context.Context, id int64, stock int) error
	DeactivateConcession(ctx context.Context, id int64) error
	DeleteConcession(ctx context.Context, id int64) error

	// Promotions
	ListPromotions(ctx context.Context) ([]PromotionRecord, error)
	GetPromotionByID(ctx context.Context, id int64) (*PromotionRecord, error)
	GetPromotionByIDForUpdate(ctx context.Context, id int64) (*PromotionRecord, error)
	ExistsPromotionCode(ctx context.Context, code string) (bool, error)
	ExistsPromotionCodeExclID(ctx context.Context, code string, exclID int64) (bool, error)
	CreatePromotion(ctx context.Context, rec PromotionRecord) (int64, error)
	InitPromotionCountersIfNull(ctx context.Context, id int64) error
	UpdatePromotion(ctx context.Context, rec PromotionRecord) error
	DeletePromotion(ctx context.Context, id int64) error

	// Users & roles
	ListUsers(ctx context.Context) ([]UserRecord, error)
	GetUserByID(ctx context.Context, id int64) (*UserRecord, error)
	GetUserByIDForUpdate(ctx context.Context, id int64) (*UserRecord, error)
	ListUserRolesByUserID(ctx context.Context, userID int64) ([]RoleRecord, error)
	ExistsUserByEmail(ctx context.Context, email string) (bool, error)
	ExistsUserByPhone(ctx context.Context, phone string) (bool, error)
	FindRoleBySlug(ctx context.Context, slug string) (*RoleRecord, error)
	CreateRole(ctx context.Context, name, slug string) (int, error)
	CreateUser(ctx context.Context, rec UserRecord, passwordHash string, now time.Time) (int64, error)
	AssignUserRole(ctx context.Context, userID int64, roleID int) error
	UpdateUser(ctx context.Context, rec UserRecord, passwordHash *string, now time.Time) error
	SetUserActive(ctx context.Context, id int64, active bool, now time.Time) error
	CountActiveAdminsForUpdate(ctx context.Context, excludeUserID int64) (int64, error)
	RevokeRefreshTokensByUserID(ctx context.Context, userID int64) error
	DeleteUserRolesByUserID(ctx context.Context, userID int64) error
	DeleteUser(ctx context.Context, id int64) error

	// Dashboard analytics
	FindRevenueGroupedByDate(ctx context.Context, status string, fromInclusive, toExclusive time.Time) ([]RevenueRow, error)
	FindTopMoviesByTicketCount(ctx context.Context, limit int) ([]TopMovieRow, error)
}

// SQLRepository implements Repository against MySQL 8 via database/sql, joining active database.Tx from ctx.
type SQLRepository struct {
	db *sql.DB
}

// NewSQLRepository constructs a SQLRepository backed by db.
func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

func (r *SQLRepository) execer(ctx context.Context) queryExecer {
	if tx, ok := database.TxFromContext(ctx); ok {
		return tx
	}
	return r.db
}

// --- Price Configs ---

const selectPriceConfigCols = `SELECT id, day_type, time_slot, seat_type_id, hall_type, surcharge_amount FROM price_configs`

func (r *SQLRepository) ListPriceConfigs(ctx context.Context) ([]PriceConfigRecord, error) {
	rows, err := r.execer(ctx).QueryContext(ctx, selectPriceConfigCols+` ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]PriceConfigRecord, 0)
	for rows.Next() {
		rec, err := scanPriceConfig(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SQLRepository) GetPriceConfigByID(ctx context.Context, id int32) (*PriceConfigRecord, error) {
	row := r.execer(ctx).QueryRowContext(ctx, selectPriceConfigCols+` WHERE id = ?`, id)
	return scanPriceConfigPtr(row)
}

func (r *SQLRepository) GetPriceConfigByIDForUpdate(ctx context.Context, id int32) (*PriceConfigRecord, error) {
	row := r.execer(ctx).QueryRowContext(ctx, selectPriceConfigCols+` WHERE id = ? FOR UPDATE`, id)
	return scanPriceConfigPtr(row)
}

func (r *SQLRepository) SeatTypeExists(ctx context.Context, seatTypeID int64) (bool, error) {
	var exists bool
	if err := r.execer(ctx).QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM seat_types WHERE id = ?)`, seatTypeID).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (r *SQLRepository) ExistsPriceConfigDuplicate(
	ctx context.Context,
	dayType domain.PriceDayType,
	timeSlot domain.TimeSlot,
	seatTypeID int64,
	hallType domain.HallType,
) (bool, error) {
	dbHallType, err := hallType.DBValue()
	if err != nil {
		return false, err
	}
	var exists bool
	err = r.execer(ctx).QueryRowContext(
		ctx,
		`SELECT EXISTS(SELECT 1 FROM price_configs WHERE day_type = ? AND time_slot = ? AND seat_type_id = ? AND hall_type = ?)`,
		string(dayType),
		string(timeSlot),
		seatTypeID,
		dbHallType,
	).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (r *SQLRepository) ExistsPriceConfigDuplicateExclID(
	ctx context.Context,
	dayType domain.PriceDayType,
	timeSlot domain.TimeSlot,
	seatTypeID int64,
	hallType domain.HallType,
	exclID int32,
) (bool, error) {
	dbHallType, err := hallType.DBValue()
	if err != nil {
		return false, err
	}
	var exists bool
	err = r.execer(ctx).QueryRowContext(
		ctx,
		`SELECT EXISTS(SELECT 1 FROM price_configs WHERE day_type = ? AND time_slot = ? AND seat_type_id = ? AND hall_type = ? AND id <> ?)`,
		string(dayType),
		string(timeSlot),
		seatTypeID,
		dbHallType,
		exclID,
	).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (r *SQLRepository) CreatePriceConfig(ctx context.Context, rec PriceConfigRecord) (int32, error) {
	dbHallType, err := rec.HallType.DBValue()
	if err != nil {
		return 0, err
	}
	res, err := r.execer(ctx).ExecContext(
		ctx,
		`INSERT INTO price_configs (day_type, time_slot, seat_type_id, hall_type, surcharge_amount) VALUES (?, ?, ?, ?, ?)`,
		string(rec.DayType),
		string(rec.TimeSlot),
		nullInt64Arg(rec.SeatTypeID),
		dbHallType,
		nullInt64Arg(rec.SurchargeAmount),
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int32(id), nil
}

func (r *SQLRepository) UpdatePriceConfig(ctx context.Context, rec PriceConfigRecord) error {
	dbHallType, err := rec.HallType.DBValue()
	if err != nil {
		return err
	}
	_, err = r.execer(ctx).ExecContext(
		ctx,
		`UPDATE price_configs SET day_type = ?, time_slot = ?, seat_type_id = ?, hall_type = ?, surcharge_amount = ? WHERE id = ?`,
		string(rec.DayType),
		string(rec.TimeSlot),
		nullInt64Arg(rec.SeatTypeID),
		dbHallType,
		nullInt64Arg(rec.SurchargeAmount),
		rec.ID,
	)
	return err
}

func (r *SQLRepository) DeletePriceConfig(ctx context.Context, id int32) error {
	_, err := r.execer(ctx).ExecContext(ctx, `DELETE FROM price_configs WHERE id = ?`, id)
	return err
}

func scanPriceConfig(scanner interface{ Scan(dest ...any) error }) (PriceConfigRecord, error) {
	var (
		rec             PriceConfigRecord
		dayTypeRaw      string
		timeSlotRaw     string
		seatTypeID      sql.NullInt64
		hallTypeRaw     sql.NullString
		surchargeAmount nullDecimalInt64
	)
	if err := scanner.Scan(&rec.ID, &dayTypeRaw, &timeSlotRaw, &seatTypeID, &hallTypeRaw, &surchargeAmount); err != nil {
		return PriceConfigRecord{}, err
	}
	dt, err := domain.ParsePriceDayType(dayTypeRaw)
	if err != nil {
		return PriceConfigRecord{}, err
	}
	ts, err := domain.ParseTimeSlot(timeSlotRaw)
	if err != nil {
		return PriceConfigRecord{}, err
	}
	ht, err := domain.HallTypeFromNullString(hallTypeRaw)
	if err != nil || ht == nil {
		if err != nil {
			return PriceConfigRecord{}, err
		}
		return PriceConfigRecord{}, fmt.Errorf("price_configs.hall_type is NULL for id=%d", rec.ID)
	}
	rec.DayType = dt
	rec.TimeSlot = ts
	rec.SeatTypeID = nullInt64Ptr(seatTypeID)
	rec.HallType = *ht
	if surchargeAmount.Valid {
		v := surchargeAmount.Int64
		rec.SurchargeAmount = &v
	}
	return rec, nil
}

func scanPriceConfigPtr(row *sql.Row) (*PriceConfigRecord, error) {
	rec, err := scanPriceConfig(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// --- Combos / Concessions ---

const selectConcessionCols = `SELECT id, name, description, price, image_url, category, CASE WHEN is_active IS NULL THEN NULL WHEN is_active = b'1' THEN 1 ELSE 0 END AS is_active, stock FROM concessions`

func (r *SQLRepository) ListConcessions(ctx context.Context) ([]ConcessionRecord, error) {
	rows, err := r.execer(ctx).QueryContext(ctx, selectConcessionCols+` ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]ConcessionRecord, 0)
	for rows.Next() {
		rec, err := scanConcession(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SQLRepository) GetConcessionByIDForUpdate(ctx context.Context, id int64) (*ConcessionRecord, error) {
	row := r.execer(ctx).QueryRowContext(ctx, selectConcessionCols+` WHERE id = ? FOR UPDATE`, id)
	rec, err := scanConcession(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *SQLRepository) HasBookingConcessions(ctx context.Context, concessionID int64) (bool, error) {
	var exists bool
	if err := r.execer(ctx).QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM booking_concessions WHERE concession_id = ?)`, concessionID).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (r *SQLRepository) CreateConcession(ctx context.Context, rec ConcessionRecord) (int64, error) {
	stock := 0
	if rec.Stock != nil {
		stock = *rec.Stock
	}
	res, err := r.execer(ctx).ExecContext(
		ctx,
		`INSERT INTO concessions (name, description, price, image_url, category, is_active, stock) VALUES (?, ?, ?, ?, ?, CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, ?)`,
		rec.Name,
		nullStringArg(rec.Description),
		rec.Price,
		nullStringArg(rec.ImageURL),
		string(rec.Category),
		nullBitArg(rec.IsActive),
		stock,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SQLRepository) UpdateConcession(ctx context.Context, rec ConcessionRecord) error {
	stock := 0
	if rec.Stock != nil {
		stock = *rec.Stock
	}
	_, err := r.execer(ctx).ExecContext(
		ctx,
		`UPDATE concessions SET name = ?, description = ?, price = ?, image_url = ?, category = ?, is_active = CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, stock = ? WHERE id = ?`,
		rec.Name,
		nullStringArg(rec.Description),
		rec.Price,
		nullStringArg(rec.ImageURL),
		string(rec.Category),
		nullBitArg(rec.IsActive),
		stock,
		rec.ID,
	)
	return err
}

func (r *SQLRepository) UpdateConcessionStock(ctx context.Context, id int64, stock int) error {
	_, err := r.execer(ctx).ExecContext(ctx, `UPDATE concessions SET stock = ? WHERE id = ?`, stock, id)
	return err
}

func (r *SQLRepository) DeactivateConcession(ctx context.Context, id int64) error {
	_, err := r.execer(ctx).ExecContext(ctx, `UPDATE concessions SET is_active = b'0' WHERE id = ?`, id)
	return err
}

func (r *SQLRepository) DeleteConcession(ctx context.Context, id int64) error {
	_, err := r.execer(ctx).ExecContext(ctx, `DELETE FROM concessions WHERE id = ?`, id)
	return err
}

func scanConcession(scanner interface{ Scan(dest ...any) error }) (ConcessionRecord, error) {
	var (
		rec         ConcessionRecord
		description sql.NullString
		price       decimalInt64
		imageURL    sql.NullString
		categoryRaw string
		isActive    nullBitBool
		stock       sql.NullInt64
	)
	if err := scanner.Scan(&rec.ID, &rec.Name, &description, &price, &imageURL, &categoryRaw, &isActive, &stock); err != nil {
		return ConcessionRecord{}, err
	}
	cat, err := domain.ParseConcessionCategory(categoryRaw)
	if err != nil {
		return ConcessionRecord{}, err
	}
	rec.Description = nullStringPtr(description)
	rec.Price = int64(price)
	rec.ImageURL = nullStringPtr(imageURL)
	rec.Category = cat
	rec.IsActive = isActive.Ptr()
	rec.Stock = nullIntPtr(stock)
	return rec, nil
}

// --- Promotions ---

const selectPromotionCols = `SELECT id, code, description, discount_type, discount_value, min_order_value, max_discount, usage_limit, used_count, version, start_time, end_time, CASE WHEN is_active IS NULL THEN NULL WHEN is_active = b'1' THEN 1 ELSE 0 END AS is_active, created_at FROM promotions`

func (r *SQLRepository) ListPromotions(ctx context.Context) ([]PromotionRecord, error) {
	rows, err := r.execer(ctx).QueryContext(ctx, selectPromotionCols+` ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]PromotionRecord, 0)
	for rows.Next() {
		rec, err := scanPromotion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SQLRepository) GetPromotionByID(ctx context.Context, id int64) (*PromotionRecord, error) {
	row := r.execer(ctx).QueryRowContext(ctx, selectPromotionCols+` WHERE id = ?`, id)
	return scanPromotionPtr(row)
}

func (r *SQLRepository) GetPromotionByIDForUpdate(ctx context.Context, id int64) (*PromotionRecord, error) {
	row := r.execer(ctx).QueryRowContext(ctx, selectPromotionCols+` WHERE id = ? FOR UPDATE`, id)
	return scanPromotionPtr(row)
}

func (r *SQLRepository) ExistsPromotionCode(ctx context.Context, code string) (bool, error) {
	var exists bool
	if err := r.execer(ctx).QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM promotions WHERE LOWER(code) = LOWER(?))`, code).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (r *SQLRepository) ExistsPromotionCodeExclID(ctx context.Context, code string, exclID int64) (bool, error) {
	var exists bool
	if err := r.execer(ctx).QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM promotions WHERE LOWER(code) = LOWER(?) AND id <> ?)`, code, exclID).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (r *SQLRepository) CreatePromotion(ctx context.Context, rec PromotionRecord) (int64, error) {
	usedCount := 0
	if rec.UsedCount != nil {
		usedCount = *rec.UsedCount
	}
	var createdAt any
	if rec.CreatedAt != nil {
		createdAt = *rec.CreatedAt
	}
	res, err := r.execer(ctx).ExecContext(
		ctx,
		`INSERT INTO promotions (code, description, discount_type, discount_value, min_order_value, max_discount, usage_limit, used_count, version, start_time, end_time, is_active, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, ?)`,
		rec.Code,
		nullStringArg(rec.Description),
		string(rec.DiscountType),
		rec.DiscountValue,
		nullInt64Arg(rec.MinOrderValue),
		nullInt64Arg(rec.MaxDiscount),
		nullIntArg(rec.UsageLimit),
		usedCount,
		rec.StartTime,
		rec.EndTime,
		nullBitArg(rec.IsActive),
		createdAt,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SQLRepository) InitPromotionCountersIfNull(ctx context.Context, id int64) error {
	_, err := r.execer(ctx).ExecContext(
		ctx,
		`UPDATE promotions SET version = COALESCE(version, 0), used_count = COALESCE(used_count, 0) WHERE id = ? AND (version IS NULL OR used_count IS NULL)`,
		id,
	)
	return err
}

func (r *SQLRepository) UpdatePromotion(ctx context.Context, rec PromotionRecord) error {
	usedCount := 0
	if rec.UsedCount != nil {
		usedCount = *rec.UsedCount
	}
	_, err := r.execer(ctx).ExecContext(
		ctx,
		`UPDATE promotions SET code = ?, description = ?, discount_type = ?, discount_value = ?, min_order_value = ?, max_discount = ?, usage_limit = ?, used_count = ?, version = COALESCE(version, 0) + 1, start_time = ?, end_time = ?, is_active = CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END WHERE id = ?`,
		rec.Code,
		nullStringArg(rec.Description),
		string(rec.DiscountType),
		rec.DiscountValue,
		nullInt64Arg(rec.MinOrderValue),
		nullInt64Arg(rec.MaxDiscount),
		nullIntArg(rec.UsageLimit),
		usedCount,
		rec.StartTime,
		rec.EndTime,
		nullBitArg(rec.IsActive),
		rec.ID,
	)
	return err
}

func (r *SQLRepository) DeletePromotion(ctx context.Context, id int64) error {
	_, err := r.execer(ctx).ExecContext(ctx, `DELETE FROM promotions WHERE id = ?`, id)
	return err
}

func scanPromotion(scanner interface{ Scan(dest ...any) error }) (PromotionRecord, error) {
	var (
		rec             PromotionRecord
		description     sql.NullString
		discountTypeRaw string
		discountValue   decimalInt64
		minOrderValue   nullDecimalInt64
		maxDiscount     nullDecimalInt64
		usageLimit      sql.NullInt64
		usedCount       sql.NullInt64
		version         sql.NullInt64
		isActive        nullBitBool
		createdAt       sql.NullTime
	)
	if err := scanner.Scan(
		&rec.ID,
		&rec.Code,
		&description,
		&discountTypeRaw,
		&discountValue,
		&minOrderValue,
		&maxDiscount,
		&usageLimit,
		&usedCount,
		&version,
		&rec.StartTime,
		&rec.EndTime,
		&isActive,
		&createdAt,
	); err != nil {
		return PromotionRecord{}, err
	}
	dt, err := domain.ParseDiscountType(discountTypeRaw)
	if err != nil {
		return PromotionRecord{}, err
	}
	rec.Description = nullStringPtr(description)
	rec.DiscountType = dt
	rec.DiscountValue = int64(discountValue)
	if minOrderValue.Valid {
		v := minOrderValue.Int64
		rec.MinOrderValue = &v
	}
	if maxDiscount.Valid {
		v := maxDiscount.Int64
		rec.MaxDiscount = &v
	}
	rec.UsageLimit = nullIntPtr(usageLimit)
	rec.UsedCount = nullIntPtr(usedCount)
	rec.Version = nullInt64Ptr(version)
	rec.IsActive = isActive.Ptr()
	rec.CreatedAt = nullTimePtr(createdAt)
	return rec, nil
}

func scanPromotionPtr(row *sql.Row) (*PromotionRecord, error) {
	rec, err := scanPromotion(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// --- Users & Roles ---

const selectUsersWithRolesSQL = `SELECT u.id, u.email, u.phone, u.full_name, u.avatar_url, u.date_of_birth, u.gender, CASE WHEN u.is_active IS NULL THEN NULL WHEN u.is_active = b'1' THEN 1 ELSE 0 END AS is_active, u.email_verified_at, u.last_login_at, u.created_at, u.updated_at, r.id, r.name, r.slug FROM users u LEFT JOIN user_roles ur ON ur.user_id = u.id LEFT JOIN roles r ON r.id = ur.role_id`

const selectUserForUpdateSQL = `SELECT id, email, phone, full_name, avatar_url, date_of_birth, gender, CASE WHEN is_active IS NULL THEN NULL WHEN is_active = b'1' THEN 1 ELSE 0 END AS is_active, email_verified_at, last_login_at, created_at, updated_at FROM users WHERE id = ? FOR UPDATE`

func (r *SQLRepository) ListUsers(ctx context.Context) ([]UserRecord, error) {
	rows, err := r.execer(ctx).QueryContext(ctx, selectUsersWithRolesSQL+` ORDER BY u.id ASC, r.id ASC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return collectJoinedUsers(rows)
}

func (r *SQLRepository) GetUserByID(ctx context.Context, id int64) (*UserRecord, error) {
	rows, err := r.execer(ctx).QueryContext(ctx, selectUsersWithRolesSQL+` WHERE u.id = ? ORDER BY r.id ASC`, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	users, err := collectJoinedUsers(rows)
	if err != nil {
		return nil, err
	}
	if len(users) == 0 {
		return nil, nil
	}
	return &users[0], nil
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

func (r *SQLRepository) GetUserByIDForUpdate(ctx context.Context, id int64) (*UserRecord, error) {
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
	)
	err := r.execer(ctx).QueryRowContext(ctx, selectUserForUpdateSQL, id).Scan(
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
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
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
	return &rec, nil
}

func (r *SQLRepository) ListUserRolesByUserID(ctx context.Context, userID int64) ([]RoleRecord, error) {
	rows, err := r.execer(ctx).QueryContext(
		ctx,
		`SELECT r.id, r.name, r.slug FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = ? ORDER BY r.id ASC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]RoleRecord, 0)
	for rows.Next() {
		var role RoleRecord
		if err := rows.Scan(&role.ID, &role.Name, &role.Slug); err != nil {
			return nil, err
		}
		out = append(out, role)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *SQLRepository) ExistsUserByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	if err := r.execer(ctx).QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = LOWER(?))`, email).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (r *SQLRepository) ExistsUserByPhone(ctx context.Context, phone string) (bool, error) {
	var exists bool
	if err := r.execer(ctx).QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE phone = ?)`, phone).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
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

func (r *SQLRepository) CreateUser(ctx context.Context, rec UserRecord, passwordHash string, now time.Time) (int64, error) {
	genderDB, err := domain.GenderToDB(rec.Gender)
	if err != nil {
		return 0, err
	}
	res, err := r.execer(ctx).ExecContext(
		ctx,
		`INSERT INTO users (email, phone, password_hash, full_name, avatar_url, date_of_birth, gender, is_active, auth_provider, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, 'LOCAL', ?, ?)`,
		rec.Email,
		nullStringArg(rec.Phone),
		passwordHash,
		rec.FullName,
		nullStringArg(rec.AvatarURL),
		nullDateArg(rec.DateOfBirth),
		nullStringArg(genderDB),
		nullBitArg(rec.IsActive),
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

func (r *SQLRepository) UpdateUser(ctx context.Context, rec UserRecord, passwordHash *string, now time.Time) error {
	genderDB, err := domain.GenderToDB(rec.Gender)
	if err != nil {
		return err
	}
	if passwordHash != nil {
		_, err = r.execer(ctx).ExecContext(
			ctx,
			`UPDATE users SET email = ?, phone = ?, password_hash = ?, full_name = ?, avatar_url = ?, date_of_birth = ?, gender = ?, is_active = CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, updated_at = ? WHERE id = ?`,
			rec.Email,
			nullStringArg(rec.Phone),
			*passwordHash,
			rec.FullName,
			nullStringArg(rec.AvatarURL),
			nullDateArg(rec.DateOfBirth),
			nullStringArg(genderDB),
			nullBitArg(rec.IsActive),
			now,
			rec.ID,
		)
		return err
	}
	_, err = r.execer(ctx).ExecContext(
		ctx,
		`UPDATE users SET email = ?, phone = ?, full_name = ?, avatar_url = ?, date_of_birth = ?, gender = ?, is_active = CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, updated_at = ? WHERE id = ?`,
		rec.Email,
		nullStringArg(rec.Phone),
		rec.FullName,
		nullStringArg(rec.AvatarURL),
		nullDateArg(rec.DateOfBirth),
		nullStringArg(genderDB),
		nullBitArg(rec.IsActive),
		now,
		rec.ID,
	)
	return err
}

func (r *SQLRepository) SetUserActive(ctx context.Context, id int64, active bool, now time.Time) error {
	_, err := r.execer(ctx).ExecContext(
		ctx,
		`UPDATE users SET is_active = CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, updated_at = ? WHERE id = ?`,
		nullBitArg(&active),
		now,
		id,
	)
	return err
}

func (r *SQLRepository) CountActiveAdminsForUpdate(ctx context.Context, excludeUserID int64) (int64, error) {
	rows, err := r.execer(ctx).QueryContext(
		ctx,
		`SELECT u.id FROM users u
		 JOIN user_roles ur ON ur.user_id = u.id
		 JOIN roles r ON r.id = ur.role_id
		 WHERE UPPER(r.slug) = 'ROLE_ADMIN'
		   AND u.is_active = b'1'
		   AND u.id <> ?
		 ORDER BY u.id ASC
		 FOR UPDATE`,
		excludeUserID,
	)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()
	var count int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return 0, err
		}
		count++
	}
	return count, rows.Err()
}

func (r *SQLRepository) RevokeRefreshTokensByUserID(ctx context.Context, userID int64) error {
	_, err := r.execer(ctx).ExecContext(
		ctx,
		`UPDATE refresh_tokens SET is_revoked = b'1' WHERE user_id = ? AND is_revoked = b'0'`,
		userID,
	)
	return err
}

func (r *SQLRepository) DeleteUserRolesByUserID(ctx context.Context, userID int64) error {
	_, err := r.execer(ctx).ExecContext(ctx, `DELETE FROM user_roles WHERE user_id = ?`, userID)
	return err
}

func (r *SQLRepository) DeleteUser(ctx context.Context, id int64) error {
	_, err := r.execer(ctx).ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)
	return err
}

// --- Dashboard Analytics ---

const findRevenueGroupedByDateSQL = "SELECT DATE(COALESCE(p.paid_at, p.created_at)) AS `date`, COALESCE(SUM(p.amount), 0) AS revenue FROM payments p WHERE p.status = ? AND COALESCE(p.paid_at, p.created_at) >= ? AND COALESCE(p.paid_at, p.created_at) < ? GROUP BY DATE(COALESCE(p.paid_at, p.created_at)) ORDER BY DATE(COALESCE(p.paid_at, p.created_at))"

func (r *SQLRepository) FindRevenueGroupedByDate(ctx context.Context, status string, fromInclusive, toExclusive time.Time) ([]RevenueRow, error) {
	rows, err := r.execer(ctx).QueryContext(ctx, findRevenueGroupedByDateSQL, status, fromInclusive, toExclusive)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]RevenueRow, 0)
	for rows.Next() {
		var (
			dateRaw any
			rev     nullDecimalInt64
		)
		if err := rows.Scan(&dateRaw, &rev); err != nil {
			return nil, err
		}
		dateStr, err := scanDateKey(dateRaw)
		if err != nil {
			return nil, err
		}
		if dateStr == "" {
			continue
		}
		out = append(out, RevenueRow{
			Date:    dateStr,
			Revenue: rev.Int64,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

const findTopMoviesByTicketCountSQL = `SELECT m.id, m.title, COALESCE(SUM(tc.ticket_count), 0) AS ticket_count, COALESCE(SUM(pt.revenue), 0) AS revenue FROM bookings b JOIN (SELECT booking_id, SUM(amount) AS revenue FROM payments WHERE status = 'SUCCESS' GROUP BY booking_id) pt ON pt.booking_id = b.id LEFT JOIN (SELECT booking_id, COUNT(*) AS ticket_count FROM booking_details GROUP BY booking_id) tc ON tc.booking_id = b.id JOIN showtimes s ON s.id = b.showtime_id JOIN movies m ON m.id = s.movie_id WHERE b.status IN ('PAID', 'CHECKED_IN', 'COMPLETED') GROUP BY m.id, m.title ORDER BY ticket_count DESC, revenue DESC LIMIT ?`

func (r *SQLRepository) FindTopMoviesByTicketCount(ctx context.Context, limit int) ([]TopMovieRow, error) {
	rows, err := r.execer(ctx).QueryContext(ctx, findTopMoviesByTicketCountSQL, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]TopMovieRow, 0)
	for rows.Next() {
		var (
			movieID     int64
			title       string
			ticketCount nullDecimalInt64
			revenue     nullDecimalInt64
		)
		if err := rows.Scan(&movieID, &title, &ticketCount, &revenue); err != nil {
			return nil, err
		}
		out = append(out, TopMovieRow{
			MovieID:     movieID,
			Title:       title,
			TicketCount: ticketCount.Int64,
			Revenue:     revenue.Int64,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// --- Scanning & Binding Helpers ---

func scanDateKey(src any) (string, error) {
	if src == nil {
		return "", nil
	}
	switch v := src.(type) {
	case time.Time:
		return v.Format(localDateDBLayout), nil
	case []byte:
		return normalizeDateKey(string(v)), nil
	case string:
		return normalizeDateKey(v), nil
	default:
		return "", fmt.Errorf("cannot scan %T into date key", src)
	}
}

func normalizeDateKey(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) >= len(localDateDBLayout) {
		return trimmed[:len(localDateDBLayout)]
	}
	return trimmed
}

type decimalInt64 int64

func (d *decimalInt64) Scan(src any) error {
	switch v := src.(type) {
	case int64:
		*d = decimalInt64(v)
		return nil
	case uint64:
		if v > uint64(^uint64(0)>>1) {
			return fmt.Errorf("decimalInt64 overflow for %d", v)
		}
		*d = decimalInt64(v)
		return nil
	case float64:
		return d.parseString(strconv.FormatFloat(v, 'f', -1, 64))
	case []byte:
		return d.parseString(string(v))
	case string:
		return d.parseString(v)
	default:
		return fmt.Errorf("cannot scan %T into decimalInt64", src)
	}
}

func (d *decimalInt64) parseString(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return errors.New("cannot scan empty string into decimalInt64")
	}
	if val, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		*d = decimalInt64(val)
		return nil
	}
	rat, ok := new(big.Rat).SetString(trimmed)
	if !ok {
		return fmt.Errorf("cannot parse %q as decimalInt64", raw)
	}
	if !rat.IsInt() {
		return fmt.Errorf("decimalInt64 requires whole integer, got %q", raw)
	}
	num := rat.Num()
	if !num.IsInt64() {
		return fmt.Errorf("decimalInt64 overflow for %q", raw)
	}
	*d = decimalInt64(num.Int64())
	return nil
}

type nullDecimalInt64 struct {
	Int64 int64
	Valid bool
}

func (n *nullDecimalInt64) Scan(src any) error {
	if src == nil {
		n.Int64 = 0
		n.Valid = false
		return nil
	}
	var d decimalInt64
	if err := d.Scan(src); err != nil {
		return err
	}
	n.Int64 = int64(d)
	n.Valid = true
	return nil
}

type nullBitBool struct {
	Bool  bool
	Valid bool
}

func (n *nullBitBool) Scan(src any) error {
	if src == nil {
		n.Bool = false
		n.Valid = false
		return nil
	}
	switch v := src.(type) {
	case bool:
		n.Bool = v
		n.Valid = true
		return nil
	case int64:
		n.Bool = v != 0
		n.Valid = true
		return nil
	case uint64:
		n.Bool = v != 0
		n.Valid = true
		return nil
	case []byte:
		if len(v) == 0 {
			n.Bool = false
			n.Valid = true
			return nil
		}
		if len(v) == 1 && (v[0] == 0 || v[0] == 1) {
			n.Bool = v[0] == 1
			n.Valid = true
			return nil
		}
		parsed, err := strconv.ParseBool(strings.TrimSpace(string(v)))
		if err != nil {
			var nonZero bool
			for _, b := range v {
				if b != 0 {
					nonZero = true
					break
				}
			}
			n.Bool = nonZero
			n.Valid = true
			return nil
		}
		n.Bool = parsed
		n.Valid = true
		return nil
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "0" || v == "\x00" {
			n.Bool = false
			n.Valid = true
			return nil
		}
		if trimmed == "1" || v == "\x01" {
			n.Bool = true
			n.Valid = true
			return nil
		}
		parsed, err := strconv.ParseBool(trimmed)
		if err != nil {
			return fmt.Errorf("cannot scan %q into nullBitBool: %w", v, err)
		}
		n.Bool = parsed
		n.Valid = true
		return nil
	default:
		return fmt.Errorf("cannot scan %T into nullBitBool", src)
	}
}

func (n nullBitBool) Ptr() *bool {
	if !n.Valid {
		return nil
	}
	v := n.Bool
	return &v
}

func nullStringPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}

func nullInt64Ptr(ni sql.NullInt64) *int64 {
	if !ni.Valid {
		return nil
	}
	v := ni.Int64
	return &v
}

func nullIntPtr(ni sql.NullInt64) *int {
	if !ni.Valid {
		return nil
	}
	v := int(ni.Int64)
	return &v
}

func nullTimePtr(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	v := nt.Time
	return &v
}

func formatNullTimestamp(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := httpx.FormatTimestamp(*t)
	return &s
}

func formatNullDate(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(localDateDBLayout)
	return &s
}

func nullStringArg(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullInt64Arg(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullIntArg(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullDateArg(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.Format(localDateDBLayout)
}

func nullBitArg(p *bool) any {
	if p == nil {
		return nil
	}
	if *p {
		return int64(1)
	}
	return int64(0)
}
