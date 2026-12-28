package security

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// ClaimTokenType, TokenTypeAccess, and TokenTypeRefresh match JwtUtil.java:25-27.
	ClaimTokenType   = "token_type"
	TokenTypeAccess  = "ACCESS"
	TokenTypeRefresh = "REFRESH"
	MinSecretBytes   = 32
)

var (
	ErrInvalidToken   = errors.New("invalid jwt token")
	ErrUnexpectedType = errors.New("unexpected jwt token_type")
)

// Claims matches JJWT payload emitted by JwtUtil.java.
type Claims struct {
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

// JWTService generates and verifies HS256 JWTs wire-compatible with Java JJWT JwtUtil.
type JWTService struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
	now        func() time.Time
}

// JWTOption customizes JWTService.
type JWTOption func(*JWTService)

// WithJWTClock overrides the clock used for issuing/verifying tokens (for deterministic tests).
func WithJWTClock(now func() time.Time) JWTOption {
	return func(s *JWTService) {
		if now != nil {
			s.now = now
		}
	}
}

// NewJWTService creates a HS256 JWT service using raw UTF-8 bytes of secret (never base64-decoded).
func NewJWTService(secret string, accessTTL, refreshTTL time.Duration, opts ...JWTOption) (*JWTService, error) {
	keyBytes := []byte(secret)
	if strings.TrimSpace(secret) == "" || len(keyBytes) < MinSecretBytes {
		return nil, fmt.Errorf("jwt secret must be non-blank and at least %d bytes", MinSecretBytes)
	}
	if accessTTL <= 0 {
		return nil, errors.New("jwt access TTL must be > 0")
	}
	if refreshTTL <= 0 {
		return nil, errors.New("jwt refresh TTL must be > 0")
	}
	svc := &JWTService{
		secret:     append([]byte(nil), keyBytes...),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
		now:        time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(svc)
		}
	}
	return svc, nil
}

// GenerateAccessToken creates a signed HS256 ACCESS token with a unique UUID v4 jti.
func (s *JWTService) GenerateAccessToken(email string) (string, error) {
	return s.generate(email, TokenTypeAccess, s.accessTTL)
}

// GenerateRefreshToken creates a signed HS256 REFRESH token with a unique UUID v4 jti.
func (s *JWTService) GenerateRefreshToken(email string) (string, error) {
	return s.generate(email, TokenTypeRefresh, s.refreshTTL)
}

// ParseAccessToken verifies signature, HS256 algorithm, expiry, non-empty sub, and token_type=ACCESS.
func (s *JWTService) ParseAccessToken(tokenStr string) (*Claims, error) {
	return s.parseWithType(tokenStr, TokenTypeAccess)
}

// ParseRefreshToken verifies signature, HS256 algorithm, expiry, non-empty sub, and token_type=REFRESH.
func (s *JWTService) ParseRefreshToken(tokenStr string) (*Claims, error) {
	return s.parseWithType(tokenStr, TokenTypeRefresh)
}

// ValidateAccessToken returns true iff tokenStr is a valid unexpired ACCESS token.
func (s *JWTService) ValidateAccessToken(tokenStr string) bool {
	_, err := s.ParseAccessToken(tokenStr)
	return err == nil
}

// ValidateRefreshToken returns true iff tokenStr is a valid unexpired REFRESH token.
func (s *JWTService) ValidateRefreshToken(tokenStr string) bool {
	_, err := s.ParseRefreshToken(tokenStr)
	return err == nil
}

// AccessTTL returns the configured access token lifetime.
func (s *JWTService) AccessTTL() time.Duration {
	return s.accessTTL
}

// RefreshTTL returns the configured refresh token lifetime.
func (s *JWTService) RefreshTTL() time.Duration {
	return s.refreshTTL
}

func (s *JWTService) generate(email, tokenType string, ttl time.Duration) (string, error) {
	if email == "" {
		return "", errors.New("jwt subject email is empty")
	}
	jti, err := generateUUIDv4()
	if err != nil {
		return "", err
	}
	now := s.now()
	claims := Claims{
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			Subject:   email,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("sign jwt: %w", err)
	}
	return signed, nil
}

func (s *JWTService) parseWithType(tokenStr, expectedType string) (*Claims, error) {
	if tokenStr == "" {
		return nil, ErrInvalidToken
	}
	claims := &Claims{}
	parsed, err := jwt.ParseWithClaims(
		tokenStr,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return s.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(s.now),
	)
	if err != nil || !parsed.Valid {
		return nil, ErrInvalidToken
	}
	if claims.Subject == "" {
		return nil, ErrInvalidToken
	}
	if claims.TokenType != expectedType {
		return nil, ErrUnexpectedType
	}
	return claims, nil
}

func generateUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate jti uuid: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
