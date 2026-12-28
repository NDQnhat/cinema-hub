package payment

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

// --- Request DTOs ---

// PaymentRequest mirrors com.ptit.movie.dto.request.PaymentRequest (snake_case).
type PaymentRequest struct {
	BookingID       *int64                  `json:"booking_id"`
	Provider        *domain.PaymentProvider `json:"provider"`
	TransactionCode string                  `json:"transaction_code"`
	Amount          *json.Number            `json:"amount"`
	Status          *domain.PaymentStatus   `json:"status"`
	PaidAt          *string                 `json:"paid_at"`
	RawResponse     *string                 `json:"raw_response"`
}

// Validate enforces PaymentRequest Bean Validation constraints and parses optional fields.
func (r *PaymentRequest) Validate() (parsedAmount *int64, parsedPaidAt *time.Time, err error) {
	var errs []string
	if r == nil || r.BookingID == nil {
		errs = append(errs, "bookingId is required")
	} else if *r.BookingID <= 0 {
		errs = append(errs, "bookingId must be positive")
	}
	if r == nil || strings.TrimSpace(r.TransactionCode) == "" {
		errs = append(errs, "transactionCode is required")
	}
	var optErrs []string
	parsedAmount, parsedPaidAt, optErrs = r.validateOptionalFields()
	errs = append(errs, optErrs...)
	if len(errs) > 0 {
		return nil, nil, &httpx.ValidationError{Errors: errs}
	}
	return parsedAmount, parsedPaidAt, nil
}

// ValidatePartial validates only supplied optional fields (provider, status, amount > 0, paid_at)
// without requiring booking_id or transaction_code. Used by StaffPaymentController PUT /staff/payments/{id}
// to mirror Java's missing @Valid annotation while keeping AdminPaymentController strict.
func (r *PaymentRequest) ValidatePartial() (parsedAmount *int64, parsedPaidAt *time.Time, err error) {
	parsedAmount, parsedPaidAt, errs := r.validateOptionalFields()
	if len(errs) > 0 {
		return nil, nil, &httpx.ValidationError{Errors: errs}
	}
	return parsedAmount, parsedPaidAt, nil
}

func (r *PaymentRequest) validateOptionalFields() (parsedAmount *int64, parsedPaidAt *time.Time, errs []string) {
	if r == nil {
		return nil, nil, nil
	}
	if r.Provider != nil && !r.Provider.IsValid() {
		errs = append(errs, "provider is invalid")
	}
	if r.Status != nil && !r.Status.IsValid() {
		errs = append(errs, "status is invalid")
	}
	if r.Amount != nil {
		amt, parseErr := ParseWholeVNDNumber(*r.Amount)
		if parseErr != nil {
			errs = append(errs, "amount must be a valid whole VND amount")
		} else if amt <= 0 {
			errs = append(errs, "amount must be positive")
		} else {
			parsedAmount = &amt
		}
	}
	if r.PaidAt != nil {
		t, parseErr := ParsePaidAt(*r.PaidAt)
		if parseErr != nil {
			errs = append(errs, "paidAt must be a valid ISO-8601 timestamp")
		} else {
			parsedPaidAt = t
		}
	}
	return parsedAmount, parsedPaidAt, errs
}

// RefundReviewRequest mirrors com.ptit.movie.dto.request.RefundReviewRequest,
// extended with optional structured rejection_reason_code (e.g. INVALID_BANK_ACCOUNT).
type RefundReviewRequest struct {
	AdminNote           *string `json:"admin_note"`
	RejectionReasonCode *string `json:"rejection_reason_code"`
}

// Validate checks @Size(max=1000) on admin_note and allowed rejection_reason_code values.
func (r *RefundReviewRequest) Validate() error {
	if r == nil {
		return nil
	}
	if r.AdminNote != nil && utf8.RuneCountInString(*r.AdminNote) > 1000 {
		return &httpx.ValidationError{Errors: []string{"Ghi chú tối đa 1000 ký tự"}}
	}
	if r.RejectionReasonCode != nil && strings.TrimSpace(*r.RejectionReasonCode) != "" {
		code := strings.ToUpper(strings.TrimSpace(*r.RejectionReasonCode))
		switch code {
		case "INVALID_BANK_ACCOUNT", "WRONG_BANK_NAME", "EXPIRED_WINDOW", "POLICY_VIOLATION", "OTHER":
		default:
			return &httpx.ValidationError{Errors: []string{"Mã lý do từ chối không hợp lệ"}}
		}
	}
	return nil
}

// RefundProofURLResponse carries a short-lived (10-minute) Cloudinary signed download URL.
type RefundProofURLResponse struct {
	URL              string `json:"url"`
	ExpiresAt        string `json:"expires_at"`
	ExpiresInSeconds int    `json:"expires_in_seconds"`
}

// LoyaltyRedeemRequest mirrors com.ptit.movie.dto.request.LoyaltyRedeemRequest.
type LoyaltyRedeemRequest struct {
	Points *int `json:"points"`
}

// Validate enforces @NotNull and @Min(1) on points.
func (r *LoyaltyRedeemRequest) Validate() error {
	if r == nil || r.Points == nil {
		return &httpx.ValidationError{Errors: []string{"Số điểm cần quy đổi không được để trống"}}
	}
	if *r.Points < 1 {
		return &httpx.ValidationError{Errors: []string{"Số điểm quy đổi phải lớn hơn 0"}}
	}
	return nil
}

// LoyaltyConfigRequest mirrors com.ptit.movie.dto.request.LoyaltyConfigRequest (15 required fields).
type LoyaltyConfigRequest struct {
	VNDPerPoint        *json.Number `json:"vnd_per_point"`
	PointRedeemVND     *json.Number `json:"point_redeem_value_vnd"`
	MaxRedeemPercent   *int         `json:"max_redeem_percent"`
	SilverMinPoints    *int         `json:"silver_min_points"`
	SilverMinSpend     *json.Number `json:"silver_min_spend"`
	SilverMinTickets   *int         `json:"silver_min_tickets"`
	SilverMultiplier   *json.Number `json:"silver_multiplier"`
	GoldMinPoints      *int         `json:"gold_min_points"`
	GoldMinSpend       *json.Number `json:"gold_min_spend"`
	GoldMinTickets     *int         `json:"gold_min_tickets"`
	GoldMultiplier     *json.Number `json:"gold_multiplier"`
	PlatinumMinPoints  *int         `json:"platinum_min_points"`
	PlatinumMinSpend   *json.Number `json:"platinum_min_spend"`
	PlatinumMinTickets *int         `json:"platinum_min_tickets"`
	PlatinumMultiplier *json.Number `json:"platinum_multiplier"`
}

// ParsedLoyaltyConfig holds validated integer VND and basis-point fields from LoyaltyConfigRequest.
type ParsedLoyaltyConfig struct {
	VNDPerPoint        int64
	PointRedeemVND     int64
	MaxRedeemPercent   int
	SilverMinPoints    int
	SilverMinSpend     int64
	SilverMinTickets   int
	SilverMultBps      int64
	GoldMinPoints      int
	GoldMinSpend       int64
	GoldMinTickets     int
	GoldMultBps        int64
	PlatinumMinPoints  int
	PlatinumMinSpend   int64
	PlatinumMinTickets int
	PlatinumMultBps    int64
}

// Validate checks all 15 required LoyaltyConfigRequest fields and exact bounds.
func (r *LoyaltyConfigRequest) Validate() (ParsedLoyaltyConfig, error) {
	var out ParsedLoyaltyConfig
	if r == nil {
		return out, &httpx.ValidationError{Errors: []string{"request body is required"}}
	}
	var errs []string

	checkWholeMin := func(field string, raw *json.Number, minVal int64, dst *int64) {
		if raw == nil {
			errs = append(errs, field+" is required")
			return
		}
		v, err := ParseWholeVNDNumber(*raw)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s must be a valid whole number", field))
			return
		}
		if v < minVal {
			errs = append(errs, fmt.Sprintf("%s must be >= %d", field, minVal))
			return
		}
		*dst = v
	}

	checkIntRange := func(field string, raw *int, minVal int, maxVal int, dst *int) {
		if raw == nil {
			errs = append(errs, field+" is required")
			return
		}
		if *raw < minVal || (maxVal > 0 && *raw > maxVal) {
			if maxVal > 0 {
				errs = append(errs, fmt.Sprintf("%s must be between %d and %d", field, minVal, maxVal))
			} else {
				errs = append(errs, fmt.Sprintf("%s must be >= %d", field, minVal))
			}
			return
		}
		*dst = *raw
	}

	checkMult := func(field string, raw *json.Number, dst *int64) {
		if raw == nil {
			errs = append(errs, field+" is required")
			return
		}
		bps, err := ParseMultiplierBps(*raw)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %s", field, err.Error()))
			return
		}
		*dst = bps
	}

	checkWholeMin("vndPerPoint", r.VNDPerPoint, 100, &out.VNDPerPoint)
	checkWholeMin("pointRedeemValueVnd", r.PointRedeemVND, 100, &out.PointRedeemVND)
	checkIntRange("maxRedeemPercent", r.MaxRedeemPercent, 1, 100, &out.MaxRedeemPercent)

	checkIntRange("silverMinPoints", r.SilverMinPoints, 1, 0, &out.SilverMinPoints)
	checkWholeMin("silverMinSpend", r.SilverMinSpend, 0, &out.SilverMinSpend)
	checkIntRange("silverMinTickets", r.SilverMinTickets, 1, 0, &out.SilverMinTickets)
	checkMult("silverMultiplier", r.SilverMultiplier, &out.SilverMultBps)

	checkIntRange("goldMinPoints", r.GoldMinPoints, 1, 0, &out.GoldMinPoints)
	checkWholeMin("goldMinSpend", r.GoldMinSpend, 0, &out.GoldMinSpend)
	checkIntRange("goldMinTickets", r.GoldMinTickets, 1, 0, &out.GoldMinTickets)
	checkMult("goldMultiplier", r.GoldMultiplier, &out.GoldMultBps)

	checkIntRange("platinumMinPoints", r.PlatinumMinPoints, 1, 0, &out.PlatinumMinPoints)
	checkWholeMin("platinumMinSpend", r.PlatinumMinSpend, 0, &out.PlatinumMinSpend)
	checkIntRange("platinumMinTickets", r.PlatinumMinTickets, 1, 0, &out.PlatinumMinTickets)
	checkMult("platinumMultiplier", r.PlatinumMultiplier, &out.PlatinumMultBps)

	if len(errs) > 0 {
		return ParsedLoyaltyConfig{}, &httpx.ValidationError{Errors: errs}
	}
	return out, nil
}

const (
	adminPointLogPrefix       = "[Admin] "
	maxAdminAdjustReasonRunes = 255 - len(adminPointLogPrefix)
)

// AdminPointAdjustRequest mirrors com.ptit.movie.dto.request.AdminPointAdjustRequest.
type AdminPointAdjustRequest struct {
	Delta  *int   `json:"delta"`
	Reason string `json:"reason"`
}

// Validate enforces @NotNull on delta and @NotBlank/@Size(max=247) on trimmed reason so
// prepending "[Admin] " (8 chars) never overflows point_logs.reason VARCHAR(255).
func (r *AdminPointAdjustRequest) Validate() error {
	var errs []string
	if r == nil || r.Delta == nil {
		errs = append(errs, "Số điểm điều chỉnh không được để trống")
	}
	if r == nil || strings.TrimSpace(r.Reason) == "" {
		errs = append(errs, "Vui lòng nhập lý do điều chỉnh")
	} else if utf8.RuneCountInString(strings.TrimSpace(r.Reason)) > maxAdminAdjustReasonRunes {
		errs = append(errs, fmt.Sprintf("Lý do tối đa %d ký tự", maxAdminAdjustReasonRunes))
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// --- Response DTOs (preserve meaningful 0 / false / "" / []) ---

// PaymentResponse mirrors com.ptit.movie.dto.response.PaymentResponse.
type PaymentResponse struct {
	ID              int64                  `json:"id"`
	BookingID       *int64                 `json:"booking_id,omitempty"`
	BookingCode     *string                `json:"booking_code,omitempty"`
	UserFullName    *string                `json:"user_full_name,omitempty"`
	UserEmail       *string                `json:"user_email,omitempty"`
	Provider        domain.PaymentProvider `json:"provider"`
	TransactionCode *string                `json:"transaction_code,omitempty"`
	Amount          int64                  `json:"amount"`
	Status          *domain.PaymentStatus  `json:"status,omitempty"`
	PaidAt          *string                `json:"paid_at,omitempty"`
	RawResponse     *string                `json:"raw_response,omitempty"`
	CreatedAt       *string                `json:"created_at,omitempty"`
}

// CreateSePayQrResponse mirrors com.ptit.movie.dto.response.CreateSePayQrResponse.
type CreateSePayQrResponse struct {
	QrURL           string `json:"qr_url"`
	OrderCode       string `json:"order_code"`
	Amount          int64  `json:"amount"`
	TransferContent string `json:"transfer_content"`
}

// PayOsPaymentLinkResponse mirrors com.ptit.movie.dto.response.PayOsPaymentLinkResponse.
// Stored under payments.raw_response["payOsPaymentLink"] with camelCase keys matching Java.
type PayOsPaymentLinkResponse struct {
	CheckoutURL   string `json:"checkoutUrl,omitempty"`
	OrderCode     *int64 `json:"orderCode,omitempty"`
	PaymentLinkID string `json:"paymentLinkId,omitempty"`
	Status        string `json:"status,omitempty"`
	QrCode        string `json:"qrCode,omitempty"`
}

// SePayTransaction mirrors com.ptit.movie.dto.response.SePayTransaction.
type SePayTransaction struct {
	ID                 *int64 `json:"id,omitempty"`
	TransactionContent string `json:"transaction_content,omitempty"`
	Amount             *int64 `json:"amount,omitempty"`
	TransactionDate    string `json:"transaction_date,omitempty"`
	Status             string `json:"status,omitempty"`
}

// LoyaltyConfigResponse mirrors com.ptit.movie.dto.response.LoyaltyConfigResponse.
// Multipliers serialize as JSON numbers (e.g. 1.10, 1.25, 1.50).
type LoyaltyConfigResponse struct {
	ID                 int64       `json:"id"`
	VNDPerPoint        int64       `json:"vnd_per_point"`
	PointRedeemVND     int64       `json:"point_redeem_value_vnd"`
	MaxRedeemPercent   int         `json:"max_redeem_percent"`
	SilverMinPoints    int         `json:"silver_min_points"`
	SilverMinSpend     int64       `json:"silver_min_spend"`
	SilverMinTickets   int         `json:"silver_min_tickets"`
	SilverMultiplier   json.Number `json:"silver_multiplier"`
	GoldMinPoints      int         `json:"gold_min_points"`
	GoldMinSpend       int64       `json:"gold_min_spend"`
	GoldMinTickets     int         `json:"gold_min_tickets"`
	GoldMultiplier     json.Number `json:"gold_multiplier"`
	PlatinumMinPoints  int         `json:"platinum_min_points"`
	PlatinumMinSpend   int64       `json:"platinum_min_spend"`
	PlatinumMinTickets int         `json:"platinum_min_tickets"`
	PlatinumMultiplier json.Number `json:"platinum_multiplier"`
	UpdatedAt          *string     `json:"updated_at,omitempty"`
}

// LoyaltyProfileResponse mirrors com.ptit.movie.dto.response.LoyaltyProfileResponse.
type LoyaltyProfileResponse struct {
	UserID                  int64                 `json:"user_id"`
	CurrentPoints           int                   `json:"current_points"`
	TotalEarned             int                   `json:"total_earned"`
	TotalSpend              int64                 `json:"total_spend"`
	TotalTickets            int                   `json:"total_tickets"`
	Tier                    domain.LoyaltyTier    `json:"tier"`
	TierMultiplier          json.Number           `json:"tier_multiplier"`
	NextTier                *domain.LoyaltyTier   `json:"next_tier,omitempty"`
	NextTierProgressPercent int                   `json:"next_tier_progress_percent"`
	PointsToNextTier        int                   `json:"points_to_next_tier"`
	SpendToNextTier         int64                 `json:"spend_to_next_tier"`
	TicketsToNextTier       int                   `json:"tickets_to_next_tier"`
	UpdatedAt               *string               `json:"updated_at,omitempty"`
	Config                  LoyaltyConfigResponse `json:"config"`
}

// LoyaltyRedeemResponse mirrors com.ptit.movie.dto.response.LoyaltyRedeemResponse.
type LoyaltyRedeemResponse struct {
	BookingID       int64 `json:"booking_id"`
	PointsUsed      int   `json:"points_used"`
	PointsDiscount  int64 `json:"points_discount"`
	FinalAmount     int64 `json:"final_amount"`
	RemainingPoints int   `json:"remaining_points"`
}

// PointLogResponse mirrors com.ptit.movie.dto.response.PointLogResponse.
type PointLogResponse struct {
	ID           int64                   `json:"id"`
	BookingID    *int64                  `json:"booking_id,omitempty"`
	BookingCode  *string                 `json:"booking_code,omitempty"`
	ChangeAmount int                     `json:"change_amount"`
	ActionType   *domain.PointActionType `json:"action_type,omitempty"`
	Reason       *string                 `json:"reason,omitempty"`
	CreatedAt    *string                 `json:"created_at,omitempty"`
}

// AdminLoyaltyMemberResponse mirrors com.ptit.movie.dto.response.AdminLoyaltyMemberResponse.
type AdminLoyaltyMemberResponse struct {
	UserID        int64              `json:"user_id"`
	FullName      *string            `json:"full_name,omitempty"`
	Email         *string            `json:"email,omitempty"`
	CurrentPoints int                `json:"current_points"`
	TotalEarned   int                `json:"total_earned"`
	TotalSpend    int64              `json:"total_spend"`
	TotalTickets  int                `json:"total_tickets"`
	Tier          domain.LoyaltyTier `json:"tier"`
	UpdatedAt     *string            `json:"updated_at,omitempty"`
}

// --- Decoding & Exact Numeric Helpers ---

// DecodeOptionalJSON decodes an optional JSON object body into dst.
// Empty/nil/whitespace-only bodies succeed without modifying dst; oversized,
// malformed, or multi-token bodies return *httpx.BadRequestBodyError.
func DecodeOptionalJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if r == nil || r.Body == nil {
		return nil
	}
	limited := http.MaxBytesReader(w, r.Body, httpx.MaxJSONBodyBytes)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return &httpx.BadRequestBodyError{Cause: err}
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(dst); err != nil {
		return &httpx.BadRequestBodyError{Cause: err}
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return &httpx.BadRequestBodyError{Cause: errors.New("unexpected trailing JSON content")}
		}
		return &httpx.BadRequestBodyError{Cause: err}
	}
	return nil
}

// DecodeJSONUseNumber decodes a single required JSON body preserving exact numeric digits via UseNumber.
func DecodeJSONUseNumber(w http.ResponseWriter, r *http.Request, dst any) error {
	if r == nil || r.Body == nil {
		return &httpx.BadRequestBodyError{Cause: errors.New("empty request body")}
	}
	limited := http.MaxBytesReader(w, r.Body, httpx.MaxJSONBodyBytes)
	dec := json.NewDecoder(limited)
	dec.UseNumber()
	if err := dec.Decode(dst); err != nil {
		return &httpx.BadRequestBodyError{Cause: err}
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return &httpx.BadRequestBodyError{Cause: errors.New("unexpected trailing JSON content")}
		}
		return &httpx.BadRequestBodyError{Cause: err}
	}
	return nil
}

var paidAtLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04:05.999999999",
	"2006-01-02T15:04:05",
	"2006-01-02T15:04",
}

// ParsePaidAt parses ISO-8601 local timestamps (as sent by admin-web) or RFC3339 timestamps.
func ParsePaidAt(raw string) (*time.Time, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, nil
	}
	for _, layout := range paidAtLayouts {
		var (
			t   time.Time
			err error
		)
		if layout == time.RFC3339Nano {
			t, err = time.Parse(layout, s)
		} else {
			t, err = time.ParseInLocation(layout, s, time.Local)
		}
		if err == nil {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("invalid timestamp %q", raw)
}

// ParseWholeVNDNumber parses a json.Number representing an exact whole VND integer without float64.
func ParseWholeVNDNumber(n json.Number) (int64, error) {
	return ParseWholeVNDString(n.String())
}

// ParseWholeVNDString parses a decimal string representing an exact whole VND integer without float64.
func ParseWholeVNDString(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" || len(s) > 64 {
		return 0, fmt.Errorf("invalid amount %q", raw)
	}
	if v, err := strconv.ParseInt(s, 10, 64); err == nil {
		return v, nil
	}
	if strings.ContainsAny(s, "eE") && !isSafeExponentLength(s) {
		return 0, fmt.Errorf("invalid amount exponent %q", raw)
	}
	rat, ok := new(big.Rat).SetString(s)
	if !ok {
		return 0, fmt.Errorf("invalid amount %q", raw)
	}
	if !rat.IsInt() {
		return 0, fmt.Errorf("amount must be a whole number: %q", raw)
	}
	num := rat.Num()
	if !num.IsInt64() {
		return 0, fmt.Errorf("amount overflows int64: %q", raw)
	}
	return num.Int64(), nil
}

// ParseMultiplierBps parses a DECIMAL(4,2) multiplier (>= 1.00, <= 99.99, max 2 decimal places)
// into integer basis points (x100) without float64.
func ParseMultiplierBps(n json.Number) (int64, error) {
	s := strings.TrimSpace(n.String())
	if s == "" || len(s) > 32 {
		return 0, errors.New("must be a valid number")
	}
	if strings.ContainsAny(s, "eE") && !isSafeExponentLength(s) {
		return 0, errors.New("exponent out of range")
	}
	rat, ok := new(big.Rat).SetString(s)
	if !ok {
		return 0, errors.New("must be a valid number")
	}
	scaled := new(big.Rat).Mul(rat, big.NewRat(100, 1))
	if !scaled.IsInt() {
		return 0, errors.New("supports at most 2 decimal places")
	}
	if !scaled.Num().IsInt64() {
		return 0, errors.New("out of range")
	}
	bps := scaled.Num().Int64()
	if bps < 100 {
		return 0, errors.New("must be >= 1.0")
	}
	if bps > 9999 {
		return 0, errors.New("must be <= 99.99")
	}
	return bps, nil
}

func isSafeExponentLength(s string) bool {
	idx := strings.IndexAny(s, "eE")
	if idx < 0 || idx+1 >= len(s) {
		return false
	}
	exp, err := strconv.Atoi(s[idx+1:])
	if err != nil {
		return false
	}
	return exp >= -10 && exp <= 18
}

func multiplierJSONNumber(bps int64) json.Number {
	whole := bps / 100
	frac := bps % 100
	if frac < 0 {
		frac = -frac
	}
	return json.Number(fmt.Sprintf("%d.%02d", whole, frac))
}

func formatVNDWithCommas(amount int64) string {
	neg := amount < 0
	var digits string
	if neg {
		// Handle math.MinInt64 safely via big.Int.
		digits = new(big.Int).Abs(big.NewInt(amount)).String()
	} else {
		digits = strconv.FormatInt(amount, 10)
	}
	n := len(digits)
	if n <= 3 {
		if neg {
			return "-" + digits + "đ"
		}
		return digits + "đ"
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	prefix := n % 3
	if prefix > 0 {
		b.WriteString(digits[:prefix])
		if n > prefix {
			b.WriteByte(',')
		}
	}
	for i := prefix; i < n; i += 3 {
		b.WriteString(digits[i : i+3])
		if i+3 < n {
			b.WriteByte(',')
		}
	}
	b.WriteString("đ")
	return b.String()
}
