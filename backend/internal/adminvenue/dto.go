package adminvenue

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

const (
	maxWholeVNDTokenBytes = 64
	maxWholeVNDExponent   = 30
)

var localDateTimeLayouts = []string{
	"2006-01-02T15:04:05.999999999",
	"2006-01-02T15:04:05",
	"2006-01-02T15:04",
}

// LocalDateTime decodes naive ISO-8601 local date-time strings (no Z or UTC offset),
// matching Spring Jackson LocalDateTime deserialization and admin-web payloads.
type LocalDateTime struct {
	Time time.Time
}

// UnmarshalJSON parses only naive local ISO-8601 date-time JSON strings in time.Local.
func (l *LocalDateTime) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return errors.New("invalid local date-time: null")
	}
	var raw string
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return fmt.Errorf("invalid local date-time: %w", err)
	}
	if raw == "" || strings.ContainsAny(raw, "Zz ") {
		return fmt.Errorf("invalid local date-time: %q", raw)
	}
	if tIdx := strings.IndexByte(raw, 'T'); tIdx >= 0 {
		timePart := raw[tIdx+1:]
		if strings.ContainsAny(timePart, "+-") {
			return fmt.Errorf("local date-time must not include timezone offset: %q", raw)
		}
	} else {
		return fmt.Errorf("invalid local date-time: %q", raw)
	}

	for _, layout := range localDateTimeLayouts {
		parsed, err := time.ParseInLocation(layout, raw, time.Local)
		if err == nil {
			l.Time = parsed
			return nil
		}
	}
	return fmt.Errorf("invalid local date-time: %q", raw)
}

// WholeVND decodes JSON whole-VND numeric tokens (integer or exact .0 decimal) without float64.
type WholeVND int64

// UnmarshalJSON rejects quoted strings, booleans, fractional values, and int64 overflow.
func (w *WholeVND) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return errors.New("invalid whole VND number: null")
	}
	if len(trimmed) > maxWholeVNDTokenBytes {
		return errors.New("whole VND number exceeds maximum token length")
	}
	if trimmed[0] == '"' {
		return errors.New("whole VND number must be a JSON number, not string")
	}
	token := string(trimmed)
	if token == "true" || token == "false" || token[0] == '{' || token[0] == '[' {
		return fmt.Errorf("invalid whole VND number: %q", token)
	}
	if val, err := strconv.ParseInt(token, 10, 64); err == nil {
		*w = WholeVND(val)
		return nil
	}
	// Guard scientific notation exponents before big.Rat.SetString to avoid excessive allocation.
	if eIdx := strings.IndexAny(token, "eE"); eIdx >= 0 {
		exp, err := strconv.Atoi(token[eIdx+1:])
		if err != nil || exp > maxWholeVNDExponent || exp < -maxWholeVNDExponent {
			return fmt.Errorf("whole VND number out of range: %q", token)
		}
	}
	rat, ok := new(big.Rat).SetString(token)
	if !ok {
		return fmt.Errorf("invalid whole VND number: %q", token)
	}
	if !rat.IsInt() {
		return fmt.Errorf("whole VND number must not have a fractional part: %q", token)
	}
	num := rat.Num()
	if !num.IsInt64() {
		return fmt.Errorf("whole VND number overflows int64: %q", token)
	}
	*w = WholeVND(num.Int64())
	return nil
}

// CinemaRequest mirrors com.ptit.movie.dto.request.CinemaRequest (all fields optional; no Bean Validation).
type CinemaRequest struct {
	Name        *string  `json:"name"`
	Address     *string  `json:"address"`
	City        *string  `json:"city"`
	Phone       *string  `json:"phone"`
	ParkingInfo *string  `json:"parking_info"`
	Latitude    *float64 `json:"latitude"`
	Longitude   *float64 `json:"longitude"`
	IsActive    *bool    `json:"is_active"`
}

// RoomRequest mirrors com.ptit.movie.dto.request.RoomRequest (all 5 fields required).
type RoomRequest struct {
	CinemaID *int64 `json:"cinema_id"`
	Name     string `json:"name"`
	RoomType string `json:"room_type"`
	Capacity *int   `json:"capacity"`
	IsActive *bool  `json:"is_active"`
}

// Validate enforces RoomRequest Bean Validation rules in deterministic order.
func (r *RoomRequest) Validate() error {
	var errs []string
	if r.CinemaID == nil {
		errs = append(errs, "cinema_id: cinemaId is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		errs = append(errs, "name: name is required")
	}
	if strings.TrimSpace(r.RoomType) == "" {
		errs = append(errs, "room_type: roomType is required")
	}
	if r.Capacity == nil {
		errs = append(errs, "capacity: capacity is required")
	} else if *r.Capacity <= 0 {
		errs = append(errs, "capacity: capacity must be greater than 0")
	}
	if r.IsActive == nil {
		errs = append(errs, "is_active: isActive is required")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// RoomResponse mirrors com.ptit.movie.dto.response.RoomResponse.
// Capacity intentionally omits `omitempty` so 0 is preserved if present.
type RoomResponse struct {
	ID       int64  `json:"id"`
	CinemaID *int64 `json:"cinema_id,omitempty"`
	Name     string `json:"name"`
	RoomType string `json:"room_type"`
	Capacity int    `json:"capacity"`
	IsActive *bool  `json:"is_active,omitempty"`
}

// SeatRequest mirrors com.ptit.movie.dto.request.SeatRequest (all fields optional; no Bean Validation).
type SeatRequest struct {
	RoomID     *int64  `json:"room_id"`
	Row        *string `json:"row"`
	SeatNumber *int    `json:"seat_number"`
	SeatType   *string `json:"seat_type"`
	IsActive   *bool   `json:"is_active"`
}

// SeatResponse mirrors com.ptit.movie.dto.response.SeatResponse.
// SeatNumber intentionally omits `omitempty` so 0 is preserved if present.
type SeatResponse struct {
	ID         int64   `json:"id"`
	RoomID     *int64  `json:"room_id,omitempty"`
	Row        string  `json:"row"`
	SeatNumber int     `json:"seat_number"`
	SeatType   *string `json:"seat_type,omitempty"`
	IsActive   *bool   `json:"is_active,omitempty"`
}

// SeatTypeResponse mirrors com.ptit.movie.dto.response.SeatTypeResponse.
// ExtraPrice intentionally omits `omitempty` so 0 always serializes.
type SeatTypeResponse struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	ExtraPrice int64  `json:"extra_price"`
}

// ShowtimeCreateRequest mirrors com.ptit.movie.dto.request.ShowtimeCreateRequest.
type ShowtimeCreateRequest struct {
	MovieID   *int64         `json:"movie_id"`
	RoomID    *int64         `json:"room_id"`
	StartTime *LocalDateTime `json:"start_time"`
	BasePrice *WholeVND      `json:"base_price"`
}

// Validate enforces ShowtimeCreateRequest Bean Validation rules (0 base_price is allowed).
func (r *ShowtimeCreateRequest) Validate() error {
	var errs []string
	if r.MovieID == nil {
		errs = append(errs, "movie_id: movieId is required")
	}
	if r.RoomID == nil {
		errs = append(errs, "room_id: roomId is required")
	}
	if r.StartTime == nil {
		errs = append(errs, "start_time: startTime is required")
	}
	if r.BasePrice == nil {
		errs = append(errs, "base_price: basePrice is required")
	} else if *r.BasePrice < 0 {
		errs = append(errs, "base_price: basePrice must be greater than or equal to 0")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// ShowtimeRequest mirrors com.ptit.movie.dto.request.ShowtimeRequest.
// EndTime is decoded for format compatibility and intentionally ignored on save.
type ShowtimeRequest struct {
	MovieID   *int64                 `json:"movie_id"`
	RoomID    *int64                 `json:"room_id"`
	StartTime *LocalDateTime         `json:"start_time"`
	EndTime   *LocalDateTime         `json:"end_time"`
	BasePrice *WholeVND              `json:"base_price"`
	Status    *domain.ShowtimeStatus `json:"status"`
}

// UnmarshalJSON strictly rejects non-object JSON, invalid status enums, and malformed field types
// while tolerating unknown fields (matching Jackson FAIL_ON_UNKNOWN_PROPERTIES=false).
func (r *ShowtimeRequest) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return errors.New("request body must be a JSON object")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &fields); err != nil {
		return fmt.Errorf("request body must be a JSON object: %w", err)
	}
	if fields == nil {
		return errors.New("request body must be a JSON object")
	}

	var out ShowtimeRequest
	if raw, ok := fields["movie_id"]; ok && !isJSONNull(raw) {
		var v int64
		if err := json.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("movie_id: %w", err)
		}
		out.MovieID = &v
	}
	if raw, ok := fields["room_id"]; ok && !isJSONNull(raw) {
		var v int64
		if err := json.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("room_id: %w", err)
		}
		out.RoomID = &v
	}
	if raw, ok := fields["start_time"]; ok && !isJSONNull(raw) {
		var v LocalDateTime
		if err := json.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("start_time: %w", err)
		}
		out.StartTime = &v
	}
	if raw, ok := fields["end_time"]; ok && !isJSONNull(raw) {
		var v LocalDateTime
		if err := json.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("end_time: %w", err)
		}
		out.EndTime = &v
	}
	if raw, ok := fields["base_price"]; ok && !isJSONNull(raw) {
		var v WholeVND
		if err := json.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("base_price: %w", err)
		}
		out.BasePrice = &v
	}
	if raw, ok := fields["status"]; ok && !isJSONNull(raw) {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return fmt.Errorf("status: %w", err)
		}
		parsed, err := domain.ParseShowtimeStatus(s)
		if err != nil {
			return fmt.Errorf("status: %w", err)
		}
		out.Status = &parsed
	}

	*r = out
	return nil
}

// Validate enforces ShowtimeRequest Bean Validation rules (@PositiveOrZero on basePrice).
func (r *ShowtimeRequest) Validate() error {
	if r.BasePrice != nil && *r.BasePrice < 0 {
		return &httpx.ValidationError{
			Errors: []string{"base_price: basePrice must be greater than or equal to 0"},
		}
	}
	return nil
}

func isJSONNull(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}
