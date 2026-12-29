package payment

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/domain"
)

const (
	payOSSuccessCode       = "00"
	defaultPayOSAPIURL     = "https://api-merchant.payos.vn"
	defaultPayOSExpireMins = 10
	maxPayOSRespBytes      = 2 << 20
)

// CreatePayOSLinkParams holds inputs for PayOSClient.CreatePaymentLink.
type CreatePayOSLinkParams struct {
	OrderCode   int64
	Amount      int64
	Description string
	BuyerName   string
	BuyerEmail  string
	BuyerPhone  string
	ReturnURL   string
	CancelURL   string
}

// PayOSClient integrates with payOS v2 payment links and verifies HMAC-SHA256 webhooks.
// Connect timeout: 5s; overall HTTP timeout: 15s (matching PayOsClient.java:40-44).
type PayOSClient struct {
	apiURL        string
	clientID      string
	apiKey        string
	checksumKey   string
	expireMinutes int
	httpClient    *http.Client
	now           func() time.Time
	log           *slog.Logger
}

// NewPayOSClient creates a PayOSClient from application config.
func NewPayOSClient(cfg *config.Config, log *slog.Logger) *PayOSClient {
	if log == nil {
		log = slog.Default()
	}
	apiURL := defaultPayOSAPIURL
	expireMins := defaultPayOSExpireMins
	var clientID, apiKey, checksumKey string
	if cfg != nil {
		if strings.TrimSpace(cfg.PayOSAPIURL) != "" {
			apiURL = strings.TrimSpace(cfg.PayOSAPIURL)
		}
		clientID = cfg.PayOSClientID
		apiKey = cfg.PayOSAPIKey
		checksumKey = cfg.PayOSChecksumKey
		if cfg.PayOSExpireMinutes > 0 {
			expireMins = cfg.PayOSExpireMinutes
		}
	}
	return &PayOSClient{
		apiURL:        strings.TrimRight(apiURL, "/"),
		clientID:      clientID,
		apiKey:        apiKey,
		checksumKey:   checksumKey,
		expireMinutes: expireMins,
		httpClient:    newPaymentHTTPClient(),
		now:           time.Now,
		log:           log,
	}
}

// CreatePaymentLink creates a payOS payment link using exact fixed-order HMAC-SHA256 signing.
func (c *PayOSClient) CreatePaymentLink(ctx context.Context, p CreatePayOSLinkParams) (*PayOsPaymentLinkResponse, error) {
	if err := c.assertConfigured(); err != nil {
		return nil, err
	}
	if p.Amount <= 0 {
		return nil, domain.NewBusinessException("Payment amount must be greater than 0")
	}
	if p.Amount > int64(^uint32(0)>>1) {
		return nil, domain.NewBusinessException("Payment amount must be a whole VND amount")
	}
	cleanDesc := normalizePayOSDescription(p.Description)
	sigData := fmt.Sprintf(
		"amount=%d&cancelUrl=%s&description=%s&orderCode=%d&returnUrl=%s",
		p.Amount,
		p.CancelURL,
		cleanDesc,
		p.OrderCode,
		p.ReturnURL,
	)

	payload := map[string]any{
		"orderCode":   p.OrderCode,
		"amount":      p.Amount,
		"description": cleanDesc,
		"returnUrl":   p.ReturnURL,
		"cancelUrl":   p.CancelURL,
		"expiredAt":   c.now().Add(time.Duration(c.expireMinutes) * time.Minute).Unix(),
		"signature":   hmacSHA256Hex(c.checksumKey, sigData),
	}
	if strings.TrimSpace(p.BuyerName) != "" {
		payload["buyerName"] = p.BuyerName
	}
	if strings.TrimSpace(p.BuyerEmail) != "" {
		payload["buyerEmail"] = p.BuyerEmail
	}
	if strings.TrimSpace(p.BuyerPhone) != "" {
		payload["buyerPhone"] = p.BuyerPhone
	}

	rawReq, err := json.Marshal(payload)
	if err != nil {
		return nil, domain.NewBusinessException("Cannot create payOS payment link")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.apiURL+"/v2/payment-requests", bytes.NewReader(rawReq))
	if err != nil {
		return nil, domain.NewBusinessException("Cannot create payOS payment link")
	}
	c.setAuthHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.log.Warn("Cannot create payOS payment link", "order_code", p.OrderCode, "error", err)
		return nil, domain.NewBusinessException("Cannot create payOS payment link")
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		c.log.Warn("payOS create link returned non-2xx", "order_code", p.OrderCode, "status", resp.StatusCode)
		return nil, domain.NewBusinessException("Cannot create payOS payment link")
	}

	body, err := decodePayOSResponse(resp.Body)
	if err != nil {
		c.log.Warn("Cannot decode payOS create link response", "order_code", p.OrderCode, "error", err)
		return nil, domain.NewBusinessException("Cannot create payOS payment link")
	}
	if body.Code != payOSSuccessCode {
		msg := strings.TrimSpace(body.Desc)
		if msg == "" {
			msg = "Cannot create payOS payment link"
		}
		return nil, domain.NewBusinessException(msg)
	}
	if body.Data == nil {
		return &PayOsPaymentLinkResponse{}, nil
	}
	var orderCodePtr *int64
	if rawOC, ok := body.Data["orderCode"]; ok && rawOC != nil {
		if oc, parseErr := parseAnyInt64(rawOC); parseErr == nil {
			orderCodePtr = &oc
		}
	}
	return &PayOsPaymentLinkResponse{
		CheckoutURL:   stringField(body.Data, "checkoutUrl"),
		OrderCode:     orderCodePtr,
		PaymentLinkID: stringField(body.Data, "paymentLinkId"),
		Status:        stringField(body.Data, "status"),
		QrCode:        stringField(body.Data, "qrCode"),
	}, nil
}

// PayOSPaymentDetails captures status and collected amounts returned by GET /v2/payment-requests/{orderCode}.
type PayOSPaymentDetails struct {
	Status     string
	Amount     int64
	AmountPaid int64
}

// GetPaymentStatus queries payOS for orderCode's latest status (defaults to "PENDING").
func (c *PayOSClient) GetPaymentStatus(ctx context.Context, orderCode int64) (string, error) {
	details, err := c.GetPaymentDetails(ctx, orderCode)
	if err != nil {
		return "", err
	}
	return details.Status, nil
}

// GetPaymentDetails queries payOS for orderCode's status, expected amount, and amountPaid.
func (c *PayOSClient) GetPaymentDetails(ctx context.Context, orderCode int64) (PayOSPaymentDetails, error) {
	if err := c.assertConfigured(); err != nil {
		return PayOSPaymentDetails{}, err
	}
	endpoint := fmt.Sprintf("%s/v2/payment-requests/%d", c.apiURL, orderCode)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return PayOSPaymentDetails{}, domain.NewBusinessException("Cannot get payOS payment status")
	}
	c.setAuthHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.log.Warn("Cannot get payOS payment status", "order_code", orderCode, "error", err)
		return PayOSPaymentDetails{}, domain.NewBusinessException("Cannot get payOS payment status")
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		c.log.Warn("payOS status returned non-2xx", "order_code", orderCode, "status", resp.StatusCode)
		return PayOSPaymentDetails{}, domain.NewBusinessException("Cannot get payOS payment status")
	}

	body, err := decodePayOSResponse(resp.Body)
	if err != nil || body.Code != payOSSuccessCode {
		return PayOSPaymentDetails{}, domain.NewBusinessException("Cannot get payOS payment status")
	}
	details := PayOSPaymentDetails{Status: "PENDING"}
	if status := stringField(body.Data, "status"); status != "" {
		details.Status = status
	}
	if rawAmt, ok := body.Data["amount"]; ok && rawAmt != nil {
		if parsed, pErr := parseAnyInt64(rawAmt); pErr == nil {
			details.Amount = parsed
		}
	}
	if rawPaid, ok := body.Data["amountPaid"]; ok && rawPaid != nil {
		if parsed, pErr := parseAnyInt64(rawPaid); pErr == nil {
			details.AmountPaid = parsed
		}
	}
	return details, nil
}

// IsValidWebhookSignature verifies a payOS webhook HMAC-SHA256 signature using TreeMap-sorted
// keys, compact JSON without HTML escaping, and constant-time hmac.Equal comparison.
func (c *PayOSClient) IsValidWebhookSignature(data map[string]any, signature string) bool {
	if c == nil || strings.TrimSpace(c.checksumKey) == "" || strings.TrimSpace(signature) == "" || data == nil {
		return false
	}
	dataToSign, err := buildPayOSSignatureData(data)
	if err != nil {
		return false
	}
	expected := hmacSHA256Hex(c.checksumKey, dataToSign)
	provided := strings.ToLower(strings.TrimSpace(signature))
	return hmac.Equal([]byte(provided), []byte(expected))
}

// ExtractOrderCode extracts orderCode from a decoded payOS webhook data map.
func (c *PayOSClient) ExtractOrderCode(data map[string]any) (int64, error) {
	if data == nil {
		return 0, domain.NewBusinessException("payOS orderCode is required")
	}
	raw, ok := data["orderCode"]
	if !ok || raw == nil {
		return 0, domain.NewBusinessException("payOS orderCode is required")
	}
	code, err := parseAnyInt64(raw)
	if err != nil {
		return 0, domain.NewBusinessException("payOS orderCode is required")
	}
	return code, nil
}

func (c *PayOSClient) assertConfigured() error {
	if c == nil ||
		strings.TrimSpace(c.clientID) == "" ||
		strings.TrimSpace(c.apiKey) == "" ||
		strings.TrimSpace(c.checksumKey) == "" {
		return domain.NewBusinessException("payOS is not configured")
	}
	return nil
}

func (c *PayOSClient) setAuthHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-client-id", c.clientID)
	req.Header.Set("x-api-key", c.apiKey)
}

type payOSAPIEnvelope struct {
	Code string         `json:"code"`
	Desc string         `json:"desc"`
	Data map[string]any `json:"data"`
}

func decodePayOSResponse(body io.Reader) (*payOSAPIEnvelope, error) {
	dec := json.NewDecoder(io.LimitReader(body, maxPayOSRespBytes))
	dec.UseNumber()
	var env payOSAPIEnvelope
	if err := dec.Decode(&env); err != nil {
		return nil, err
	}
	return &env, nil
}

func buildPayOSSignatureData(data map[string]any) (string, error) {
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	for _, k := range keys {
		v := data[k]
		// Official payOS convertObjToQueryStr maps null, "null", and "undefined" to empty string ("key=").
		// Only keys absent from the object are omitted.
		normalized, err := normalizePayOSSignatureValue(v)
		if err != nil {
			return "", err
		}
		if b.Len() > 0 {
			b.WriteByte('&')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(normalized)
	}
	return b.String(), nil
}

func normalizePayOSSignatureValue(v any) (string, error) {
	if v == nil {
		return "", nil
	}
	switch val := v.(type) {
	case string:
		if val == "null" || val == "undefined" {
			return "", nil
		}
		return val, nil
	case json.Number:
		return val.String(), nil
	case bool:
		return strconv.FormatBool(val), nil
	case int:
		return strconv.Itoa(val), nil
	case int64:
		return strconv.FormatInt(val, 10), nil
	case uint64:
		return strconv.FormatUint(val, 10), nil
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64), nil
	case []any, map[string]any:
		return marshalCompactNoEscape(val)
	default:
		// Handle arbitrary slices/maps passed from Go callers without HTML escaping.
		return marshalCompactNoEscape(val)
	}
}

func marshalCompactNoEscape(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

func hmacSHA256Hex(secret, data string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

func normalizePayOSDescription(desc string) string {
	trimmed := strings.TrimSpace(desc)
	if trimmed == "" {
		return "CinemaHub"
	}
	runes := []rune(trimmed)
	if len(runes) <= 25 {
		return trimmed
	}
	return string(runes[:25])
}

func parseAnyInt64(raw any) (int64, error) {
	switch v := raw.(type) {
	case json.Number:
		return ParseWholeVNDNumber(v)
	case string:
		return ParseWholeVNDString(v)
	case int:
		return int64(v), nil
	case int64:
		return v, nil
	case int32:
		return int64(v), nil
	case uint64:
		if v > uint64(^uint64(0)>>1) {
			return 0, fmt.Errorf("uint64 overflow")
		}
		return int64(v), nil
	case float64:
		return ParseWholeVNDString(strconv.FormatFloat(v, 'f', -1, 64))
	default:
		return 0, fmt.Errorf("unsupported int64 type %T", raw)
	}
}

func stringField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func newPaymentHTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	return &http.Client{
		Timeout: 15 * time.Second,
		Transport: &http.Transport{
			DialContext:         dialer.DialContext,
			TLSHandshakeTimeout: 5 * time.Second,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     60 * time.Second,
		},
	}
}
