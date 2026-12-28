package auth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"math/big"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"cinema-hub-backend-go/internal/domain"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// DefaultGoogleCertsURL matches GoogleTokenVerifierService.java:33.
	DefaultGoogleCertsURL     = "https://www.googleapis.com/oauth2/v3/certs"
	defaultGoogleCacheTTL     = time.Hour
	defaultGoogleHTTPTimeout  = 5 * time.Second
	defaultMinRefreshCooldown = 10 * time.Second
	maxJWKSBodyBytes          = 1 << 20
	minRSAModulusBits         = 2048
)

var validGoogleIssuers = map[string]struct{}{
	"accounts.google.com":         {},
	"https://accounts.google.com": {},
}

// GoogleVerifier abstracts Google ID token verification for Service unit tests.
type GoogleVerifier interface {
	VerifyIDToken(ctx context.Context, idToken string) (*GoogleUserInfo, error)
}

// GoogleTokenVerifier verifies Google OAuth2 ID tokens against cached JWKS RSA keys.
type GoogleTokenVerifier struct {
	clientID           string
	certsURL           string
	httpClient         *http.Client
	cacheTTL           time.Duration
	minRefreshCooldown time.Duration
	now                func() time.Time
	log                *slog.Logger

	mu            sync.RWMutex
	refreshMu     sync.Mutex
	cachedKeys    map[string]*rsa.PublicKey
	cacheExpiry   time.Time
	lastRefreshAt time.Time
}

// GoogleVerifierOption customizes GoogleTokenVerifier (used in tests).
type GoogleVerifierOption func(*GoogleTokenVerifier)

// WithGoogleCertsURL overrides the JWKS URL (e.g., httptest.NewServer).
func WithGoogleCertsURL(url string) GoogleVerifierOption {
	return func(v *GoogleTokenVerifier) {
		if strings.TrimSpace(url) != "" {
			v.certsURL = strings.TrimSpace(url)
		}
	}
}

// WithGoogleHTTPClient overrides the HTTP client used to fetch JWKS.
func WithGoogleHTTPClient(client *http.Client) GoogleVerifierOption {
	return func(v *GoogleTokenVerifier) {
		if client != nil {
			v.httpClient = client
		}
	}
}

// WithGoogleClock overrides the clock used for cache expiry and JWT exp checks.
func WithGoogleClock(now func() time.Time) GoogleVerifierOption {
	return func(v *GoogleTokenVerifier) {
		if now != nil {
			v.now = now
		}
	}
}

// WithGoogleMinRefreshCooldown overrides the cooldown between unknown-kid JWKS refreshes.
func WithGoogleMinRefreshCooldown(d time.Duration) GoogleVerifierOption {
	return func(v *GoogleTokenVerifier) {
		if d >= 0 {
			v.minRefreshCooldown = d
		}
	}
}

// WithGoogleCacheTTL overrides the JWKS cache duration.
func WithGoogleCacheTTL(d time.Duration) GoogleVerifierOption {
	return func(v *GoogleTokenVerifier) {
		if d > 0 {
			v.cacheTTL = d
		}
	}
}

// NewGoogleTokenVerifier builds a GoogleTokenVerifier with 5s HTTP/connect/TLS timeouts.
func NewGoogleTokenVerifier(clientID string, log *slog.Logger, opts ...GoogleVerifierOption) *GoogleTokenVerifier {
	if log == nil {
		log = slog.Default()
	}
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: defaultGoogleHTTPTimeout,
		}).DialContext,
		TLSHandshakeTimeout:   defaultGoogleHTTPTimeout,
		ResponseHeaderTimeout: defaultGoogleHTTPTimeout,
	}
	v := &GoogleTokenVerifier{
		clientID: strings.TrimSpace(clientID),
		certsURL: DefaultGoogleCertsURL,
		httpClient: &http.Client{
			Timeout:   defaultGoogleHTTPTimeout,
			Transport: transport,
		},
		cacheTTL:           defaultGoogleCacheTTL,
		minRefreshCooldown: defaultMinRefreshCooldown,
		now:                time.Now,
		log:                log,
		cachedKeys:         make(map[string]*rsa.PublicKey),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(v)
		}
	}
	return v
}

type googleIDTokenClaims struct {
	Email         string `json:"email"`
	EmailVerified any    `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	jwt.RegisteredClaims
}

type jwksResponse struct {
	Keys []jwkKey `json:"keys"`
}

type jwkKey struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// VerifyIDToken verifies RS256 signature against Google JWKS, exp, iss, aud, and email_verified.
func (v *GoogleTokenVerifier) VerifyIDToken(ctx context.Context, idToken string) (*GoogleUserInfo, error) {
	if strings.TrimSpace(v.clientID) == "" {
		return nil, domain.NewBusinessException("Đăng nhập Google chưa được cấu hình trên máy chủ (thiếu GOOGLE_CLIENT_ID)")
	}
	if strings.TrimSpace(idToken) == "" {
		return nil, domain.NewBusinessException("Google ID token là bắt buộc")
	}

	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return nil, domain.NewBusinessException("Google ID token không hợp lệ")
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, domain.NewBusinessException("Không thể đọc thông tin token Google")
	}
	var header struct {
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, domain.NewBusinessException("Không thể đọc thông tin token Google")
	}
	if strings.TrimSpace(header.Kid) == "" {
		return nil, domain.NewBusinessException("Google token thiếu key id")
	}

	pubKey, err := v.resolvePublicKey(ctx, header.Kid)
	if err != nil {
		return nil, err
	}

	claims := &googleIDTokenClaims{}
	parsed, err := jwt.ParseWithClaims(
		idToken,
		claims,
		func(tok *jwt.Token) (any, error) {
			if _, ok := tok.Method.(*jwt.SigningMethodRSA); !ok || tok.Method.Alg() != jwt.SigningMethodRS256.Alg() {
				return nil, fmt.Errorf("unexpected signing method: %v", tok.Header["alg"])
			}
			return pubKey, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(v.now),
	)
	if err != nil || !parsed.Valid {
		// Never log raw idToken.
		v.log.Warn("Google ID token verification failed", "reason", fmt.Sprint(err))
		return nil, domain.NewBusinessException("Xác thực Google token thất bại hoặc token đã hết hạn")
	}

	if _, ok := validGoogleIssuers[claims.Issuer]; !ok {
		return nil, domain.NewBusinessException("Google token issuer không hợp lệ")
	}

	if !slices.Contains(claims.Audience, v.clientID) {
		return nil, domain.NewBusinessException("Google token audience không khớp ứng dụng")
	}

	if !isGoogleEmailVerified(claims.EmailVerified) {
		return nil, domain.NewBusinessException("Tài khoản Google chưa xác thực email")
	}

	if strings.TrimSpace(claims.Subject) == "" {
		return nil, domain.NewBusinessException("Google token thiếu định danh người dùng (sub)")
	}

	email := normalizeEmail(claims.Email)
	if email == "" {
		return nil, domain.NewBusinessException("Không lấy được email từ tài khoản Google")
	}

	fullName := strings.TrimSpace(claims.Name)
	if fullName == "" {
		if at := strings.IndexByte(email, '@'); at > 0 {
			fullName = email[:at]
		} else {
			fullName = email
		}
	}

	var avatarPtr *string
	if pic := strings.TrimSpace(claims.Picture); pic != "" {
		avatarPtr = &pic
	}

	return &GoogleUserInfo{
		Sub:       claims.Subject,
		Email:     email,
		FullName:  fullName,
		AvatarURL: avatarPtr,
	}, nil
}

func (v *GoogleTokenVerifier) resolvePublicKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	// Fast path: warm cache hits never block behind an outbound JWKS HTTP fetch.
	now := v.now()
	v.mu.RLock()
	expired := len(v.cachedKeys) == 0 || now.After(v.cacheExpiry)
	key, found := v.cachedKeys[kid]
	v.mu.RUnlock()
	if !expired && found && key != nil {
		return key, nil
	}

	// Serialize outbound refreshes so concurrent misses coalesce onto one fetch.
	v.refreshMu.Lock()
	defer v.refreshMu.Unlock()

	now = v.now()
	v.mu.RLock()
	expired = len(v.cachedKeys) == 0 || now.After(v.cacheExpiry)
	key, found = v.cachedKeys[kid]
	cooldownElapsed := v.lastRefreshAt.IsZero() || now.Sub(v.lastRefreshAt) >= v.minRefreshCooldown
	v.mu.RUnlock()

	if !expired && found && key != nil {
		return key, nil
	}

	if expired || (!found && cooldownElapsed) {
		refreshed, err := v.fetchJWKS(ctx)
		if err != nil {
			// Apply cooldown on unknown-kid refresh failure so forged kids cannot flood Google JWKS.
			if !expired {
				v.mu.Lock()
				v.lastRefreshAt = now
				v.mu.Unlock()
			}
			return nil, err
		}

		v.mu.Lock()
		v.lastRefreshAt = now
		v.cachedKeys = refreshed
		v.cacheExpiry = v.now().Add(v.cacheTTL)
		key = refreshed[kid]
		v.mu.Unlock()
	}

	if key == nil {
		return nil, domain.NewBusinessException("Không tìm thấy khóa công khai Google phù hợp")
	}
	return key, nil
}

func (v *GoogleTokenVerifier) fetchJWKS(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.certsURL, nil)
	if err != nil {
		return nil, domain.NewBusinessException("Không thể kết nối xác thực với Google lúc này")
	}
	resp, err := v.httpClient.Do(req)
	if err != nil {
		v.log.Error("Failed to fetch Google JWKS certs", "error", err)
		return nil, domain.NewBusinessException("Không thể kết nối xác thực với Google lúc này")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		v.log.Error("Unexpected status from Google JWKS endpoint", "status", resp.StatusCode)
		return nil, domain.NewBusinessException("Không thể kết nối xác thực với Google lúc này")
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxJWKSBodyBytes+1))
	if err != nil {
		v.log.Error("Failed to read Google JWKS response", "error", err)
		return nil, domain.NewBusinessException("Không thể kết nối xác thực với Google lúc này")
	}
	if len(body) > maxJWKSBodyBytes {
		return nil, domain.NewBusinessException("Định dạng JWKS Google không hợp lệ")
	}
	if strings.TrimSpace(string(body)) == "" {
		return nil, domain.NewBusinessException("Không nhận được danh sách khóa từ Google")
	}

	var jwks jwksResponse
	if err := json.Unmarshal(body, &jwks); err != nil || jwks.Keys == nil {
		return nil, domain.NewBusinessException("Định dạng JWKS Google không hợp lệ")
	}

	refreshed := make(map[string]*rsa.PublicKey, len(jwks.Keys))
	for _, k := range jwks.Keys {
		if !strings.EqualFold(strings.TrimSpace(k.Kty), "RSA") {
			continue
		}
		if strings.TrimSpace(k.Kid) == "" || strings.TrimSpace(k.N) == "" || strings.TrimSpace(k.E) == "" {
			continue
		}
		pub, ok := parseRSAPublicKey(k.N, k.E)
		if !ok {
			continue
		}
		refreshed[k.Kid] = pub
	}

	if len(refreshed) == 0 {
		return nil, domain.NewBusinessException("Định dạng JWKS Google không hợp lệ")
	}

	return refreshed, nil
}

func parseRSAPublicKey(nB64, eB64 string) (*rsa.PublicKey, bool) {
	nBytes, err := base64.RawURLEncoding.DecodeString(nB64)
	if err != nil || len(nBytes) == 0 {
		return nil, false
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(eB64)
	if err != nil || len(eBytes) == 0 {
		return nil, false
	}
	n := new(big.Int).SetBytes(nBytes)
	if n.Sign() <= 0 || n.BitLen() < minRSAModulusBits {
		return nil, false
	}
	e := new(big.Int).SetBytes(eBytes)
	if !e.IsInt64() {
		return nil, false
	}
	eVal := e.Int64()
	if eVal < 3 || eVal%2 == 0 || eVal > math.MaxInt32 {
		return nil, false
	}
	return &rsa.PublicKey{N: n, E: int(eVal)}, true
}

func isGoogleEmailVerified(raw any) bool {
	switch val := raw.(type) {
	case bool:
		return val
	case string:
		return strings.EqualFold(strings.TrimSpace(val), "true")
	default:
		return false
	}
}
