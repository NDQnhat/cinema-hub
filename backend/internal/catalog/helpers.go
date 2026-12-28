package catalog

import (
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"

	"github.com/go-sql-driver/mysql"
)

const (
	localDateLayout          = "2006-01-02"
	maxComboQuantity         = 50
	maxSavedPromoCodeRunes   = 50
	defaultPageNumber        = 0
	defaultPageSize          = 10
	maxPageSize              = 100
	promotionAppliedMessage  = "Áp mã giảm giá thành công"
	msgBookingNotOwned       = "You do not own this booking"
	msgPromotionNotValid     = "Promotion is not valid"
	msgPromotionAlreadyUsed  = "Promotion has already been applied to this booking"
	msgPromotionLimitReached = "Promotion usage limit reached"
)

// safePageRequest clamps page >= 0 and size into [1, 100] matching MovieController.safePageRequest.
func safePageRequest(page, size int) (int, int) {
	if page < 0 {
		page = 0
	}
	if size < 1 {
		size = 1
	} else if size > maxPageSize {
		size = maxPageSize
	}
	return page, size
}

// parseMovieStatus mirrors MovieController.parseMovieStatus including the STOPPED -> ENDED alias.
func parseMovieStatus(raw string) (*domain.MovieStatus, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	normalized := strings.ToUpper(strings.TrimSpace(raw))
	if normalized == "STOPPED" {
		s := domain.MovieStatusEnded
		return &s, nil
	}
	parsed, err := domain.ParseMovieStatus(normalized)
	if err != nil {
		return nil, domain.NewBusinessException(
			fmt.Sprintf("Invalid movie status: %s. Allowed values: COMING_SOON, NOW_SHOWING, ENDED", raw),
		)
	}
	return &parsed, nil
}

// ParseMovieStatus mirrors MovieController.parseMovieStatus including the STOPPED -> ENDED alias.
func ParseMovieStatus(raw string) (*domain.MovieStatus, error) {
	return parseMovieStatus(raw)
}

// ResolveMovieStatus computes movie status dynamically from releaseDate/endDate vs today,
// mirroring MovieMapper.resolveStatus.
func ResolveMovieStatus(releaseDate, endDate *string, today string) domain.MovieStatus {
	return resolveMovieStatus(releaseDate, endDate, today)
}

// resolveMovieStatus computes movie status dynamically from releaseDate/endDate vs today,
// mirroring MovieMapper.resolveStatus.
func resolveMovieStatus(releaseDate, endDate *string, today string) domain.MovieStatus {
	if endDate != nil && *endDate != "" && today > *endDate {
		return domain.MovieStatusEnded
	}
	if releaseDate != nil && *releaseDate != "" && today < *releaseDate {
		return domain.MovieStatusComingSoon
	}
	return domain.MovieStatusNowShowing
}

// ResolveShowtimeStatus computes showtime status dynamically from stored status and timestamps,
// mirroring ShowtimeServiceImpl.resolveShowtimeStatus.
func ResolveShowtimeStatus(stored *domain.ShowtimeStatus, startTime, endTime, now time.Time) domain.ShowtimeStatus {
	return resolveShowtimeStatus(stored, startTime, endTime, now)
}

// resolveShowtimeStatus computes showtime status dynamically from stored status and timestamps,
// mirroring ShowtimeServiceImpl.resolveShowtimeStatus.
func resolveShowtimeStatus(stored *domain.ShowtimeStatus, startTime, endTime, now time.Time) domain.ShowtimeStatus {
	if stored != nil && *stored == domain.ShowtimeStatusCancelled {
		return domain.ShowtimeStatusCancelled
	}
	if !endTime.IsZero() && !now.Before(endTime) {
		return domain.ShowtimeStatusEnded
	}
	if !startTime.IsZero() && !now.Before(startTime) {
		return domain.ShowtimeStatusOngoing
	}
	return domain.ShowtimeStatusScheduled
}

// calculatePromotionDiscount computes exact integer VND discounts using math/big
// with HALF_UP rounding (away from zero when remainder >= 50/100) to match
// Java BigDecimal.divide(100, 0, RoundingMode.HALF_UP).
func calculatePromotionDiscount(
	discountType domain.DiscountType,
	discountValue int64,
	finalAmount int64,
	maxDiscount *int64,
) (int64, error) {
	var discount int64

	switch discountType {
	case domain.DiscountTypePercent:
		rounded, err := halfUpPercent(finalAmount, discountValue)
		if err != nil {
			return 0, err
		}
		discount = rounded
		if maxDiscount != nil && discount > *maxDiscount {
			discount = *maxDiscount
		}
	case domain.DiscountTypeFixedAmount:
		discount = discountValue
	default:
		return 0, domain.NewBusinessException(msgPromotionNotValid)
	}

	if discount < 0 {
		return 0, domain.NewBusinessException("Promotion discount is invalid")
	}
	if discount > finalAmount {
		discount = finalAmount
	}
	return discount, nil
}

func halfUpPercent(amount, percent int64) (int64, error) {
	prod := new(big.Int).Mul(big.NewInt(amount), big.NewInt(percent))
	hundred := big.NewInt(100)
	quo, rem := new(big.Int).QuoRem(prod, hundred, new(big.Int))

	absRem := new(big.Int).Abs(rem)
	twiceRem := new(big.Int).Lsh(absRem, 1)
	if twiceRem.Cmp(hundred) >= 0 {
		if prod.Sign() < 0 {
			quo.Sub(quo, big.NewInt(1))
		} else {
			quo.Add(quo, big.NewInt(1))
		}
	}
	if !quo.IsInt64() {
		return 0, domain.NewBusinessException("Promotion discount is invalid")
	}
	return quo.Int64(), nil
}

// decimalInt64 scans MySQL DECIMAL(10,0) whole-VND values without using float64.
type decimalInt64 int64

func (d *decimalInt64) Scan(src any) error {
	if src == nil {
		return errors.New("cannot scan NULL into decimalInt64")
	}
	switch v := src.(type) {
	case int64:
		*d = decimalInt64(v)
		return nil
	case uint64:
		val := int64(v)
		if val < 0 {
			return fmt.Errorf("decimalInt64 overflow for uint64 %d", v)
		}
		*d = decimalInt64(val)
		return nil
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

// nullDecimalInt64 scans nullable MySQL DECIMAL(10,0) values without float64.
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

func (n nullDecimalInt64) Ptr() *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}

// nullBitBool scans nullable MySQL BIT(1) columns projected via SQL CASE or raw bytes/bool/int.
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

func nullFloat64Ptr(nf sql.NullFloat64) *float64 {
	if !nf.Valid {
		return nil
	}
	v := nf.Float64
	return &v
}

func nullDatePtr(nt sql.NullTime) *string {
	if !nt.Valid {
		return nil
	}
	s := nt.Time.Format(localDateLayout)
	return &s
}

func nullTimestampPtr(nt sql.NullTime) *string {
	if !nt.Valid {
		return nil
	}
	s := httpx.FormatTimestamp(nt.Time)
	return &s
}

func formatLocalDate(t time.Time) string {
	return t.Format(localDateLayout)
}

func isMySQLDupEntry(err error, constraintHint string) bool {
	var mysqlErr *mysql.MySQLError
	if !errors.As(err, &mysqlErr) || mysqlErr.Number != 1062 {
		return false
	}
	if constraintHint == "" {
		return true
	}
	return strings.Contains(strings.ToLower(mysqlErr.Message), strings.ToLower(constraintHint))
}

func makePlaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func int64Args(ids []int64) []any {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return args
}

func isBookingModifiableStatus(status domain.BookingStatus) bool {
	return status == domain.BookingStatusPending || status == domain.BookingStatusConfirmed
}
