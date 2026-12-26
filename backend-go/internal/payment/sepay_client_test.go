package payment

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cinema-hub-backend-go/internal/config"
)

func TestSePayClientNormalizeAndGenerateQrURL(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))

	if got := NormalizeConfigValue(`  "970422"  `); got != "970422" {
		t.Fatalf("NormalizeConfigValue double quotes = %q", got)
	}
	if got := NormalizeConfigValue(` '0123456789' `); got != "0123456789" {
		t.Fatalf("NormalizeConfigValue single quotes = %q", got)
	}

	// Configured SePay VietQR URL (strips one outer quote pair).
	c := NewSePayClient(&config.Config{
		SepayBankCode:  `"MBBank"`,
		SepayAccountNo: `'0123456789'`,
	}, silent)
	got, err := c.GenerateQrURL("BK001", 120000)
	if err != nil {
		t.Fatalf("GenerateQrURL error: %v", err)
	}
	if !strings.HasPrefix(got, "https://qr.sepay.vn/img?") ||
		!strings.Contains(got, "bank=MBBank") ||
		!strings.Contains(got, "acc=0123456789") ||
		!strings.Contains(got, "template=qr_only") ||
		!strings.Contains(got, "amount=120000") ||
		!strings.Contains(got, "des=MOVBK001") {
		t.Fatalf("unexpected SePay QR URL: %s", got)
	}

	// Invalid non-alphanumeric account number -> 400 BusinessException.
	bad := NewSePayClient(&config.Config{
		SepayBankCode:  "MB",
		SepayAccountNo: "123-456!",
	}, silent)
	if _, err := bad.GenerateQrURL("BK001", 120000); err == nil || !strings.Contains(err.Error(), "account number is invalid") {
		t.Fatalf("expected invalid account error, got %v", err)
	}

	// Unconfigured bankCode/accountNo -> qrserver.com fallback.
	fallback := NewSePayClient(&config.Config{}, silent)
	fbURL, err := fallback.GenerateQrURL("BK002", 90000)
	if err != nil {
		t.Fatalf("fallback GenerateQrURL error: %v", err)
	}
	if !strings.HasPrefix(fbURL, "https://api.qrserver.com/v1/create-qr-code/?") || !strings.Contains(fbURL, "MOVBK002%2090000VND") {
		t.Fatalf("unexpected fallback QR URL: %s", fbURL)
	}
}

func TestSePayClientFindMatchingTransactionAliasesAndFailSafe(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))

	var gotAuth string
	responseBody := `{
		"data": [
			{"id": "10", "content": "chuyen tien movbk123", "transferAmount": "50000", "status": "completed"},
			{"id": 11, "description": "MOVBK123", "amount_in": 150000, "status": "failed"},
			{"id": 12, "memo": "Transfer for movbk123 thanks", "amount": "150000.00", "transactionDate": "2026-12-26 10:00:00", "status": ""}
		]
	}`
	statusCode := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(statusCode)
		_, _ = io.WriteString(w, responseBody)
	}))
	defer srv.Close()

	c := NewSePayClient(&config.Config{
		SepayAPIURL: srv.URL,
		SepayAPIKey: "sepay-token-123",
	}, silent)

	// Skips underpaid (id=10) and failed status (id=11), matches id=12 (case-insensitive literal substring, empty status accepted).
	tx := c.FindMatchingTransaction(context.Background(), "BK123", 100000)
	if gotAuth != "Bearer sepay-token-123" {
		t.Fatalf("Authorization header = %q", gotAuth)
	}
	if tx == nil || tx.ID == nil || *tx.ID != 12 || tx.Amount == nil || *tx.Amount != 150000 || tx.TransactionDate != "2026-12-26 10:00:00" {
		t.Fatalf("unexpected matched tx: %+v", tx)
	}

	// Literal substring matching escapes regex metacharacters (e.g. "BK.1" must NOT match "BKX1").
	responseBody = `{"transactions":[{"id":20,"transaction_content":"MOVBKX1","amount_in":200000,"status":"settled"}]}`
	if noMatch := c.FindMatchingTransaction(context.Background(), "BK.1", 100000); noMatch != nil {
		t.Fatalf("expected nil for regex-meta mismatch, got %+v", noMatch)
	}

	// Non-2xx and malformed JSON fail safe returning empty slice / nil.
	statusCode = http.StatusBadGateway
	if txs := c.FetchRecentTransactions(context.Background()); len(txs) != 0 {
		t.Fatalf("expected empty slice on 502, got %+v", txs)
	}
	statusCode = http.StatusOK
	responseBody = `{broken`
	if txs := c.FetchRecentTransactions(context.Background()); len(txs) != 0 {
		t.Fatalf("expected empty slice on malformed JSON, got %+v", txs)
	}

	// Missing API key returns empty slice without calling HTTP.
	unconf := NewSePayClient(&config.Config{}, silent)
	if txs := unconf.FetchRecentTransactions(context.Background()); len(txs) != 0 {
		t.Fatalf("expected empty slice when unconfigured, got %+v", txs)
	}
}
