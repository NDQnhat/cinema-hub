package adminops

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"cinema-hub-backend-go/internal/adminvenue"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

const localDateLayout = "2006-01-02"

// LocalDate decodes strictly formatted YYYY-MM-DD JSON strings matching Jackson LocalDate.
type LocalDate struct {
	Time time.Time
}

// UnmarshalJSON rejects empty strings, timestamps, invalid calendar dates, non-strings, and null.
func (d *LocalDate) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return errors.New("invalid local date: null")
	}
	var raw string
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return fmt.Errorf("invalid local date: %w", err)
	}
	if len(raw) != len(localDateLayout) {
		return fmt.Errorf("invalid local date: %q", raw)
	}
	parsed, err := time.ParseInLocation(localDateLayout, raw, time.Local)
	if err != nil || parsed.Format(localDateLayout) != raw {
		return fmt.Errorf("invalid local date: %q", raw)
	}
	d.Time = parsed
	return nil
}

// MarshalJSON serializes LocalDate as "YYYY-MM-DD".
func (d LocalDate) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Time.Format(localDateLayout))
}

// String returns the "YYYY-MM-DD" representation.
func (d LocalDate) String() string {
	return d.Time.Format(localDateLayout)
}

func decodeJSONObject(data []byte) (map[string]json.RawMessage, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, errors.New("request body must be a JSON object")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &fields); err != nil {
		return nil, fmt.Errorf("request body must be a JSON object: %w", err)
	}
	if fields == nil {
		return nil, errors.New("request body must be a JSON object")
	}
	return fields, nil
}

func isJSONNull(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

func decodeEnumField[T ~string](raw json.RawMessage, field string, parse func(string) (T, error)) (*T, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	parsed, err := parse(s)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	return &parsed, nil
}

func decodeStringField(raw json.RawMessage, field string) (*string, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	return &s, nil
}

func decodeIntField(raw json.RawMessage, field string) (*int, error) {
	var v int32
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	iv := int(v)
	return &iv, nil
}

func decodeInt64Field(raw json.RawMessage, field string) (*int64, error) {
	var v int64
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	return &v, nil
}

func decodeBoolField(raw json.RawMessage, field string) (*bool, error) {
	var v bool
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	return &v, nil
}

func decodeWholeVNDField(raw json.RawMessage, field string) (*adminvenue.WholeVND, error) {
	var v adminvenue.WholeVND
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	return &v, nil
}

func decodeLocalDateTimeField(raw json.RawMessage, field string) (*adminvenue.LocalDateTime, error) {
	var v adminvenue.LocalDateTime
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	return &v, nil
}

func decodeLocalDateField(raw json.RawMessage, field string) (*LocalDate, error) {
	var v LocalDate
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	return &v, nil
}

// --- Price Config DTOs ---

// PriceConfigRequest mirrors com.ptit.movie.dto.request.PriceConfigRequest.
type PriceConfigRequest struct {
	DayType         *domain.PriceDayType `json:"day_type"`
	TimeSlot        *domain.TimeSlot     `json:"time_slot"`
	SeatTypeID      *int64               `json:"seat_type_id"`
	HallType        *domain.HallType     `json:"hall_type"`
	SurchargeAmount *adminvenue.WholeVND `json:"surcharge_amount"`
}

// UnmarshalJSON strictly validates JSON object shape, enum names, and whole-VND numeric values.
func (r *PriceConfigRequest) UnmarshalJSON(data []byte) error {
	fields, err := decodeJSONObject(data)
	if err != nil {
		return err
	}
	var out PriceConfigRequest
	if raw, ok := fields["day_type"]; ok && !isJSONNull(raw) {
		if out.DayType, err = decodeEnumField(raw, "day_type", domain.ParsePriceDayType); err != nil {
			return err
		}
	}
	if raw, ok := fields["time_slot"]; ok && !isJSONNull(raw) {
		if out.TimeSlot, err = decodeEnumField(raw, "time_slot", domain.ParseTimeSlot); err != nil {
			return err
		}
	}
	if raw, ok := fields["seat_type_id"]; ok && !isJSONNull(raw) {
		if out.SeatTypeID, err = decodeInt64Field(raw, "seat_type_id"); err != nil {
			return err
		}
	}
	if raw, ok := fields["hall_type"]; ok && !isJSONNull(raw) {
		if out.HallType, err = decodeEnumField(raw, "hall_type", domain.ParseHallType); err != nil {
			return err
		}
	}
	if raw, ok := fields["surcharge_amount"]; ok && !isJSONNull(raw) {
		if out.SurchargeAmount, err = decodeWholeVNDField(raw, "surcharge_amount"); err != nil {
			return err
		}
	}
	*r = out
	return nil
}

// Validate enforces PriceConfigRequest Bean Validation rules in deterministic order.
func (r *PriceConfigRequest) Validate() error {
	var errs []string
	if r.DayType == nil {
		errs = append(errs, "day_type: dayType is required")
	}
	if r.TimeSlot == nil {
		errs = append(errs, "time_slot: timeSlot is required")
	}
	if r.SeatTypeID == nil {
		errs = append(errs, "seat_type_id: seatTypeId is required")
	}
	if r.HallType == nil {
		errs = append(errs, "hall_type: hallType is required")
	}
	if r.SurchargeAmount == nil {
		errs = append(errs, "surcharge_amount: surchargeAmount is required")
	} else if *r.SurchargeAmount < 0 {
		errs = append(errs, "surcharge_amount: surchargeAmount must be greater than or equal to 0")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// PriceConfigResponse mirrors com.ptit.movie.dto.response.PriceConfigResponse.
// Non-nil SurchargeAmount of 0 always serializes.
type PriceConfigResponse struct {
	ID              int32               `json:"id"`
	DayType         domain.PriceDayType `json:"day_type"`
	TimeSlot        domain.TimeSlot     `json:"time_slot"`
	SeatTypeID      *int64              `json:"seat_type_id,omitempty"`
	HallType        domain.HallType     `json:"hall_type"`
	SurchargeAmount *int64              `json:"surcharge_amount,omitempty"`
}

// --- Combo / Concession DTOs ---

// ConcessionRequest mirrors com.ptit.movie.dto.request.ConcessionRequest.
type ConcessionRequest struct {
	Name        *string                    `json:"name"`
	Description *string                    `json:"description"`
	Price       *adminvenue.WholeVND       `json:"price"`
	ImageURL    *string                    `json:"image_url"`
	Category    *domain.ConcessionCategory `json:"category"`
	IsActive    *bool                      `json:"is_active"`
	Stock       *int                       `json:"stock"`
}

// UnmarshalJSON strictly validates JSON object shape, category enum, and numeric fields.
func (r *ConcessionRequest) UnmarshalJSON(data []byte) error {
	fields, err := decodeJSONObject(data)
	if err != nil {
		return err
	}
	var out ConcessionRequest
	if raw, ok := fields["name"]; ok && !isJSONNull(raw) {
		if out.Name, err = decodeStringField(raw, "name"); err != nil {
			return err
		}
	}
	if raw, ok := fields["description"]; ok && !isJSONNull(raw) {
		if out.Description, err = decodeStringField(raw, "description"); err != nil {
			return err
		}
	}
	if raw, ok := fields["price"]; ok && !isJSONNull(raw) {
		if out.Price, err = decodeWholeVNDField(raw, "price"); err != nil {
			return err
		}
	}
	if raw, ok := fields["image_url"]; ok && !isJSONNull(raw) {
		if out.ImageURL, err = decodeStringField(raw, "image_url"); err != nil {
			return err
		}
	}
	if raw, ok := fields["category"]; ok && !isJSONNull(raw) {
		if out.Category, err = decodeEnumField(raw, "category", domain.ParseConcessionCategory); err != nil {
			return err
		}
	}
	if raw, ok := fields["is_active"]; ok && !isJSONNull(raw) {
		if out.IsActive, err = decodeBoolField(raw, "is_active"); err != nil {
			return err
		}
	}
	if raw, ok := fields["stock"]; ok && !isJSONNull(raw) {
		if out.Stock, err = decodeIntField(raw, "stock"); err != nil {
			return err
		}
	}
	*r = out
	return nil
}

// Validate enforces ConcessionRequest Bean Validation rules using rune counts for multi-byte safety.
func (r *ConcessionRequest) Validate() error {
	var errs []string
	if r.Name == nil || strings.TrimSpace(*r.Name) == "" {
		errs = append(errs, "name: Tên combo không được để trống")
	} else if utf8.RuneCountInString(*r.Name) > 200 {
		errs = append(errs, "name: Tên combo tối đa 200 ký tự")
	}
	if r.Price == nil {
		errs = append(errs, "price: Giá combo không được để trống")
	} else if *r.Price < 0 {
		errs = append(errs, "price: Giá combo không được âm")
	}
	if r.ImageURL != nil && utf8.RuneCountInString(*r.ImageURL) > 500 {
		errs = append(errs, "image_url: URL hình ảnh tối đa 500 ký tự")
	}
	if r.Category == nil {
		errs = append(errs, "category: Danh mục combo không được để trống")
	}
	if r.Stock != nil && *r.Stock < 0 {
		errs = append(errs, "stock: Số lượng tồn kho không được âm")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// ConcessionStockUpdateRequest mirrors com.ptit.movie.dto.request.ConcessionStockUpdateRequest.
type ConcessionStockUpdateRequest struct {
	Stock *int `json:"stock"`
	Delta *int `json:"delta"`
}

// UnmarshalJSON strictly validates JSON object shape and integer stock/delta fields.
func (r *ConcessionStockUpdateRequest) UnmarshalJSON(data []byte) error {
	fields, err := decodeJSONObject(data)
	if err != nil {
		return err
	}
	var out ConcessionStockUpdateRequest
	if raw, ok := fields["stock"]; ok && !isJSONNull(raw) {
		if out.Stock, err = decodeIntField(raw, "stock"); err != nil {
			return err
		}
	}
	if raw, ok := fields["delta"]; ok && !isJSONNull(raw) {
		if out.Delta, err = decodeIntField(raw, "delta"); err != nil {
			return err
		}
	}
	*r = out
	return nil
}

// Validate enforces ConcessionStockUpdateRequest Bean Validation rules.
func (r *ConcessionStockUpdateRequest) Validate() error {
	if r.Stock != nil && *r.Stock < 0 {
		return &httpx.ValidationError{Errors: []string{"stock: Số lượng tồn kho không được âm"}}
	}
	return nil
}

// ConcessionResponse mirrors com.ptit.movie.dto.response.ConcessionResponse.
// Price and Stock omit `omitempty` so 0 always serializes.
type ConcessionResponse struct {
	ID          int64                     `json:"id"`
	Name        string                    `json:"name"`
	Description *string                   `json:"description,omitempty"`
	Price       int64                     `json:"price"`
	ImageURL    *string                   `json:"image_url,omitempty"`
	Category    domain.ConcessionCategory `json:"category"`
	IsActive    *bool                     `json:"is_active,omitempty"`
	Stock       int                       `json:"stock"`
}

// DeleteComboResult mirrors AdminComboController.deleteCombo response payload.
// Both fields omit `omitempty` so false always serializes.
type DeleteComboResult struct {
	Deleted     bool `json:"deleted"`
	Deactivated bool `json:"deactivated"`
}

// --- Promotion DTOs ---

// PromotionRequest mirrors com.ptit.movie.dto.request.PromotionRequest (no Bean Validation; service validates).
type PromotionRequest struct {
	Code               *string                   `json:"code"`
	Description        *string                   `json:"description"`
	ClearDescription   bool                      `json:"-"`
	DiscountType       *domain.DiscountType      `json:"discount_type"`
	DiscountValue      *adminvenue.WholeVND      `json:"discount_value"`
	MinOrderValue      *adminvenue.WholeVND      `json:"min_order_value"`
	ClearMinOrderValue bool                      `json:"-"`
	MaxDiscount        *adminvenue.WholeVND      `json:"max_discount"`
	ClearMaxDiscount   bool                      `json:"-"`
	UsageLimit         *int                      `json:"usage_limit"`
	ClearUsageLimit    bool                      `json:"-"`
	UsedCount          *int                      `json:"used_count"`
	StartTime          *adminvenue.LocalDateTime `json:"start_time"`
	EndTime            *adminvenue.LocalDateTime `json:"end_time"`
	IsActive           *bool                     `json:"is_active"`
}

// UnmarshalJSON strictly validates JSON object shape, DiscountType enum, whole-VND numbers, and naive local ISO datetimes.
func (r *PromotionRequest) UnmarshalJSON(data []byte) error {
	fields, err := decodeJSONObject(data)
	if err != nil {
		return err
	}
	var out PromotionRequest
	if raw, ok := fields["code"]; ok && !isJSONNull(raw) {
		if out.Code, err = decodeStringField(raw, "code"); err != nil {
			return err
		}
	}
	if raw, ok := fields["description"]; ok {
		if isJSONNull(raw) {
			out.ClearDescription = true
		} else if out.Description, err = decodeStringField(raw, "description"); err != nil {
			return err
		}
	}
	if raw, ok := fields["discount_type"]; ok && !isJSONNull(raw) {
		if out.DiscountType, err = decodeEnumField(raw, "discount_type", domain.ParseDiscountType); err != nil {
			return err
		}
	}
	if raw, ok := fields["discount_value"]; ok && !isJSONNull(raw) {
		if out.DiscountValue, err = decodeWholeVNDField(raw, "discount_value"); err != nil {
			return err
		}
	}
	if raw, ok := fields["min_order_value"]; ok {
		if isJSONNull(raw) {
			out.ClearMinOrderValue = true
		} else if out.MinOrderValue, err = decodeWholeVNDField(raw, "min_order_value"); err != nil {
			return err
		}
	}
	if raw, ok := fields["max_discount"]; ok {
		if isJSONNull(raw) {
			out.ClearMaxDiscount = true
		} else if out.MaxDiscount, err = decodeWholeVNDField(raw, "max_discount"); err != nil {
			return err
		}
	}
	if raw, ok := fields["usage_limit"]; ok {
		if isJSONNull(raw) {
			out.ClearUsageLimit = true
		} else if out.UsageLimit, err = decodeIntField(raw, "usage_limit"); err != nil {
			return err
		}
	}
	if raw, ok := fields["used_count"]; ok && !isJSONNull(raw) {
		if out.UsedCount, err = decodeIntField(raw, "used_count"); err != nil {
			return err
		}
	}
	if raw, ok := fields["start_time"]; ok && !isJSONNull(raw) {
		if out.StartTime, err = decodeLocalDateTimeField(raw, "start_time"); err != nil {
			return err
		}
	}
	if raw, ok := fields["end_time"]; ok && !isJSONNull(raw) {
		if out.EndTime, err = decodeLocalDateTimeField(raw, "end_time"); err != nil {
			return err
		}
	}
	if raw, ok := fields["is_active"]; ok && !isJSONNull(raw) {
		if out.IsActive, err = decodeBoolField(raw, "is_active"); err != nil {
			return err
		}
	}
	*r = out
	return nil
}

// PromotionResponse mirrors com.ptit.movie.dto.response.PromotionResponse.
// DiscountValue and UsedCount omit `omitempty` so 0 always serializes.
type PromotionResponse struct {
	ID            int64               `json:"id"`
	Code          string              `json:"code"`
	Description   *string             `json:"description,omitempty"`
	DiscountType  domain.DiscountType `json:"discount_type"`
	DiscountValue int64               `json:"discount_value"`
	MinOrderValue *int64              `json:"min_order_value,omitempty"`
	MaxDiscount   *int64              `json:"max_discount,omitempty"`
	UsageLimit    *int                `json:"usage_limit,omitempty"`
	UsedCount     int                 `json:"used_count"`
	StartTime     string              `json:"start_time"`
	EndTime       string              `json:"end_time"`
	IsActive      *bool               `json:"is_active,omitempty"`
	CreatedAt     *string             `json:"created_at,omitempty"`
}

// --- User DTOs ---

// UserRequest mirrors com.ptit.movie.dto.request.UserRequest (no Bean Validation; role_id decoded and strictly ignored).
type UserRequest struct {
	Email       *string        `json:"email"`
	Phone       *string        `json:"phone"`
	Password    *string        `json:"password"`
	FullName    *string        `json:"full_name"`
	AvatarURL   *string        `json:"avatar_url"`
	DateOfBirth *LocalDate     `json:"date_of_birth"`
	Gender      *domain.Gender `json:"gender"`
	RoleID      *int           `json:"role_id"`
	IsActive    *bool          `json:"is_active"`
}

// UnmarshalJSON strictly validates JSON object shape, YYYY-MM-DD date_of_birth, Gender enum, and field types.
func (r *UserRequest) UnmarshalJSON(data []byte) error {
	fields, err := decodeJSONObject(data)
	if err != nil {
		return err
	}
	var out UserRequest
	if raw, ok := fields["email"]; ok && !isJSONNull(raw) {
		if out.Email, err = decodeStringField(raw, "email"); err != nil {
			return err
		}
	}
	if raw, ok := fields["phone"]; ok && !isJSONNull(raw) {
		if out.Phone, err = decodeStringField(raw, "phone"); err != nil {
			return err
		}
	}
	if raw, ok := fields["password"]; ok && !isJSONNull(raw) {
		if out.Password, err = decodeStringField(raw, "password"); err != nil {
			return err
		}
	}
	if raw, ok := fields["full_name"]; ok && !isJSONNull(raw) {
		if out.FullName, err = decodeStringField(raw, "full_name"); err != nil {
			return err
		}
	}
	if raw, ok := fields["avatar_url"]; ok && !isJSONNull(raw) {
		if out.AvatarURL, err = decodeStringField(raw, "avatar_url"); err != nil {
			return err
		}
	}
	if raw, ok := fields["date_of_birth"]; ok && !isJSONNull(raw) {
		if out.DateOfBirth, err = decodeLocalDateField(raw, "date_of_birth"); err != nil {
			return err
		}
	}
	if raw, ok := fields["gender"]; ok && !isJSONNull(raw) {
		if out.Gender, err = decodeEnumField(raw, "gender", domain.ParseGender); err != nil {
			return err
		}
	}
	if raw, ok := fields["role_id"]; ok && !isJSONNull(raw) {
		if out.RoleID, err = decodeIntField(raw, "role_id"); err != nil {
			return err
		}
	}
	if raw, ok := fields["is_active"]; ok && !isJSONNull(raw) {
		if out.IsActive, err = decodeBoolField(raw, "is_active"); err != nil {
			return err
		}
	}
	*r = out
	return nil
}

// UserResponse mirrors com.ptit.movie.dto.response.UserResponse.
// Deliberately never includes password_hash or provider_id.
type UserResponse struct {
	ID              int64          `json:"id"`
	Email           string         `json:"email"`
	Phone           *string        `json:"phone,omitempty"`
	FullName        string         `json:"full_name"`
	AvatarURL       *string        `json:"avatar_url,omitempty"`
	DateOfBirth     *string        `json:"date_of_birth,omitempty"`
	Gender          *domain.Gender `json:"gender,omitempty"`
	RoleID          *int           `json:"role_id,omitempty"`
	IsActive        *bool          `json:"is_active,omitempty"`
	EmailVerifiedAt *string        `json:"email_verified_at,omitempty"`
	LastLoginAt     *string        `json:"last_login_at,omitempty"`
	CreatedAt       *string        `json:"created_at,omitempty"`
	UpdatedAt       *string        `json:"updated_at,omitempty"`
	Role            *string        `json:"role,omitempty"`
}

// --- Dashboard DTOs ---

// RevenuePoint mirrors AdminAnalyticsServiceImpl.getRevenue item map.
// Revenue omits `omitempty` so 0 always serializes.
type RevenuePoint struct {
	Date    string `json:"date"`
	Revenue int64  `json:"revenue"`
}

// TopMovieItem mirrors AdminAnalyticsServiceImpl.getTopMovies raw Java Map keys verbatim.
// Jackson SNAKE_CASE does not transform Map keys; admin-web reads both camelCase and snake_case.
type TopMovieItem struct {
	MovieID     int64  `json:"movieId"`
	Title       string `json:"title"`
	TicketCount int64  `json:"ticketCount"`
	Revenue     int64  `json:"revenue"`
}
