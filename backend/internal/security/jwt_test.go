package security

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testJWTSecret = "movie_booking_dev_secret_change_me_please_32_chars"

func TestJWTGenerateVerifyAndRejectCrossType(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	svc, err := NewJWTService(testJWTSecret, 15*time.Minute, 7*24*time.Hour, WithJWTClock(func() time.Time { return now }))
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}

	// Short secret rejected.
	if _, err := NewJWTService("short", time.Minute, time.Hour); err == nil {
		t.Fatal("expected error for secret < 32 bytes")
	}

	acc1, err := svc.GenerateAccessToken("user@example.com")
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	acc2, err := svc.GenerateAccessToken("user@example.com")
	if err != nil {
		t.Fatalf("GenerateAccessToken #2: %v", err)
	}
	if acc1 == acc2 {
		t.Fatal("expected unique jti per generated token even at identical clock tick")
	}

	ref, err := svc.GenerateRefreshToken("user@example.com")
	if err != nil {
		t.Fatalf("GenerateRefreshToken: %v", err)
	}

	if !svc.ValidateAccessToken(acc1) {
		t.Fatal("expected valid access token")
	}
	if svc.ValidateRefreshToken(acc1) {
		t.Fatal("ACCESS token must be rejected as REFRESH token")
	}
	if !svc.ValidateRefreshToken(ref) {
		t.Fatal("expected valid refresh token")
	}
	if svc.ValidateAccessToken(ref) {
		t.Fatal("REFRESH token must be rejected as ACCESS token")
	}

	// Check raw JJWT-compatible claims.
	claims, err := svc.ParseAccessToken(acc1)
	if err != nil || claims.Subject != "user@example.com" || claims.TokenType != TokenTypeAccess || claims.ID == "" {
		t.Fatalf("unexpected claims: %+v err=%v", claims, err)
	}

	// Wrong secret rejected.
	other, _ := NewJWTService("another_secret_key_that_is_at_least_32_bytes_long", 15*time.Minute, time.Hour, WithJWTClock(func() time.Time { return now }))
	if other.ValidateAccessToken(acc1) {
		t.Fatal("token signed with different secret must fail")
	}

	// alg:none rejected.
	noneHeader := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	nonePayload, _ := json.Marshal(map[string]any{"sub": "admin@example.com", "token_type": "ACCESS", "exp": now.Add(time.Hour).Unix()})
	noneTok := noneHeader + "." + base64.RawURLEncoding.EncodeToString(nonePayload) + "."
	if svc.ValidateAccessToken(noneTok) {
		t.Fatal("alg:none token must be rejected")
	}

	// Expired token rejected.
	now = now.Add(16 * time.Minute)
	if svc.ValidateAccessToken(acc1) {
		t.Fatal("expired access token must be rejected")
	}
	if !svc.ValidateRefreshToken(ref) {
		t.Fatal("refresh token should still be valid at +16m")
	}

	// HS512 algorithm rejected (strictly HS256).
	hs512 := jwt.NewWithClaims(jwt.SigningMethodHS512, Claims{
		TokenType:        TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{Subject: "a@b.com", ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))},
	})
	hs512Str, _ := hs512.SignedString([]byte(testJWTSecret))
	if svc.ValidateAccessToken(hs512Str) || !strings.Contains(hs512Str, ".") {
		t.Fatal("HS512 token must be rejected")
	}
}

func TestJWTRejectsMissingExpirationAndWhitespaceSecret(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)

	// M-3: whitespace-only secret >= 32 bytes must be rejected.
	if _, err := NewJWTService(strings.Repeat(" ", 40), 15*time.Minute, 7*24*time.Hour); err == nil {
		t.Fatal("expected error for whitespace-only JWT secret")
	}

	// Non-blank secret with leading/trailing spaces preserves raw bytes verbatim.
	paddedSecret := "  " + testJWTSecret + "  "
	paddedSvc, err := NewJWTService(paddedSecret, 15*time.Minute, time.Hour, WithJWTClock(func() time.Time { return now }))
	if err != nil {
		t.Fatalf("expected padded non-blank secret to succeed: %v", err)
	}
	trimmedSvc, _ := NewJWTService(testJWTSecret, 15*time.Minute, time.Hour, WithJWTClock(func() time.Time { return now }))
	paddedTok, err := paddedSvc.GenerateAccessToken("user@example.com")
	if err != nil {
		t.Fatalf("GenerateAccessToken padded: %v", err)
	}
	if !paddedSvc.ValidateAccessToken(paddedTok) {
		t.Fatal("padded secret should validate its own token")
	}
	if trimmedSvc.ValidateAccessToken(paddedTok) {
		t.Fatal("trimmed secret must not validate token signed with untrimmed padded bytes")
	}

	// M-2: token signed with matching secret and token_type=ACCESS but missing exp must be rejected.
	noExp := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		TokenType: TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:      "no-exp-id",
			Subject: "user@example.com",
		},
	})
	noExpStr, err := noExp.SignedString([]byte(testJWTSecret))
	if err != nil {
		t.Fatalf("sign no-exp token: %v", err)
	}
	if trimmedSvc.ValidateAccessToken(noExpStr) {
		t.Fatal("token without exp claim must be rejected")
	}
}
