package adminvenue

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

func TestLocalDateTimeUnmarshalJSON(t *testing.T) {
	valid := []struct {
		raw  string
		want time.Time
	}{
		{`"2026-06-20T19:30"`, time.Date(2026, 6, 20, 19, 30, 0, 0, time.Local)},
		{`"2026-06-20T19:30:45"`, time.Date(2026, 6, 20, 19, 30, 45, 0, time.Local)},
		{`"2026-06-20T19:30:45.123456"`, time.Date(2026, 6, 20, 19, 30, 45, 123456000, time.Local)},
	}
	for _, tc := range valid {
		var ldt LocalDateTime
		if err := json.Unmarshal([]byte(tc.raw), &ldt); err != nil {
			t.Fatalf("valid %s failed: %v", tc.raw, err)
		}
		if !ldt.Time.Equal(tc.want) {
			t.Errorf("valid %s = %v, want %v", tc.raw, ldt.Time, tc.want)
		}
	}

	invalid := []string{
		`""`,
		`null`,
		`12345`,
		`"2026-06-20"`,
		`"2026-06-20 19:30:00"`,
		`"2026-06-20T19:30:00Z"`,
		`"2026-06-20T19:30:00z"`,
		`"2026-06-20T19:30:00+07:00"`,
		`"2026-06-20T19:30:00-05:00"`,
		`"not-a-date"`,
	}
	for _, raw := range invalid {
		var ldt LocalDateTime
		if err := json.Unmarshal([]byte(raw), &ldt); err == nil {
			t.Errorf("expected error for invalid LocalDateTime %s", raw)
		}
	}
}

func TestWholeVNDUnmarshalJSON(t *testing.T) {
	valid := []struct {
		raw  string
		want WholeVND
	}{
		{`0`, 0},
		{`80000`, 80000},
		{`80000.0`, 80000},
		{`80000.00`, 80000},
		{`-1`, -1},
		{`9223372036854775807`, 9223372036854775807},
	}
	for _, tc := range valid {
		var w WholeVND
		if err := json.Unmarshal([]byte(tc.raw), &w); err != nil {
			t.Fatalf("valid %s failed: %v", tc.raw, err)
		}
		if w != tc.want {
			t.Errorf("valid %s = %d, want %d", tc.raw, w, tc.want)
		}
	}

	invalid := []string{
		`null`,
		`"80000"`,
		`true`,
		`false`,
		`{}`,
		`[]`,
		`80000.5`,
		`9223372036854775808`,
		`1e999999`,
		strings.Repeat("1", 70),
	}
	for _, raw := range invalid {
		var w WholeVND
		if err := json.Unmarshal([]byte(raw), &w); err == nil {
			t.Errorf("expected error for invalid WholeVND %s", raw)
		}
	}
}

func TestRoomRequestValidate(t *testing.T) {
	var empty RoomRequest
	err := empty.Validate()
	var valErr *httpx.ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError, got %T: %v", err, err)
	}
	if len(valErr.Errors) != 5 {
		t.Fatalf("expected 5 errors, got %v", valErr.Errors)
	}

	cid := int64(1)
	zero := 0
	inactive := false
	req := RoomRequest{
		CinemaID: &cid,
		Name:     "Hall 1",
		RoomType: "2D",
		Capacity: &zero,
		IsActive: &inactive,
	}
	err = req.Validate()
	if !errors.As(err, &valErr) || len(valErr.Errors) != 1 || valErr.Errors[0] != "capacity: capacity must be greater than 0" {
		t.Fatalf("unexpected capacity validation error: %v", err)
	}

	cap50 := 50
	req.Capacity = &cap50
	if err := req.Validate(); err != nil {
		t.Fatalf("expected is_active=false with capacity=50 to pass, got %v", err)
	}
}

func TestShowtimeCreateAndUpdateRequestValidation(t *testing.T) {
	var empty ShowtimeCreateRequest
	err := empty.Validate()
	var valErr *httpx.ValidationError
	if !errors.As(err, &valErr) || len(valErr.Errors) != 4 {
		t.Fatalf("expected 4 errors, got %v", err)
	}

	var createZero ShowtimeCreateRequest
	if err := json.Unmarshal([]byte(`{"movie_id":1,"room_id":2,"start_time":"2026-07-01T10:00:00","base_price":0}`), &createZero); err != nil {
		t.Fatalf("unmarshal createZero failed: %v", err)
	}
	if err := createZero.Validate(); err != nil {
		t.Fatalf("base_price=0 should be allowed, got %v", err)
	}

	var createNeg ShowtimeCreateRequest
	if err := json.Unmarshal([]byte(`{"movie_id":1,"room_id":2,"start_time":"2026-07-01T10:00:00","base_price":-1}`), &createNeg); err != nil {
		t.Fatalf("unmarshal createNeg failed: %v", err)
	}
	err = createNeg.Validate()
	if !errors.As(err, &valErr) || valErr.Errors[0] != "base_price: basePrice must be greater than or equal to 0" {
		t.Fatalf("unexpected negative create base_price error: %v", err)
	}

	var upd ShowtimeRequest
	if err := json.Unmarshal([]byte(`{"end_time":"2026-07-01T12:00:00","base_price":-5,"status":"CANCELLED","unknown_field":true}`), &upd); err != nil {
		t.Fatalf("unmarshal upd failed: %v", err)
	}
	if upd.EndTime == nil || upd.Status == nil || *upd.Status != domain.ShowtimeStatusCancelled {
		t.Fatalf("unexpected upd decoded fields: %+v", upd)
	}
	err = upd.Validate()
	if !errors.As(err, &valErr) || valErr.Errors[0] != "base_price: basePrice must be greater than or equal to 0" {
		t.Fatalf("unexpected negative update base_price error: %v", err)
	}

	for _, bad := range []string{
		`null`,
		`[]`,
		`{"status":"INVALID"}`,
		`{"end_time":"2026-07-01T12:00:00Z"}`,
		`{"base_price":12.5}`,
	} {
		var r ShowtimeRequest
		if err := json.Unmarshal([]byte(bad), &r); err == nil {
			t.Errorf("expected error unmarshaling %s", bad)
		}
	}
}

func TestResponseJSONPreservesZeroFalseAndEmptySlices(t *testing.T) {
	inactive := false
	room := RoomResponse{ID: 1, Name: "R1", RoomType: "2D", Capacity: 0, IsActive: &inactive}
	raw, _ := json.Marshal(room)
	s := string(raw)
	for _, want := range []string{`"capacity":0`, `"is_active":false`} {
		if !strings.Contains(s, want) {
			t.Errorf("RoomResponse JSON %s missing %s", s, want)
		}
	}
	if strings.Contains(s, `"cinema_id"`) {
		t.Errorf("RoomResponse JSON %s should omit nil cinema_id", s)
	}

	st := SeatTypeResponse{ID: 1, Name: "STANDARD", ExtraPrice: 0}
	raw, _ = json.Marshal(st)
	if !strings.Contains(string(raw), `"extra_price":0`) {
		t.Errorf("SeatTypeResponse JSON %s missing extra_price:0", string(raw))
	}

	seat := SeatResponse{ID: 2, Row: "A", SeatNumber: 0, IsActive: &inactive}
	raw, _ = json.Marshal(seat)
	if !strings.Contains(string(raw), `"seat_number":0`) || !strings.Contains(string(raw), `"is_active":false`) {
		t.Errorf("SeatResponse JSON %s missing zero/false", string(raw))
	}

	preview := domain.NewSoftDeletePreviewResponse("ROOM", nil, "R1", 1, 0, nil, nil)
	raw, _ = json.Marshal(preview)
	s = string(raw)
	for _, want := range []string{`"seat_count":0`, `"showtimes":[]`, `"tickets":[]`} {
		if !strings.Contains(s, want) {
			t.Errorf("SoftDeletePreviewResponse JSON %s missing %s", s, want)
		}
	}
}
