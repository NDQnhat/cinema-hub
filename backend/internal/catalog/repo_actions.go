package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"cinema-hub-backend-go/internal/domain"
)

// FindBookingForUpdate locks a booking row FOR UPDATE.
func (r *SQLRepository) FindBookingForUpdate(ctx context.Context, bookingID int64) (*BookingForUpdate, error) {
	query := "SELECT id, user_id, status, expires_at, subtotal_ticket, subtotal_food, discount_amount, final_amount, points_used, points_discount " +
		"FROM bookings WHERE id = ? FOR UPDATE"
	var (
		b          BookingForUpdate
		pointsUsed sql.NullInt64
	)
	err := r.q(ctx).QueryRowContext(ctx, query, bookingID).Scan(
		&b.ID, &b.UserID, &b.Status, &b.ExpiresAt, &b.SubtotalTicket, &b.SubtotalFood, &b.DiscountAmount, &b.FinalAmount, &pointsUsed, &b.PointsDiscount,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lock booking: %w", err)
	}
	if pointsUsed.Valid {
		b.PointsUsed = int(pointsUsed.Int64)
	}
	return &b, nil
}

// FindConcessionForUpdate locks a concession row FOR UPDATE.
func (r *SQLRepository) FindConcessionForUpdate(ctx context.Context, concessionID int64) (*ConcessionForUpdate, error) {
	query := "SELECT id, name, price, " +
		"CASE WHEN is_active IS NULL THEN NULL WHEN is_active = b'1' THEN 1 ELSE 0 END AS is_active, " +
		"stock FROM concessions WHERE id = ? FOR UPDATE"
	var (
		c        ConcessionForUpdate
		price    decimalInt64
		isActive nullBitBool
	)
	err := r.q(ctx).QueryRowContext(ctx, query, concessionID).Scan(&c.ID, &c.Name, &price, &isActive, &c.Stock)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lock concession: %w", err)
	}
	c.Price = int64(price)
	c.IsActive = isActive.Ptr()
	return &c, nil
}

// DecrementConcessionStock subtracts quantity from a locked concession row.
func (r *SQLRepository) DecrementConcessionStock(ctx context.Context, concessionID int64, quantity int) error {
	_, err := r.q(ctx).ExecContext(ctx, "UPDATE concessions SET stock = stock - ? WHERE id = ?", quantity, concessionID)
	if err != nil {
		return fmt.Errorf("decrement concession stock: %w", err)
	}
	return nil
}

// IncrementConcessionStock adds quantity back to a locked concession row.
func (r *SQLRepository) IncrementConcessionStock(ctx context.Context, concessionID int64, quantity int) error {
	_, err := r.q(ctx).ExecContext(ctx, "UPDATE concessions SET stock = stock + ? WHERE id = ?", quantity, concessionID)
	if err != nil {
		return fmt.Errorf("increment concession stock: %w", err)
	}
	return nil
}

// ListBookingConcessions returns all existing concession rows attached to bookingID.
func (r *SQLRepository) ListBookingConcessions(ctx context.Context, bookingID int64) ([]BookingConcessionRow, error) {
	rows, err := r.q(ctx).QueryContext(ctx, "SELECT concession_id, quantity FROM booking_concessions WHERE booking_id = ? AND concession_id IS NOT NULL ORDER BY concession_id ASC", bookingID)
	if err != nil {
		return nil, fmt.Errorf("list booking concessions: %w", err)
	}
	defer rows.Close()
	out := make([]BookingConcessionRow, 0)
	for rows.Next() {
		var row BookingConcessionRow
		if err := rows.Scan(&row.ConcessionID, &row.Quantity); err != nil {
			return nil, fmt.Errorf("scan booking concession: %w", err)
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate booking concessions: %w", err)
	}
	return out, nil
}

// DeleteBookingConcessions deletes all concession rows attached to bookingID.
func (r *SQLRepository) DeleteBookingConcessions(ctx context.Context, bookingID int64) error {
	_, err := r.q(ctx).ExecContext(ctx, "DELETE FROM booking_concessions WHERE booking_id = ?", bookingID)
	if err != nil {
		return fmt.Errorf("delete booking concessions: %w", err)
	}
	return nil
}

// SetBookingFoodAndFinal overwrites subtotal_food and final_amount on a locked booking row.
func (r *SQLRepository) SetBookingFoodAndFinal(ctx context.Context, bookingID, subtotalFood, finalAmount int64) error {
	_, err := r.q(ctx).ExecContext(ctx, "UPDATE bookings SET subtotal_food = ?, final_amount = ? WHERE id = ?", subtotalFood, finalAmount, bookingID)
	if err != nil {
		return fmt.Errorf("set booking food and final: %w", err)
	}
	return nil
}

// FailPendingPaymentsByBookingID invalidates stale PENDING payments when a booking's payable amount changes.
func (r *SQLRepository) FailPendingPaymentsByBookingID(ctx context.Context, bookingID int64, now time.Time) error {
	_, err := r.q(ctx).ExecContext(ctx, "UPDATE payments SET status = 'FAILED', updated_at = ? WHERE booking_id = ? AND status = 'PENDING'", now, bookingID)
	if err != nil {
		return fmt.Errorf("fail pending payments: %w", err)
	}
	return nil
}

// InsertBookingConcession records a combo item at the authoritative unit price.
func (r *SQLRepository) InsertBookingConcession(ctx context.Context, bookingID, concessionID int64, quantity int, unitPrice int64) error {
	_, err := r.q(ctx).ExecContext(
		ctx,
		"INSERT INTO booking_concessions (booking_id, concession_id, quantity, unit_price) VALUES (?, ?, ?, ?)",
		bookingID, concessionID, quantity, unitPrice,
	)
	if err != nil {
		return fmt.Errorf("insert booking concession: %w", err)
	}
	return nil
}

// AddBookingFoodAmount increments subtotal_food and final_amount on a locked booking row.
func (r *SQLRepository) AddBookingFoodAmount(ctx context.Context, bookingID, addedAmount int64) error {
	query := "UPDATE bookings SET subtotal_food = COALESCE(subtotal_food, 0) + ?, " +
		"final_amount = COALESCE(final_amount, 0) + ? WHERE id = ?"
	_, err := r.q(ctx).ExecContext(ctx, query, addedAmount, addedAmount, bookingID)
	if err != nil {
		return fmt.Errorf("update booking food amount: %w", err)
	}
	return nil
}

// ReviewExists returns true when userID has already reviewed movieID.
func (r *SQLRepository) ReviewExists(ctx context.Context, userID, movieID int64) (bool, error) {
	var exists int
	err := r.q(ctx).QueryRowContext(ctx, "SELECT 1 FROM reviews WHERE user_id = ? AND movie_id = ? LIMIT 1", userID, movieID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check review exists: %w", err)
	}
	return true, nil
}

// HasPurchasedMovie checks whether userID holds a PAID, CHECKED_IN, or COMPLETED booking for movieID.
func (r *SQLRepository) HasPurchasedMovie(ctx context.Context, userID, movieID int64) (bool, error) {
	query := "SELECT EXISTS(" +
		"SELECT 1 FROM bookings b JOIN showtimes s ON s.id = b.showtime_id " +
		"WHERE b.user_id = ? AND s.movie_id = ? AND b.status IN ('PAID', 'CHECKED_IN', 'COMPLETED')" +
		")"
	var purchased bool
	if err := r.q(ctx).QueryRowContext(ctx, query, userID, movieID).Scan(&purchased); err != nil {
		return false, fmt.Errorf("check purchased movie: %w", err)
	}
	return purchased, nil
}

// HasCheckedInMovie checks whether userID holds a CHECKED_IN or COMPLETED booking (or a PAID booking with a checked-in ticket) for movieID.
func (r *SQLRepository) HasCheckedInMovie(ctx context.Context, userID, movieID int64) (bool, error) {
	query := "SELECT EXISTS(" +
		"SELECT 1 FROM bookings b JOIN showtimes s ON s.id = b.showtime_id " +
		"WHERE b.user_id = ? AND s.movie_id = ? AND (" +
		"  b.status IN ('CHECKED_IN', 'COMPLETED') OR (" +
		"    b.status = 'PAID' AND EXISTS (" +
		"      SELECT 1 FROM booking_details bd JOIN tickets t ON t.booking_detail_id = bd.id " +
		"      WHERE bd.booking_id = b.id AND t.checked_in = b'1'" +
		"    )" +
		"  )" +
		")" +
		")"
	var checkedIn bool
	if err := r.q(ctx).QueryRowContext(ctx, query, userID, movieID).Scan(&checkedIn); err != nil {
		return false, fmt.Errorf("check checked-in movie: %w", err)
	}
	return checkedIn, nil
}

// FindUserSummary loads reviewer identity metadata or returns (nil, nil) when missing.
func (r *SQLRepository) FindUserSummary(ctx context.Context, userID int64) (*UserSummary, error) {
	var (
		u      UserSummary
		avatar sql.NullString
	)
	err := r.q(ctx).QueryRowContext(ctx, "SELECT id, full_name, avatar_url FROM users WHERE id = ?", userID).Scan(&u.ID, &u.FullName, &avatar)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find user summary: %w", err)
	}
	u.AvatarURL = nullStringPtr(avatar)
	return &u, nil
}

// InsertReview inserts a new review row with is_spoiler = NULL.
// MySQL driver errors are returned unwrapped enough for errors.As matching in the service layer.
func (r *SQLRepository) InsertReview(ctx context.Context, userID, movieID int64, rating int, comment string, createdAt time.Time) (int64, error) {
	res, err := r.q(ctx).ExecContext(
		ctx,
		"INSERT INTO reviews (user_id, movie_id, rating, comment, is_spoiler, created_at) VALUES (?, ?, ?, ?, NULL, ?)",
		userID, movieID, rating, comment, createdAt,
	)
	if err != nil {
		return 0, fmt.Errorf("insert review: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("review last insert id: %w", err)
	}
	return id, nil
}

// FindPromotionByCode looks up a promotion case-insensitively.
func (r *SQLRepository) FindPromotionByCode(ctx context.Context, code string) (*PromotionForApply, error) {
	query := "SELECT id, code, discount_type, discount_value, min_order_value, max_discount, " +
		"usage_limit, used_count, version, start_time, end_time, " +
		"CASE WHEN is_active IS NULL THEN NULL WHEN is_active = b'1' THEN 1 ELSE 0 END AS is_active " +
		"FROM promotions WHERE LOWER(code) = LOWER(?)"
	var (
		p             PromotionForApply
		discountType  string
		discountValue decimalInt64
		minOrder      nullDecimalInt64
		maxDiscount   nullDecimalInt64
		usageLimit    sql.NullInt64
		isActive      nullBitBool
	)
	err := r.q(ctx).QueryRowContext(ctx, query, code).Scan(
		&p.ID, &p.Code, &discountType, &discountValue,
		&minOrder, &maxDiscount, &usageLimit, &p.UsedCount, &p.Version,
		&p.StartTime, &p.EndTime, &isActive,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find promotion by code: %w", err)
	}
	p.DiscountType = domain.DiscountType(discountType)
	p.DiscountValue = int64(discountValue)
	p.MinOrderValue = minOrder.Ptr()
	p.MaxDiscount = maxDiscount.Ptr()
	p.UsageLimit = nullIntPtr(usageLimit)
	p.IsActive = isActive.Ptr()
	return &p, nil
}

// InitPromotionCountersIfNull initializes legacy NULL version/used_count values to 0.
func (r *SQLRepository) InitPromotionCountersIfNull(ctx context.Context, promoID int64) error {
	query := "UPDATE promotions SET version = COALESCE(version, 0), used_count = COALESCE(used_count, 0) " +
		"WHERE id = ? AND (version IS NULL OR used_count IS NULL)"
	_, err := r.q(ctx).ExecContext(ctx, query, promoID)
	if err != nil {
		return fmt.Errorf("init promotion counters: %w", err)
	}
	return nil
}

// PromotionUsageExistsForBooking checks whether any promotion has already been recorded for bookingID.
func (r *SQLRepository) PromotionUsageExistsForBooking(ctx context.Context, bookingID int64) (bool, error) {
	var exists bool
	err := r.q(ctx).QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM promotion_usages WHERE booking_id = ?)", bookingID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check promotion usage exists: %w", err)
	}
	return exists, nil
}

// ApplyDiscountToBooking stores the computed discount and updated final_amount on bookingID.
func (r *SQLRepository) ApplyDiscountToBooking(ctx context.Context, bookingID, discount, newFinal int64) error {
	_, err := r.q(ctx).ExecContext(
		ctx,
		"UPDATE bookings SET discount_amount = ?, final_amount = ? WHERE id = ?",
		discount, newFinal, bookingID,
	)
	if err != nil {
		return fmt.Errorf("apply discount to booking: %w", err)
	}
	return nil
}

// IncrementPromotionUsedCount atomically increments used_count and version only when under usage_limit.
func (r *SQLRepository) IncrementPromotionUsedCount(ctx context.Context, promoID int64) (int64, error) {
	query := "UPDATE promotions SET used_count = COALESCE(used_count, 0) + 1, " +
		"version = COALESCE(version, 0) + 1 " +
		"WHERE id = ? AND (usage_limit IS NULL OR COALESCE(used_count, 0) < usage_limit)"
	res, err := r.q(ctx).ExecContext(ctx, query, promoID)
	if err != nil {
		return 0, fmt.Errorf("increment promotion used_count: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("promotion rows affected: %w", err)
	}
	return affected, nil
}

// InsertPromotionUsage inserts a promotion_usages row protected by uq_promotion_usage_booking.
func (r *SQLRepository) InsertPromotionUsage(ctx context.Context, promoID, userID, bookingID int64, usedAt time.Time) error {
	_, err := r.q(ctx).ExecContext(
		ctx,
		"INSERT INTO promotion_usages (promotion_id, user_id, booking_id, used_at) VALUES (?, ?, ?, ?)",
		promoID, userID, bookingID, usedAt,
	)
	if err != nil {
		return fmt.Errorf("insert promotion usage: %w", err)
	}
	return nil
}

// UserExists checks whether a user row exists by ID.
func (r *SQLRepository) UserExists(ctx context.Context, userID int64) (bool, error) {
	var exists bool
	err := r.q(ctx).QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)", userID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check user exists: %w", err)
	}
	return exists, nil
}

// UserPromotionExists checks whether userID already saved normalizedCode (case-insensitive).
func (r *SQLRepository) UserPromotionExists(ctx context.Context, userID int64, normalizedCode string) (bool, error) {
	var exists int
	err := r.q(ctx).QueryRowContext(
		ctx,
		"SELECT 1 FROM user_promotions WHERE user_id = ? AND LOWER(promo_code) = LOWER(?) LIMIT 1",
		userID, normalizedCode,
	).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check user promotion exists: %w", err)
	}
	return true, nil
}

// InsertUserPromotion inserts a saved promotion code into user_promotions.
func (r *SQLRepository) InsertUserPromotion(ctx context.Context, userID int64, normalizedCode string, savedAt time.Time) error {
	_, err := r.q(ctx).ExecContext(
		ctx,
		"INSERT INTO user_promotions (user_id, promo_code, saved_at) VALUES (?, ?, ?)",
		userID, normalizedCode, savedAt,
	)
	if err != nil {
		return fmt.Errorf("insert user promotion: %w", err)
	}
	return nil
}
