package booking

import (
	"encoding/json"
	"strings"
	"testing"

	"cinema-hub-backend-go/internal/domain"
)

func TestBookingResponseJSONContractNonNullAndZeroValues(t *testing.T) {
	isReadFalse := false
	checkedInFalse := false
	meta := `{"bookingId":1}`
	resp := BookingResponse{
		ID:             10,
		BookingCode:    "ABC123DEF456",
		SubtotalTicket: 0,
		FinalAmount:    0,
		Status:         domain.BookingStatusPending,
		ExpiresAt:      "2026-12-26T10:10:00",
		MovieTitle:     "N/A",
		SeatCodes:      "",
		TotalSeats:     0,
		Refundable:     false,
		Tickets: []TicketResponse{{
			ID:         1,
			TicketCode: "TCK_1",
			QRToken:    "tok",
			Status:     domain.TicketStatusValid,
			CheckedIn:  &checkedInFalse,
		}},
		Combos:         []BookingComboItemResponse{},
		PointsUsed:     0,
		PointsDiscount: 0,
	}
	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal BookingResponse: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("unmarshal map: %v", err)
	}
	// Meaningful zero/false/empty fields MUST be present.
	for _, key := range []string{
		"subtotal_ticket", "final_amount", "seat_codes", "total_seats",
		"refundable", "tickets", "combos", "points_used", "points_discount", "movie_title",
	} {
		if _, ok := m[key]; !ok {
			t.Errorf("missing required non-null key %q in %s", key, string(data))
		}
	}
	// Nullable nil fields MUST be omitted.
	for _, key := range []string{
		"subtotal_food", "discount_amount", "created_at", "movie_id", "movie_poster",
		"user_full_name", "user_email", "cinema_id", "cinema_name", "room_id", "room_name",
		"showtime_start_time", "refund_deadline",
	} {
		if _, ok := m[key]; ok {
			t.Errorf("expected nil key %q to be omitted in %s", key, string(data))
		}
	}
	tickets := m["tickets"].([]any)
	t0 := tickets[0].(map[string]any)
	if v, ok := t0["checked_in"]; !ok || v != false {
		t.Errorf("expected checked_in=false preserved, got %v (present=%v)", v, ok)
	}

	notif := NotificationResponse{
		ID:       5,
		Title:    "Hello",
		Message:  "World",
		Type:     domain.NotificationTypeBooking,
		Metadata: &meta,
		IsRead:   &isReadFalse,
	}
	ndata, err := json.Marshal(notif)
	if err != nil {
		t.Fatalf("marshal NotificationResponse: %v", err)
	}
	var nm map[string]any
	_ = json.Unmarshal(ndata, &nm)
	if nm["is_read"] != false {
		t.Errorf("expected is_read=false preserved, got %v", nm["is_read"])
	}
	if _, isStr := nm["metadata"].(string); !isStr {
		t.Errorf("expected metadata to remain JSON string, got %T (%v)", nm["metadata"], nm["metadata"])
	}

	uc, _ := json.Marshal(UnreadCountResponse{UnreadCount: 0})
	if string(uc) != `{"unread_count":0}` {
		t.Errorf("UnreadCountResponse = %s", string(uc))
	}
	ra, _ := json.Marshal(ReadAllResponse{UpdatedCount: 0})
	if string(ra) != `{"updated_count":0}` {
		t.Errorf("ReadAllResponse = %s", string(ra))
	}
}

func TestRequestDTOValidationAndUnmarshal(t *testing.T) {
	req := BookingRequest{}
	if err := req.Validate(); err == nil {
		t.Fatal("expected BookingRequest validation error for missing fields")
	}

	showtimeID := int64(1)
	seat1 := int64(10)
	req = BookingRequest{ShowtimeID: &showtimeID, SeatIDs: []*int64{&seat1, nil}}
	if err := req.Validate(); err != nil {
		t.Fatalf("expected DTO validate to defer nil element to service, got %v", err)
	}
	if vals := req.SeatIDValues(); vals[0] != 10 || vals[1] != 0 {
		t.Fatalf("unexpected SeatIDValues: %v", vals)
	}

	var statusReq BookingStatusUpdateRequest
	if err := json.Unmarshal([]byte(`{"status":null}`), &statusReq); err != nil {
		t.Fatalf("expected null status allowed for service check, got %v", err)
	}
	if err := json.Unmarshal([]byte(`{"status":"INVALID"}`), &statusReq); err == nil {
		t.Fatal("expected invalid BookingStatus enum rejected")
	}
	if err := json.Unmarshal([]byte(`{"status":"PAID"}`), &statusReq); err != nil || statusReq.Status == nil || *statusReq.Status != domain.BookingStatusPaid {
		t.Fatalf("expected PAID parsed, got %+v err=%v", statusReq, err)
	}

	refundBlank := RefundSubmitRequest{Reason: "   "}
	if err := refundBlank.Validate(); err == nil {
		t.Fatal("expected blank reason rejected")
	}
	refundLong := RefundSubmitRequest{Reason: strings.Repeat("ă", 1001)}
	if err := refundLong.Validate(); err == nil {
		t.Fatal("expected >1000 rune reason rejected")
	}
	refundOK := RefundSubmitRequest{Reason: strings.Repeat("ă", 1000)}
	if err := refundOK.Validate(); err != nil {
		t.Fatalf("expected exactly 1000 runes accepted, got %v", err)
	}
}
