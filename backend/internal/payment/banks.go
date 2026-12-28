package payment

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	defaultVietQRBanksURL = "https://api.vietqr.io/v2/banks"
	vietQRBanksCacheTTL   = 24 * time.Hour
	maxBanksRespBytes     = 2 << 20
)

// BankOption represents a Vietnamese bank returned by VietQR for refund payout selection.
type BankOption struct {
	BIN       string `json:"bin"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	ShortName string `json:"short_name"`
	Logo      string `json:"logo"`
}

var fallbackBanks = []BankOption{
	{BIN: "970436", Code: "VCB", Name: "Ngân hàng TMCP Ngoại thương Việt Nam", ShortName: "Vietcombank", Logo: "https://api.vietqr.io/img/VCB.png"},
	{BIN: "970407", Code: "TCB", Name: "Ngân hàng TMCP Kỹ thương Việt Nam", ShortName: "Techcombank", Logo: "https://api.vietqr.io/img/TCB.png"},
	{BIN: "970422", Code: "MB", Name: "Ngân hàng TMCP Quân đội", ShortName: "MBBank", Logo: "https://api.vietqr.io/img/MB.png"},
	{BIN: "970415", Code: "ICB", Name: "Ngân hàng TMCP Công thương Việt Nam", ShortName: "VietinBank", Logo: "https://api.vietqr.io/img/ICB.png"},
	{BIN: "970418", Code: "BIDV", Name: "Ngân hàng TMCP Đầu tư và Phát triển Việt Nam", ShortName: "BIDV", Logo: "https://api.vietqr.io/img/BIDV.png"},
	{BIN: "970405", Code: "VBA", Name: "Ngân hàng Nông nghiệp và Phát triển Nông thôn Việt Nam", ShortName: "Agribank", Logo: "https://api.vietqr.io/img/VBA.png"},
	{BIN: "970416", Code: "ACB", Name: "Ngân hàng TMCP Á Châu", ShortName: "ACB", Logo: "https://api.vietqr.io/img/ACB.png"},
	{BIN: "970432", Code: "VPB", Name: "Ngân hàng TMCP Việt Nam Thịnh Vượng", ShortName: "VPBank", Logo: "https://api.vietqr.io/img/VPB.png"},
	{BIN: "970423", Code: "TPB", Name: "Ngân hàng TMCP Tiên Phong", ShortName: "TPBank", Logo: "https://api.vietqr.io/img/TPB.png"},
	{BIN: "970403", Code: "STB", Name: "Ngân hàng TMCP Sài Gòn Thương Tín", ShortName: "Sacombank", Logo: "https://api.vietqr.io/img/STB.png"},
}

// BankDirectory caches the Vietnamese bank list fetched from VietQR.
type BankDirectory struct {
	url        string
	httpClient *http.Client
	log        *slog.Logger

	mu        sync.RWMutex
	cached    []BankOption
	expiresAt time.Time
}

// NewBankDirectory constructs a cached VietQR BankDirectory.
func NewBankDirectory(log *slog.Logger) *BankDirectory {
	if log == nil {
		log = slog.Default()
	}
	return &BankDirectory{
		url:        defaultVietQRBanksURL,
		httpClient: &http.Client{Timeout: 8 * time.Second},
		log:        log,
	}
}

// ListBanks returns cached VietQR banks or refreshes when expired; falls back to curated banks if offline.
func (d *BankDirectory) ListBanks(ctx context.Context) []BankOption {
	d.mu.RLock()
	if len(d.cached) > 0 && time.Now().Before(d.expiresAt) {
		out := append([]BankOption(nil), d.cached...)
		d.mu.RUnlock()
		return out
	}
	d.mu.RUnlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.url, nil)
	if err != nil {
		return append([]BankOption(nil), fallbackBanks...)
	}
	resp, err := d.httpClient.Do(req)
	if err != nil {
		d.log.Warn("Failed to fetch VietQR bank list; using fallback", "error", err)
		return append([]BankOption(nil), fallbackBanks...)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		d.log.Warn("VietQR bank list returned non-200; using fallback", "status", resp.StatusCode)
		return append([]BankOption(nil), fallbackBanks...)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBanksRespBytes))
	if err != nil {
		return append([]BankOption(nil), fallbackBanks...)
	}
	var env struct {
		Data []struct {
			BIN       string `json:"bin"`
			Code      string `json:"code"`
			Name      string `json:"name"`
			ShortName string `json:"shortName"`
			Logo      string `json:"logo"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil || len(env.Data) == 0 {
		return append([]BankOption(nil), fallbackBanks...)
	}

	out := make([]BankOption, 0, len(env.Data))
	for _, b := range env.Data {
		if strings.TrimSpace(b.BIN) == "" {
			continue
		}
		out = append(out, BankOption{
			BIN:       strings.TrimSpace(b.BIN),
			Code:      strings.TrimSpace(b.Code),
			Name:      strings.TrimSpace(b.Name),
			ShortName: strings.TrimSpace(b.ShortName),
			Logo:      strings.TrimSpace(b.Logo),
		})
	}
	if len(out) == 0 {
		return append([]BankOption(nil), fallbackBanks...)
	}

	d.mu.Lock()
	d.cached = append([]BankOption(nil), out...)
	d.expiresAt = time.Now().Add(vietQRBanksCacheTTL)
	d.mu.Unlock()
	return out
}
