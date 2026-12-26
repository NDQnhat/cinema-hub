package payment

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

func TestResponseDTOsSnakeCaseNonNullAndZeroPreservation(t *testing.T) {
	p := PaymentResponse{
		ID:       10,
		Provider: domain.PaymentProviderSePay,
		Amount:   0,
	}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal PaymentResponse: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, ok := m["amount"]; !ok || m["amount"].(float64) != 0 {
		t.Fatalf("expected amount=0 preserved, got %s", raw)
	}
	for _, omitted := range []string{"booking_id", "booking_code", "user_full_name", "user_email", "transaction_code", "status", "paid_at", "raw_response", "created_at"} {
		if _, exists := m[omitted]; exists {
			t.Errorf("expected nil field %q omitted, got %s", omitted, raw)
		}
	}

	// LoyaltyConfigResponse emits multipliers as unquoted JSON numbers.
	cfg := LoyaltyConfigResponse{
		ID:                 1,
		VNDPerPoint:        10000,
		PointRedeemVND:     1000,
		MaxRedeemPercent:   50,
		SilverMinPoints:    100,
		SilverMinSpend:     0,
		SilverMinTickets:   5,
		SilverMultiplier:   json.Number("1.10"),
		GoldMinPoints:      500,
		GoldMinSpend:       1000000,
		GoldMinTickets:     20,
		GoldMultiplier:     json.Number("1.25"),
		PlatinumMinPoints:  1000,
		PlatinumMinSpend:   3000000,
		PlatinumMinTickets: 50,
		PlatinumMultiplier: json.Number("1.50"),
	}
	cfgRaw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshal LoyaltyConfigResponse: %v", err)
	}
	if !strings.Contains(string(cfgRaw), `"silver_multiplier":1.10`) || strings.Contains(string(cfgRaw), `"1.10"`) {
		t.Fatalf("expected unquoted numeric multiplier, got %s", cfgRaw)
	}
	if !strings.Contains(string(cfgRaw), `"silver_min_spend":0`) {
		t.Fatalf("expected zero silver_min_spend preserved, got %s", cfgRaw)
	}

	// LoyaltyProfileResponse preserves zero progress/remaining and omits next_tier for PLATINUM.
	prof := LoyaltyProfileResponse{
		UserID:                  5,
		CurrentPoints:           0,
		TotalEarned:             1200,
		TotalSpend:              0,
		TotalTickets:            0,
		Tier:                    domain.LoyaltyTierPlatinum,
		TierMultiplier:          json.Number("1.50"),
		NextTier:                nil,
		NextTierProgressPercent: 100,
		PointsToNextTier:        0,
		SpendToNextTier:         0,
		TicketsToNextTier:       0,
		Config:                  cfg,
	}
	profRaw, err := json.Marshal(prof)
	if err != nil {
		t.Fatalf("marshal LoyaltyProfileResponse: %v", err)
	}
	var pm map[string]any
	if err := json.Unmarshal(profRaw, &pm); err != nil {
		t.Fatalf("unmarshal profile: %v", err)
	}
	if _, exists := pm["next_tier"]; exists {
		t.Fatalf("expected next_tier omitted for PLATINUM, got %s", profRaw)
	}
	for _, kept := range []string{"current_points", "total_spend", "total_tickets", "points_to_next_tier", "spend_to_next_tier", "tickets_to_next_tier"} {
		if _, ok := pm[kept]; !ok {
			t.Errorf("expected zero field %q preserved, got %s", kept, profRaw)
		}
	}

	// LoyaltyRedeemResponse preserves zero final_amount and remaining_points.
	red := LoyaltyRedeemResponse{BookingID: 9, PointsUsed: 10, PointsDiscount: 10000, FinalAmount: 0, RemainingPoints: 0}
	redRaw, err := json.Marshal(red)
	if err != nil {
		t.Fatalf("marshal LoyaltyRedeemResponse: %v", err)
	}
	if !strings.Contains(string(redRaw), `"final_amount":0`) || !strings.Contains(string(redRaw), `"remaining_points":0`) {
		t.Fatalf("expected zero fields preserved in redeem response, got %s", redRaw)
	}

	// PointLogResponse preserves zero change_amount.
	pl := PointLogResponse{ID: 1, ChangeAmount: 0}
	plRaw, err := json.Marshal(pl)
	if err != nil {
		t.Fatalf("marshal PointLogResponse: %v", err)
	}
	if !strings.Contains(string(plRaw), `"change_amount":0`) {
		t.Fatalf("expected change_amount=0 preserved, got %s", plRaw)
	}

	// CreateSePayQrResponse preserves amount=0 and empty strings.
	qr := CreateSePayQrResponse{QrURL: "", OrderCode: "BK1", Amount: 0, TransferContent: "MOVBK1"}
	qrRaw, err := json.Marshal(qr)
	if err != nil {
		t.Fatalf("marshal CreateSePayQrResponse: %v", err)
	}
	if !strings.Contains(string(qrRaw), `"amount":0`) || !strings.Contains(string(qrRaw), `"qr_url":""`) {
		t.Fatalf("expected amount=0 and qr_url=\"\" preserved, got %s", qrRaw)
	}
}

func TestDecodeOptionalJSONAndUseNumber(t *testing.T) {
	for _, tc := range []struct {
		name    string
		body    string
		nilBody bool
		wantErr bool
		wantVal *string
	}{
		{"nil body", "", true, false, nil},
		{"empty body", "", false, false, nil},
		{"whitespace body", "   \n\t ", false, false, nil},
		{"empty object", "{}", false, false, nil},
		{"null object", "null", false, false, nil},
		{"null admin_note", `{"admin_note": null}`, false, false, nil},
		{"valid note", `{"admin_note": "ok"}`, false, false, strPtr("ok")},
		{"malformed json", `{"admin_note":`, false, true, nil},
		{"trailing token", `{} {}`, false, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var req *http.Request
			if tc.nilBody {
				req = httptest.NewRequest(http.MethodPost, "/", nil)
				req.Body = nil
			} else {
				req = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			}
			rec := httptest.NewRecorder()
			var dst RefundReviewRequest
			err := DecodeOptionalJSON(rec, req, &dst)
			if tc.wantErr {
				var bre *httpx.BadRequestBodyError
				if !errors.As(err, &bre) {
					t.Fatalf("expected BadRequestBodyError, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if (dst.AdminNote == nil) != (tc.wantVal == nil) || (dst.AdminNote != nil && *dst.AdminNote != *tc.wantVal) {
				t.Fatalf("admin_note = %v, want %v", dst.AdminNote, tc.wantVal)
			}
		})
	}

	// DecodeJSONUseNumber preserves large integer digits verbatim.
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"data":{"orderCode":123456789012345,"amount":250000}}`))
	var payload map[string]any
	if err := DecodeJSONUseNumber(httptest.NewRecorder(), req, &payload); err != nil {
		t.Fatalf("DecodeJSONUseNumber error: %v", err)
	}
	data := payload["data"].(map[string]any)
	num, ok := data["orderCode"].(json.Number)
	if !ok || num.String() != "123456789012345" {
		t.Fatalf("expected exact json.Number(123456789012345), got %T %v", data["orderCode"], data["orderCode"])
	}

	// Trailing JSON token rejected by DecodeJSONUseNumber.
	badReq := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"a":1} 2`))
	var bad map[string]any
	if err := DecodeJSONUseNumber(httptest.NewRecorder(), badReq, &bad); err == nil {
		t.Fatal("expected trailing JSON error")
	}
}

func TestParsePaidAtAndNumericHelpers(t *testing.T) {
	// RFC3339
	t1, err := ParsePaidAt("2026-12-26T10:15:30Z")
	if err != nil || t1 == nil || t1.UTC().Format(time.RFC3339) != "2026-12-26T10:15:30Z" {
		t.Fatalf("ParsePaidAt RFC3339 failed: %v %v", t1, err)
	}
	// Naive local ISO string sent by admin-web
	t2, err := ParsePaidAt("2026-12-26T10:15:30")
	if err != nil || t2 == nil || t2.Hour() != 10 || t2.Minute() != 15 || t2.Second() != 30 {
		t.Fatalf("ParsePaidAt local ISO failed: %v %v", t2, err)
	}
	// Blank returns nil
	if t3, err := ParsePaidAt("   "); err != nil || t3 != nil {
		t.Fatalf("ParsePaidAt blank failed: %v %v", t3, err)
	}
	if _, err := ParsePaidAt("not-a-date"); err == nil {
		t.Fatal("expected error for invalid date")
	}

	// Whole VND parsing
	if v, err := ParseWholeVNDNumber(json.Number("100000.00")); err != nil || v != 100000 {
		t.Fatalf("ParseWholeVNDNumber(100000.00) = %d %v", v, err)
	}
	if _, err := ParseWholeVNDNumber(json.Number("100000.5")); err == nil {
		t.Fatal("expected error for fractional VND")
	}
	if _, err := ParseWholeVNDString("1e99999999"); err == nil {
		t.Fatal("expected error for huge exponent")
	}

	// Multiplier bps parsing
	if bps, err := ParseMultiplierBps(json.Number("1.25")); err != nil || bps != 125 {
		t.Fatalf("ParseMultiplierBps(1.25) = %d %v", bps, err)
	}
	for _, bad := range []string{"0.99", "100.00", "1.234", "abc", "1e99"} {
		if _, err := ParseMultiplierBps(json.Number(bad)); err == nil {
			t.Errorf("expected error for multiplier %q", bad)
		}
	}

	// Vietnamese currency formatting including multi-byte 'đ' and negative/zero boundaries.
	for _, tc := range []struct {
		amount int64
		want   string
	}{
		{0, "0đ"},
		{999, "999đ"},
		{1000, "1,000đ"},
		{150000, "150,000đ"},
		{12345678, "12,345,678đ"},
		{-5000, "-5,000đ"},
	} {
		if got := formatVNDWithCommas(tc.amount); got != tc.want {
			t.Errorf("formatVNDWithCommas(%d) = %q, want %q", tc.amount, got, tc.want)
		}
	}
}

func TestRequestValidators(t *testing.T) {
	// PaymentRequest errors
	if _, _, err := (&PaymentRequest{}).Validate(); err == nil {
		t.Fatal("expected validation error for empty PaymentRequest")
	} else {
		var ve *httpx.ValidationError
		if !errors.As(err, &ve) || !strings.Contains(strings.Join(ve.Errors, "|"), "bookingId is required") ||
			!strings.Contains(strings.Join(ve.Errors, "|"), "transactionCode is required") {
			t.Fatalf("unexpected PaymentRequest validation errors: %v", err)
		}
	}
	bkID := int64(5)
	negAmt := json.Number("-10")
	badDate := "nope"
	if _, _, err := (&PaymentRequest{BookingID: &bkID, TransactionCode: "TX1", Amount: &negAmt, PaidAt: &badDate}).Validate(); err == nil {
		t.Fatal("expected error for negative amount and bad paid_at")
	}
	posAmt := json.Number("120000.00")
	okDate := "2026-12-26T09:00:00"
	prov := domain.PaymentProviderCash
	st := domain.PaymentStatusPending
	amt, paidAt, err := (&PaymentRequest{BookingID: &bkID, Provider: &prov, TransactionCode: "TX1", Amount: &posAmt, Status: &st, PaidAt: &okDate}).Validate()
	if err != nil || amt == nil || *amt != 120000 || paidAt == nil {
		t.Fatalf("valid PaymentRequest failed: amt=%v paidAt=%v err=%v", amt, paidAt, err)
	}

	// PaymentRequest.ValidatePartial allows omitted booking_id and transaction_code while still validating optional fields.
	if amt, paidAt, err := (&PaymentRequest{}).ValidatePartial(); err != nil || amt != nil || paidAt != nil {
		t.Fatalf("empty ValidatePartial should pass, got amt=%v paidAt=%v err=%v", amt, paidAt, err)
	}
	if amt, paidAt, err := (&PaymentRequest{Provider: &prov, Amount: &posAmt, Status: &st, PaidAt: &okDate}).ValidatePartial(); err != nil || amt == nil || *amt != 120000 || paidAt == nil {
		t.Fatalf("valid partial PaymentRequest failed: amt=%v paidAt=%v err=%v", amt, paidAt, err)
	}
	badProv := domain.PaymentProvider("BAD")
	if _, _, err := (&PaymentRequest{Provider: &badProv, Amount: &negAmt, PaidAt: &badDate}).ValidatePartial(); err == nil {
		t.Fatal("expected ValidatePartial error for invalid optional fields")
	}

	// RefundReviewRequest > 1000 runes
	longNote := strings.Repeat("ă", 1001)
	if err := (&RefundReviewRequest{AdminNote: &longNote}).Validate(); err == nil {
		t.Fatal("expected max 1000 rune error")
	}
	exactNote := strings.Repeat("ă", 1000)
	if err := (&RefundReviewRequest{AdminNote: &exactNote}).Validate(); err != nil {
		t.Fatalf("expected 1000 runes valid, got %v", err)
	}

	// LoyaltyRedeemRequest
	zero := 0
	if err := (&LoyaltyRedeemRequest{}).Validate(); err == nil {
		t.Fatal("expected nil points error")
	}
	if err := (&LoyaltyRedeemRequest{Points: &zero}).Validate(); err == nil {
		t.Fatal("expected zero points error")
	}

	// LoyaltyConfigRequest: missing all 15 fields vs valid
	if _, err := (&LoyaltyConfigRequest{}).Validate(); err == nil {
		t.Fatal("expected error for empty LoyaltyConfigRequest")
	} else {
		var ve *httpx.ValidationError
		if !errors.As(err, &ve) || len(ve.Errors) != 15 {
			t.Fatalf("expected 15 missing-field errors, got %d: %v", len(ve.Errors), err)
		}
	}
	validCfg := sampleValidLoyaltyConfigRequest()
	parsed, err := validCfg.Validate()
	if err != nil || parsed.SilverMultBps != 110 || parsed.GoldMultBps != 125 || parsed.PlatinumMultBps != 150 {
		t.Fatalf("valid LoyaltyConfigRequest failed: %+v err=%v", parsed, err)
	}

	// AdminPointAdjustRequest: 247 runes valid (fits "[Admin] " + 247 == 255), 248 runes rejected.
	if err := (&AdminPointAdjustRequest{}).Validate(); err == nil {
		t.Fatal("expected validation error for empty AdminPointAdjustRequest")
	}
	delta := 10
	exactReason := strings.Repeat("ă", 247)
	if err := (&AdminPointAdjustRequest{Delta: &delta, Reason: "  " + exactReason + "  "}).Validate(); err != nil {
		t.Fatalf("expected trimmed 247-rune reason valid, got %v", err)
	}
	longReason := strings.Repeat("ă", 248)
	if err := (&AdminPointAdjustRequest{Delta: &delta, Reason: longReason}).Validate(); err == nil {
		t.Fatal("expected max 247 rune reason error")
	} else {
		var ve *httpx.ValidationError
		if !errors.As(err, &ve) || !strings.Contains(strings.Join(ve.Errors, "|"), "247") {
			t.Fatalf("expected 247-char ValidationError, got %v", err)
		}
	}
}

func sampleValidLoyaltyConfigRequest() LoyaltyConfigRequest {
	n := func(s string) *json.Number { v := json.Number(s); return &v }
	i := func(v int) *int { return &v }
	return LoyaltyConfigRequest{
		VNDPerPoint:        n("10000"),
		PointRedeemVND:     n("1000"),
		MaxRedeemPercent:   i(50),
		SilverMinPoints:    i(100),
		SilverMinSpend:     n("0"),
		SilverMinTickets:   i(5),
		SilverMultiplier:   n("1.10"),
		GoldMinPoints:      i(500),
		GoldMinSpend:       n("1000000"),
		GoldMinTickets:     i(20),
		GoldMultiplier:     n("1.25"),
		PlatinumMinPoints:  i(1000),
		PlatinumMinSpend:   n("3000000"),
		PlatinumMinTickets: i(50),
		PlatinumMultiplier: n("1.50"),
	}
}
