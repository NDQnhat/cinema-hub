package adminops

import (
	"encoding/json"
	"strings"
	"testing"

	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

func TestLocalDateUnmarshalJSON(t *testing.T) {
	var valid LocalDate
	if err := json.Unmarshal([]byte(`"2026-12-26"`), &valid); err != nil {
		t.Fatalf("expected valid date, got %v", err)
	}
	if valid.String() != "2026-12-26" {
		t.Fatalf("got %q, want 2026-12-26", valid.String())
	}
	rawOut, err := json.Marshal(valid)
	if err != nil || string(rawOut) != `"2026-12-26"` {
		t.Fatalf("MarshalJSON = %s, err=%v", rawOut, err)
	}

	for _, bad := range []string{
		`""`,
		`null`,
		`12345`,
		`"2026-02-30"`,
		`"2026-12-26T10:00:00"`,
		`"26-12-2026"`,
	} {
		var d LocalDate
		if err := json.Unmarshal([]byte(bad), &d); err == nil {
			t.Errorf("expected error for LocalDate %s, got nil", bad)
		}
	}
}

func TestPriceConfigRequestDecodeAndValidate(t *testing.T) {
	var req PriceConfigRequest
	if err := json.Unmarshal([]byte(`{
		"day_type":"WEEKEND",
		"time_slot":"EVENING",
		"seat_type_id":2,
		"hall_type":"TWO_D",
		"surcharge_amount":0,
		"ignored_unknown_key":true
	}`), &req); err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if err := req.Validate(); err != nil {
		t.Fatalf("expected surcharge_amount=0 to validate, got %v", err)
	}

	// DB value "2D" must be rejected in JSON (enum names only, matching Jackson).
	for _, bad := range []string{
		`null`,
		`[]`,
		`{"hall_type":"2D"}`,
		`{"day_type":"MONDAY"}`,
		`{"time_slot":"LUNCH"}`,
		`{"surcharge_amount":"15000"}`,
		`{"surcharge_amount":15000.5}`,
	} {
		var r PriceConfigRequest
		if err := json.Unmarshal([]byte(bad), &r); err == nil {
			t.Errorf("expected decode error for %s, got nil", bad)
		}
	}

	var empty PriceConfigRequest
	err := empty.Validate()
	valErr, ok := err.(*httpx.ValidationError)
	if !ok {
		t.Fatalf("expected *httpx.ValidationError, got %T", err)
	}
	wantMsgs := []string{
		"day_type: dayType is required",
		"time_slot: timeSlot is required",
		"seat_type_id: seatTypeId is required",
		"hall_type: hallType is required",
		"surcharge_amount: surchargeAmount is required",
	}
	if strings.Join(valErr.Errors, "|") != strings.Join(wantMsgs, "|") {
		t.Fatalf("validation errors = %v, want %v", valErr.Errors, wantMsgs)
	}

	neg := req
	badAmt := negVal(-1)
	neg.SurchargeAmount = &badAmt
	if err := neg.Validate(); err == nil {
		t.Fatal("expected negative surcharge_amount error")
	} else if !strings.Contains(err.(*httpx.ValidationError).Errors[0], "surchargeAmount must be greater than or equal to 0") {
		t.Fatalf("unexpected msg: %v", err.(*httpx.ValidationError).Errors)
	}
}

func TestConcessionRequestDecodeAndValidate(t *testing.T) {
	// Exactly 200 Vietnamese runes (multi-byte) must pass.
	name200 := strings.Repeat("ắ", 200)
	img500 := "https://cdn.example.com/" + strings.Repeat("a", 500-len("https://cdn.example.com/"))
	raw, _ := json.Marshal(map[string]any{
		"name":      name200,
		"price":     0,
		"image_url": img500,
		"category":  "POPCORN",
		"stock":     0,
	})
	var req ConcessionRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if err := req.Validate(); err != nil {
		t.Fatalf("expected 200-rune VN name & 500-rune URL to pass, got %v", err)
	}

	tooLongName := strings.Repeat("ắ", 201)
	tooLongImg := strings.Repeat("x", 501)
	negPrice := negVal(-100)
	negStock := -1
	bad := ConcessionRequest{
		Name:     &tooLongName,
		Price:    &negPrice,
		ImageURL: &tooLongImg,
		Category: nil,
		Stock:    &negStock,
	}
	valErr := bad.Validate().(*httpx.ValidationError)
	want := []string{
		"name: Tên combo tối đa 200 ký tự",
		"price: Giá combo không được âm",
		"image_url: URL hình ảnh tối đa 500 ký tự",
		"category: Danh mục combo không được để trống",
		"stock: Số lượng tồn kho không được âm",
	}
	if strings.Join(valErr.Errors, "|") != strings.Join(want, "|") {
		t.Fatalf("errors = %v, want %v", valErr.Errors, want)
	}

	var stockReq ConcessionStockUpdateRequest
	if err := json.Unmarshal([]byte(`{"stock":-1}`), &stockReq); err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if err := stockReq.Validate(); err == nil || err.(*httpx.ValidationError).Errors[0] != "stock: Số lượng tồn kho không được âm" {
		t.Fatalf("unexpected stock validation err: %v", err)
	}
}

func TestPromotionAndUserRequestStrictDecoding(t *testing.T) {
	for _, bad := range []string{
		`null`,
		`{"discount_type":"BOGO"}`,
		`{"start_time":"2026-12-26T10:00:00Z"}`,
		`{"end_time":"2026-12-26T10:00:00+07:00"}`,
		`{"discount_value":10.5}`,
		`{"usage_limit":"10"}`,
	} {
		var p PromotionRequest
		if err := json.Unmarshal([]byte(bad), &p); err == nil {
			t.Errorf("PromotionRequest expected error for %s, got nil", bad)
		}
	}

	var okPromo PromotionRequest
	if err := json.Unmarshal([]byte(`{"code":"sale","discount_type":"PERCENT","discount_value":10,"start_time":"2026-12-26T00:00:00","end_time":"2026-12-31T23:59:59","extra":1}`), &okPromo); err != nil {
		t.Fatalf("PromotionRequest valid decode failed: %v", err)
	}

	for _, bad := range []string{
		`null`,
		`{"gender":"male"}`,
		`{"date_of_birth":"2026-02-30"}`,
		`{"role_id":"1"}`,
		`{"is_active":"true"}`,
	} {
		var u UserRequest
		if err := json.Unmarshal([]byte(bad), &u); err == nil {
			t.Errorf("UserRequest expected error for %s, got nil", bad)
		}
	}

	var okUser UserRequest
	if err := json.Unmarshal([]byte(`{"email":"a@b.com","gender":"FEMALE","date_of_birth":"1999-01-15","role_id":1,"ignored":"ok"}`), &okUser); err != nil {
		t.Fatalf("UserRequest valid decode failed: %v", err)
	}
}

func TestResponseSerializationPreservesZeroAndFalseAndOmitsNull(t *testing.T) {
	zero64 := int64(0)
	f := false
	priceJSON, err := json.Marshal(PriceConfigResponse{
		ID:              1,
		DayType:         domain.PriceDayTypeWeekday,
		TimeSlot:        domain.TimeSlotMorning,
		HallType:        domain.HallTypeTwoD,
		SurchargeAmount: &zero64,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(priceJSON), `"surcharge_amount":0`) || strings.Contains(string(priceJSON), `"seat_type_id"`) {
		t.Fatalf("unexpected PriceConfigResponse JSON: %s", priceJSON)
	}

	comboJSON, err := json.Marshal(ConcessionResponse{
		ID:       2,
		Name:     "Water",
		Price:    0,
		Category: domain.ConcessionCategoryDrink,
		IsActive: &f,
		Stock:    0,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"price":0`, `"is_active":false`, `"stock":0`} {
		if !strings.Contains(string(comboJSON), want) {
			t.Errorf("ConcessionResponse JSON missing %s: %s", want, comboJSON)
		}
	}
	if strings.Contains(string(comboJSON), `"description"`) || strings.Contains(string(comboJSON), `"image_url"`) {
		t.Errorf("ConcessionResponse JSON should omit nil fields: %s", comboJSON)
	}

	delJSON, _ := json.Marshal(DeleteComboResult{Deleted: false, Deactivated: true})
	if string(delJSON) != `{"deleted":false,"deactivated":true}` {
		t.Fatalf("DeleteComboResult JSON = %s", delJSON)
	}

	revJSON, _ := json.Marshal(RevenuePoint{Date: "2026-12-26", Revenue: 0})
	if string(revJSON) != `{"date":"2026-12-26","revenue":0}` {
		t.Fatalf("RevenuePoint JSON = %s", revJSON)
	}

	topJSON, _ := json.Marshal(TopMovieItem{MovieID: 0, Title: "Test", TicketCount: 0, Revenue: 0})
	if string(topJSON) != `{"movieId":0,"title":"Test","ticketCount":0,"revenue":0}` {
		t.Fatalf("TopMovieItem JSON = %s", topJSON)
	}

	userJSON, _ := json.Marshal(UserResponse{ID: 5, Email: "a@b.com", FullName: "A"})
	if strings.Contains(string(userJSON), "password_hash") || strings.Contains(string(userJSON), "provider_id") {
		t.Fatalf("UserResponse leaked sensitive fields: %s", userJSON)
	}
}

func TestDecodeInt32BoundsRejectOverflow(t *testing.T) {
	var combo ConcessionRequest
	if err := json.Unmarshal([]byte(`{"stock":2147483648}`), &combo); err == nil {
		t.Fatal("expected int32 overflow error on ConcessionRequest.stock")
	}
	var stock ConcessionStockUpdateRequest
	if err := json.Unmarshal([]byte(`{"delta":-2147483649}`), &stock); err == nil {
		t.Fatal("expected int32 underflow error on ConcessionStockUpdateRequest.delta")
	}
	var promo PromotionRequest
	if err := json.Unmarshal([]byte(`{"usage_limit":2147483648}`), &promo); err == nil {
		t.Fatal("expected int32 overflow error on PromotionRequest.usage_limit")
	}
	if err := json.Unmarshal([]byte(`{"used_count":2147483648}`), &promo); err == nil {
		t.Fatal("expected int32 overflow error on PromotionRequest.used_count")
	}
	if err := json.Unmarshal([]byte(`{"stock":2147483647}`), &combo); err != nil || combo.Stock == nil || *combo.Stock != 2147483647 {
		t.Fatalf("expected MaxInt32 stock accepted, got %v err=%v", combo.Stock, err)
	}
}
