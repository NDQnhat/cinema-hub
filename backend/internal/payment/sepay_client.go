package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
)

const (
	defaultSePayAPIURL   = "https://my.sepay.vn/userapi/transactions/list"
	defaultSePayBankCode = "970422"
	maxSePayRespBytes    = 5 << 20
)

var (
	sePayAlphanumericOnly = regexp.MustCompile(`^[A-Za-z0-9]+$`)
	sePaySuccessStatuses  = map[string]bool{
		"success":    true,
		"successful": true,
		"completed":  true,
		"complete":   true,
		"paid":       true,
		"settled":    true,
	}
)

// SePayClient builds VietQR URLs and polls SePay transactions with upstream alias compatibility.
// Connect timeout: 5s; overall HTTP timeout: 15s (matching SePayClient.java:46-52).
type SePayClient struct {
	apiURL      string
	apiKey      string
	bankCode    string
	accountNo   string
	accountName string
	httpClient  *http.Client
	log         *slog.Logger
}

// NewSePayClient constructs a SePayClient from application config.
func NewSePayClient(cfg *config.Config, log *slog.Logger) *SePayClient {
	if log == nil {
		log = slog.Default()
	}
	apiURL := defaultSePayAPIURL
	bankCode := defaultSePayBankCode
	var apiKey, accountNo, accountName string
	if cfg != nil {
		if strings.TrimSpace(cfg.SepayAPIURL) != "" {
			apiURL = strings.TrimSpace(cfg.SepayAPIURL)
		}
		if strings.TrimSpace(cfg.SepayBankCode) != "" {
			bankCode = cfg.SepayBankCode
		}
		apiKey = cfg.SepayAPIKey
		accountNo = cfg.SepayAccountNo
		accountName = cfg.SepayAccountName
	}
	return &SePayClient{
		apiURL:      apiURL,
		apiKey:      apiKey,
		bankCode:    bankCode,
		accountNo:   accountNo,
		accountName: accountName,
		httpClient:  newPaymentHTTPClient(),
		log:         log,
	}
}

// BuildTransferContent formats the SePay transfer memo token matching SePayClient.java:63-65.
func (c *SePayClient) BuildTransferContent(orderCode string) string {
	return "MOV" + orderCode
}

// NormalizeConfigValue trims whitespace and strips one matching outer pair of quotes.
func NormalizeConfigValue(value string) string {
	normalized := strings.TrimSpace(value)
	if len(normalized) >= 2 &&
		((normalized[0] == '"' && normalized[len(normalized)-1] == '"') ||
			(normalized[0] == '\'' && normalized[len(normalized)-1] == '\'')) {
		normalized = strings.TrimSpace(normalized[1 : len(normalized)-1])
	}
	return normalized
}

// GenerateQrURL returns qr.sepay.vn VietQR URL or falls back to qrserver.com when unconfigured.
func (c *SePayClient) GenerateQrURL(orderCode string, amount int64) (string, error) {
	bankCode := NormalizeConfigValue(c.bankCode)
	accountNo := NormalizeConfigValue(c.accountNo)
	transferContent := c.BuildTransferContent(orderCode)
	amountPlain := strconv.FormatInt(amount, 10)

	if bankCode == "" || accountNo == "" {
		q := url.Values{}
		q.Set("size", "300x300")
		q.Set("data", transferContent+" "+amountPlain+"VND")
		return "https://api.qrserver.com/v1/create-qr-code/?" + strings.ReplaceAll(q.Encode(), "+", "%20"), nil
	}

	if !sePayAlphanumericOnly.MatchString(accountNo) {
		return "", domain.NewBusinessException("SePay account number is invalid")
	}

	q := url.Values{}
	q.Set("bank", bankCode)
	q.Set("acc", accountNo)
	q.Set("template", "qr_only")
	q.Set("amount", amountPlain)
	q.Set("des", transferContent)
	return "https://qr.sepay.vn/img?" + strings.ReplaceAll(q.Encode(), "+", "%20"), nil
}

// FetchRecentTransactions fetches bank transactions from SePay, returning empty slice on error (fail-safe).
func (c *SePayClient) FetchRecentTransactions(ctx context.Context, notBefore ...time.Time) []SePayTransaction {
	if c == nil || strings.TrimSpace(c.apiURL) == "" || strings.TrimSpace(c.apiKey) == "" {
		if c != nil {
			c.log.Warn("SePay transaction fetch skipped because apiUrl/apiKey is not configured")
		}
		return []SePayTransaction{}
	}

	targetURL := c.apiURL
	if !strings.Contains(targetURL, "limit=") {
		sep := "?"
		if strings.Contains(targetURL, "?") {
			sep = "&"
		}
		targetURL = targetURL + sep + "limit=200"
	}
	if len(notBefore) > 0 && !notBefore[0].IsZero() && !strings.Contains(targetURL, "transaction_date_min=") {
		sep := "?"
		if strings.Contains(targetURL, "?") {
			sep = "&"
		}
		minDate := notBefore[0].In(database.AppLocation()).Add(-2 * time.Minute).Format("2006-01-02 15:04:05")
		targetURL = targetURL + sep + "transaction_date_min=" + url.QueryEscape(minDate)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		c.log.Warn("Cannot build SePay transaction request", "error", err)
		return []SePayTransaction{}
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.log.Warn("Cannot fetch SePay transactions", "error", err)
		return []SePayTransaction{}
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		c.log.Warn("SePay transaction fetch returned non-2xx", "status", resp.StatusCode)
		return []SePayTransaction{}
	}

	txs, err := decodeSePayTransactionList(resp.Body)
	if err != nil {
		c.log.Warn("Cannot decode SePay transaction response", "error", err)
		return []SePayTransaction{}
	}
	return txs
}

// FindMatchingTransaction returns the first transaction matching MOV{orderCode}.
func (c *SePayClient) FindMatchingTransaction(ctx context.Context, orderCode string, requiredAmount int64, notBefore ...time.Time) *SePayTransaction {
	matches := c.FindMatchingTransactions(ctx, orderCode, requiredAmount, notBefore...)
	if len(matches) == 0 {
		return nil
	}
	cp := matches[0]
	return &cp
}

// FindMatchingTransactions returns all incoming transactions matching MOV{orderCode} (word-boundary,
// case-insensitive), successful-or-empty status, amount >= requiredAmount, and occurring no earlier
// than notBefore - 1m (fail-closed when notBefore is set and transaction_date is missing/unparseable).
func (c *SePayClient) FindMatchingTransactions(ctx context.Context, orderCode string, requiredAmount int64, notBefore ...time.Time) []SePayTransaction {
	token := strings.ToLower(c.BuildTransferContent(orderCode))
	var minTime time.Time
	if len(notBefore) > 0 && !notBefore[0].IsZero() {
		minTime = notBefore[0].Add(-1 * time.Minute)
	}
	transactions := c.FetchRecentTransactions(ctx, notBefore...)
	var out []SePayTransaction
	for i := range transactions {
		tx := transactions[i]
		if !containsTokenBoundary(strings.ToLower(tx.TransactionContent), token) {
			continue
		}
		if !hasSuccessfulSePayStatus(tx.Status) {
			continue
		}
		if !minTime.IsZero() {
			if strings.TrimSpace(tx.TransactionDate) == "" {
				continue
			}
			txTime, ok := parseSePayDate(tx.TransactionDate)
			if !ok || txTime.Before(minTime) {
				continue
			}
		}
		if tx.Amount == nil || *tx.Amount < requiredAmount {
			continue
		}
		out = append(out, tx)
	}
	return out
}

func containsTokenBoundary(haystack, token string) bool {
	if token == "" {
		return false
	}
	offset := 0
	for {
		idx := strings.Index(haystack[offset:], token)
		if idx < 0 {
			return false
		}
		start := offset + idx
		end := start + len(token)
		leftOK := start == 0 || !isAlphaNum(haystack[start-1])
		rightOK := end == len(haystack) || !isAlphaNum(haystack[end])
		if leftOK && rightOK {
			return true
		}
		offset = start + 1
	}
}

func isAlphaNum(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

func parseSePayDate(raw string) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	loc := database.AppLocation()
	layouts := []string{
		time.RFC3339Nano,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04",
	}
	for _, layout := range layouts {
		if layout == time.RFC3339Nano {
			if t, err := time.Parse(layout, s); err == nil {
				return t, true
			}
		} else if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func hasSuccessfulSePayStatus(status string) bool {
	trimmed := strings.TrimSpace(status)
	if trimmed == "" {
		return true
	}
	return sePaySuccessStatuses[strings.ToLower(trimmed)]
}

func decodeSePayTransactionList(body io.Reader) ([]SePayTransaction, error) {
	raw, err := io.ReadAll(io.LimitReader(body, maxSePayRespBytes))
	if err != nil {
		return nil, err
	}
	var env map[string]json.RawMessage
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	listRaw := env["transactions"]
	if len(bytes.TrimSpace(listRaw)) == 0 || bytes.Equal(bytes.TrimSpace(listRaw), []byte("null")) {
		listRaw = env["data"]
	}
	if len(bytes.TrimSpace(listRaw)) == 0 || bytes.Equal(bytes.TrimSpace(listRaw), []byte("null")) {
		return []SePayTransaction{}, nil
	}

	var items []map[string]json.RawMessage
	if err := json.Unmarshal(listRaw, &items); err != nil {
		return nil, err
	}
	out := make([]SePayTransaction, 0, len(items))
	for _, item := range items {
		out = append(out, decodeSePayTransaction(item))
	}
	return out, nil
}

func decodeSePayTransaction(item map[string]json.RawMessage) SePayTransaction {
	var tx SePayTransaction
	if idRaw, ok := item["id"]; ok {
		if id, err := parseRawInt64(idRaw); err == nil {
			tx.ID = &id
		}
	}
	tx.TransactionContent = firstRawString(item,
		"transaction_content", "transactionContent", "content", "description", "reference", "memo",
	)
	transferType := strings.ToLower(strings.TrimSpace(firstRawString(item, "transfer_type", "transferType")))
	isOutgoing := transferType == "out"
	if !isOutgoing {
		if outAmt, ok := firstRawWholeAmount(item, "amount_out", "amountOut"); ok && outAmt > 0 {
			if inAmt, hasIn := firstRawWholeAmount(item, "amount_in", "amountIn"); !hasIn || inAmt == 0 {
				isOutgoing = true
			}
		}
	}
	if !isOutgoing {
		if hasExplicitAmountInKey(item) {
			if amt, ok := firstRawWholeAmount(item, "amount_in", "amountIn"); ok {
				tx.Amount = &amt
			}
		} else if amt, ok := firstRawWholeAmount(item,
			"transfer_amount", "transferAmount", "amount", "money", "value",
		); ok {
			tx.Amount = &amt
		}
	}
	tx.TransactionDate = firstRawString(item,
		"transaction_date", "transactionDate", "created_at", "createdAt",
	)
	tx.Status = firstRawString(item, "status")
	return tx
}

func firstRawString(m map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		raw, ok := m[k]
		if !ok {
			continue
		}
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			continue
		}
		var s string
		if err := json.Unmarshal(trimmed, &s); err == nil {
			return s
		}
		return string(trimmed)
	}
	return ""
}

func hasExplicitAmountInKey(m map[string]json.RawMessage) bool {
	if _, ok := m["amount_in"]; ok {
		return true
	}
	_, ok := m["amountIn"]
	return ok
}

func firstRawWholeAmount(m map[string]json.RawMessage, keys ...string) (int64, bool) {
	for _, k := range keys {
		raw, ok := m[k]
		if !ok {
			continue
		}
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			continue
		}
		var n json.Number
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.UseNumber()
		if err := dec.Decode(&n); err == nil {
			if v, err := ParseWholeVNDNumber(n); err == nil {
				return v, true
			}
		}
		var s string
		if err := json.Unmarshal(trimmed, &s); err == nil {
			if v, err := ParseWholeVNDString(s); err == nil {
				return v, true
			}
		}
	}
	return 0, false
}

func parseRawInt64(raw json.RawMessage) (int64, error) {
	trimmed := bytes.TrimSpace(raw)
	var n json.Number
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	if err := dec.Decode(&n); err == nil {
		return ParseWholeVNDNumber(n)
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return 0, err
	}
	return ParseWholeVNDString(s)
}
