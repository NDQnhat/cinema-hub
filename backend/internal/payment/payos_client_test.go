package payment

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/config"
)

func TestPayOSClientCreatePaymentLinkAndSignature(t *testing.T) {
	const (
		clientID    = "cid-test"
		apiKey      = "apikey-test"
		checksumKey = "checksum-test-secret"
	)
	fixedNow := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)

	var gotPath, gotClientID, gotAPIKey string
	var gotPayload map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotClientID = r.Header.Get("x-client-id")
		gotAPIKey = r.Header.Get("x-api-key")
		dec := json.NewDecoder(r.Body)
		dec.UseNumber()
		if err := dec.Decode(&gotPayload); err != nil {
			t.Errorf("decode request payload: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":"00","desc":"success","data":{"checkoutUrl":"https://pay.payos.vn/web/abc","orderCode":9990001,"paymentLinkId":"pl_1","status":"PENDING","qrCode":"qr_data"}}`)
	}))
	defer srv.Close()

	cfg := &config.Config{
		PayOSAPIURL:        srv.URL + "///", // trailing slashes must be trimmed
		PayOSClientID:      clientID,
		PayOSAPIKey:        apiKey,
		PayOSChecksumKey:   checksumKey,
		PayOSExpireMinutes: 10,
	}
	client := NewPayOSClient(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	client.now = func() time.Time { return fixedNow }

	// Description longer than 25 chars must be truncated to 25 runes before signing.
	longDesc := "123456789012345678901234567890"
	link, err := client.CreatePaymentLink(context.Background(), CreatePayOSLinkParams{
		OrderCode:   9990001,
		Amount:      150000,
		Description: longDesc,
		BuyerName:   "Nguyen Van A",
		BuyerEmail:  "a@example.com",
		BuyerPhone:  "0901234567",
		ReturnURL:   "http://localhost:5173/result?bookingId=9",
		CancelURL:   "http://localhost:5173/cancel?bookingId=9",
	})
	if err != nil {
		t.Fatalf("CreatePaymentLink failed: %v", err)
	}
	if gotPath != "/v2/payment-requests" || gotClientID != clientID || gotAPIKey != apiKey {
		t.Fatalf("unexpected request meta: path=%s cid=%s key=%s", gotPath, gotClientID, gotAPIKey)
	}
	wantDesc := longDesc[:25]
	if gotPayload["description"] != wantDesc {
		t.Fatalf("description = %v, want %q", gotPayload["description"], wantDesc)
	}
	wantSigData := "amount=150000&cancelUrl=http://localhost:5173/cancel?bookingId=9&description=" + wantDesc + "&orderCode=9990001&returnUrl=http://localhost:5173/result?bookingId=9"
	wantSig := hmacSHA256Hex(checksumKey, wantSigData)
	if gotPayload["signature"] != wantSig {
		t.Fatalf("signature mismatch: got %v, want %s", gotPayload["signature"], wantSig)
	}
	if gotPayload["expiredAt"].(json.Number).String() != "1798279800" {
		t.Fatalf("expiredAt = %v, want 1798279800", gotPayload["expiredAt"])
	}
	if link.CheckoutURL != "https://pay.payos.vn/web/abc" || link.OrderCode == nil || *link.OrderCode != 9990001 || link.PaymentLinkID != "pl_1" {
		t.Fatalf("unexpected link response: %+v", link)
	}
}

func TestPayOSClientValidationAndErrorPropagation(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))

	// Unconfigured client fails with 400 BusinessException.
	unconf := NewPayOSClient(&config.Config{}, silent)
	if _, err := unconf.CreatePaymentLink(context.Background(), CreatePayOSLinkParams{OrderCode: 1, Amount: 1000}); err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("expected unconfigured error, got %v", err)
	}
	if _, err := unconf.GetPaymentStatus(context.Background(), 1); err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("expected unconfigured error on status, got %v", err)
	}

	// Non-00 desc propagation + GetPaymentStatus default PENDING.
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			_, _ = io.WriteString(w, `{"code":"214","desc":"Duplicate orderCode"}`)
			return
		}
		if calls == 2 {
			_, _ = io.WriteString(w, `{"code":"00","data":{}}`)
			return
		}
		_, _ = io.WriteString(w, `{"code":"00","data":{"status":"PAID"}}`)
	}))
	defer srv.Close()

	client := NewPayOSClient(&config.Config{
		PayOSAPIURL:      srv.URL,
		PayOSClientID:    "c",
		PayOSAPIKey:      "k",
		PayOSChecksumKey: "s",
	}, silent)

	if _, err := client.CreatePaymentLink(context.Background(), CreatePayOSLinkParams{OrderCode: 1, Amount: 0}); err == nil || !strings.Contains(err.Error(), "greater than 0") {
		t.Fatalf("expected positive amount error, got %v", err)
	}
	if _, err := client.CreatePaymentLink(context.Background(), CreatePayOSLinkParams{OrderCode: 1, Amount: 1<<31 + 1}); err == nil || !strings.Contains(err.Error(), "whole VND") {
		t.Fatalf("expected whole VND cap error, got %v", err)
	}
	if _, err := client.CreatePaymentLink(context.Background(), CreatePayOSLinkParams{OrderCode: 1, Amount: 1000}); err == nil || err.Error() != "Duplicate orderCode" {
		t.Fatalf("expected upstream desc propagation, got %v", err)
	}
	if st, err := client.GetPaymentStatus(context.Background(), 1); err != nil || st != "PENDING" {
		t.Fatalf("expected default PENDING status, got %q err=%v", st, err)
	}
	if st, err := client.GetPaymentStatus(context.Background(), 1); err != nil || st != "PAID" {
		t.Fatalf("expected PAID status, got %q err=%v", st, err)
	}
}

func TestPayOSClientWebhookHMACWithUseNumberAndNoHTMLEscape(t *testing.T) {
	const secret = "payos-webhook-secret"
	client := NewPayOSClient(&config.Config{PayOSChecksumKey: secret}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	// Decode with UseNumber() to mirror handler behavior: large integer orderCode, nested map/array with &, <, >, null/undefined.
	raw := `{
		"orderCode": 1000000000012,
		"amount": 250000,
		"code": "00",
		"description": "A&B<C>",
		"nullable": null,
		"undef": "undefined",
		"nullStr": "null",
		"nested": {"x": "1<2&3>4", "arr": [1000000000099, "ok"]}
	}`
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	var data map[string]any
	if err := dec.Decode(&data); err != nil {
		t.Fatalf("decode data: %v", err)
	}

	// Official payOS convertObjToQueryStr: sorted keys; null, "null", "undefined" map to ""; NO HTML escaping.
	expectedCanonical := `amount=250000&code=00&description=A&B<C>&nested={"arr":[1000000000099,"ok"],"x":"1<2&3>4"}&nullStr=&nullable=&orderCode=1000000000012&undef=`
	validSig := hmacSHA256Hex(secret, expectedCanonical)

	if !client.IsValidWebhookSignature(data, validSig) {
		t.Fatal("expected valid HMAC-SHA256 signature to pass")
	}
	// Uppercase hex with whitespace should normalize and pass.
	if !client.IsValidWebhookSignature(data, "  "+strings.ToUpper(validSig)+"  ") {
		t.Fatal("expected trimmed uppercase valid signature to pass")
	}
	// Tampered signature rejected.
	if client.IsValidWebhookSignature(data, strings.Repeat("0", 64)) {
		t.Fatal("expected tampered signature to fail")
	}
	// Blank signature or secret rejected fail-closed.
	if client.IsValidWebhookSignature(data, "") {
		t.Fatal("expected blank signature to fail")
	}
	noSecret := NewPayOSClient(&config.Config{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if noSecret.IsValidWebhookSignature(data, validSig) {
		t.Fatal("expected blank checksum key to fail closed")
	}

	// ExtractOrderCode supports json.Number and numeric string, rejects invalid.
	if oc, err := client.ExtractOrderCode(data); err != nil || oc != 1000000000012 {
		t.Fatalf("ExtractOrderCode = %d err=%v", oc, err)
	}
	if oc, err := client.ExtractOrderCode(map[string]any{"orderCode": "42"}); err != nil || oc != 42 {
		t.Fatalf("ExtractOrderCode string = %d err=%v", oc, err)
	}
	if _, err := client.ExtractOrderCode(map[string]any{"orderCode": "abc"}); err == nil {
		t.Fatal("expected error for invalid orderCode")
	}
}
