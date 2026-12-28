package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func buildJWK(kid, kty string, pub *rsa.PublicKey) map[string]string {
	return map[string]string{
		"kty": kty,
		"kid": kid,
		"n":   base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
		"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
	}
}

func signRS256(t *testing.T, priv *rsa.PrivateKey, kid string, claims jwt.MapClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	if kid != "" {
		tok.Header["kid"] = kid
	}
	signed, err := tok.SignedString(priv)
	if err != nil {
		t.Fatalf("signRS256: %v", err)
	}
	return signed
}

func TestGoogleTokenVerifierValidCachingRotationCooldownAndConcurrency(t *testing.T) {
	key1, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key1: %v", err)
	}
	key2, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key2: %v", err)
	}

	var hits atomic.Int32
	var mu sync.Mutex
	currentKeys := []map[string]string{buildJWK("kid-1", "RSA", &key1.PublicKey)}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		mu.Lock()
		payload := map[string]any{"keys": currentKeys}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	var clockMu sync.Mutex
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	getNow := func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return now
	}
	advance := func(d time.Duration) {
		clockMu.Lock()
		now = now.Add(d)
		clockMu.Unlock()
	}

	const clientID = "cinema-hub-client.apps.googleusercontent.com"
	verifier := NewGoogleTokenVerifier(
		clientID,
		nil,
		WithGoogleCertsURL(srv.URL),
		WithGoogleClock(getNow),
	)

	// 1. Valid token with https issuer, bool email_verified, string aud.
	tok1 := signRS256(t, key1, "kid-1", jwt.MapClaims{
		"sub":            "sub-123",
		"iss":            "https://accounts.google.com",
		"aud":            clientID,
		"email":          "  Bob@Gmail.com ",
		"email_verified": true,
		"name":           "  Bob Nguyen ",
		"picture":        "https://lh3.googleusercontent.com/pic.jpg",
		"exp":            now.Add(15 * time.Minute).Unix(),
	})
	info, err := verifier.VerifyIDToken(context.Background(), tok1)
	if err != nil {
		t.Fatalf("VerifyIDToken tok1: %v", err)
	}
	if info.Email != "bob@gmail.com" || info.FullName != "Bob Nguyen" || info.Sub != "sub-123" || info.AvatarURL == nil {
		t.Fatalf("unexpected info: %+v", info)
	}

	// 2. Second valid token (array aud, string "true" email_verified, blank name, short issuer) hits cache.
	tok2 := signRS256(t, key1, "kid-1", jwt.MapClaims{
		"sub":            "sub-456",
		"iss":            "accounts.google.com",
		"aud":            []string{"other-aud", clientID},
		"email":          "carol@gmail.com",
		"email_verified": "TRUE",
		"name":           "   ",
		"exp":            now.Add(15 * time.Minute).Unix(),
	})
	info2, err := verifier.VerifyIDToken(context.Background(), tok2)
	if err != nil {
		t.Fatalf("VerifyIDToken tok2: %v", err)
	}
	if info2.FullName != "carol" || info2.AvatarURL != nil {
		t.Fatalf("unexpected fallback info2: %+v", info2)
	}
	if hits.Load() != 1 {
		t.Fatalf("expected 1 JWKS fetch (cache hit), got %d", hits.Load())
	}

	// 3. Concurrent verification under -race shares cache cleanly.
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := verifier.VerifyIDToken(context.Background(), tok1); err != nil {
				t.Errorf("concurrent VerifyIDToken failed: %v", err)
			}
		}()
	}
	wg.Wait()
	if hits.Load() != 1 {
		t.Fatalf("expected still 1 JWKS fetch under concurrency, got %d", hits.Load())
	}

	// 4. Unknown kid inside 10s cooldown must NOT trigger extra JWKS fetch.
	unknownTok := signRS256(t, key2, "kid-unknown", jwt.MapClaims{
		"sub": "x", "iss": "accounts.google.com", "aud": clientID,
		"email": "x@gmail.com", "email_verified": true, "exp": now.Add(15 * time.Minute).Unix(),
	})
	if _, err := verifier.VerifyIDToken(context.Background(), unknownTok); err == nil {
		t.Fatal("expected unknown kid failure")
	}
	if hits.Load() != 1 {
		t.Fatalf("cooldown should prevent JWKS fetch within 10s, got %d hits", hits.Load())
	}

	// 5. Key rotation after cooldown refreshes JWKS and accepts kid-2.
	mu.Lock()
	currentKeys = []map[string]string{buildJWK("kid-2", "RSA", &key2.PublicKey)}
	mu.Unlock()
	advance(11 * time.Second)

	tokRot := signRS256(t, key2, "kid-2", jwt.MapClaims{
		"sub": "sub-rot", "iss": "accounts.google.com", "aud": clientID,
		"email": "rot@gmail.com", "email_verified": true, "exp": getNow().Add(15 * time.Minute).Unix(),
	})
	if _, err := verifier.VerifyIDToken(context.Background(), tokRot); err != nil {
		t.Fatalf("rotated kid-2 failed: %v", err)
	}
	if hits.Load() != 2 {
		t.Fatalf("expected 2 JWKS fetches after rotation, got %d", hits.Load())
	}

	// 6. After 1h cache TTL expires, refreshes again.
	advance(61 * time.Minute)
	tokAfterTTL := signRS256(t, key2, "kid-2", jwt.MapClaims{
		"sub": "sub-rot", "iss": "accounts.google.com", "aud": clientID,
		"email": "rot@gmail.com", "email_verified": true, "exp": getNow().Add(15 * time.Minute).Unix(),
	})
	if _, err := verifier.VerifyIDToken(context.Background(), tokAfterTTL); err != nil {
		t.Fatalf("post-TTL verify failed: %v", err)
	}
	if hits.Load() != 3 {
		t.Fatalf("expected 3 JWKS fetches after cache TTL, got %d", hits.Load())
	}
}

func TestGoogleTokenVerifierNegativeCasesAndTimeouts(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate other rsa key: %v", err)
	}
	weakKey, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatalf("generate weak rsa key: %v", err)
	}

	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	const clientID = "cinema-client"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bad-jwks":
			_, _ = w.Write([]byte(`{"keys":[{"kty":"EC","kid":"ec-1"},{"kty":"RSA","kid":"weak","n":"` +
				base64.RawURLEncoding.EncodeToString(weakKey.PublicKey.N.Bytes()) +
				`","e":"AQAB"},{"kty":"RSA","kid":"even-e","n":"` +
				base64.RawURLEncoding.EncodeToString(key.PublicKey.N.Bytes()) +
				`","e":"Ag"}]}`))
		case "/status-500":
			w.WriteHeader(http.StatusInternalServerError)
		case "/slow":
			time.Sleep(150 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"keys": []map[string]string{buildJWK("kid-1", "RSA", &key.PublicKey)},
			})
		}
	}))
	defer srv.Close()

	var logBuf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	verifier := NewGoogleTokenVerifier(clientID, log, WithGoogleCertsURL(srv.URL), WithGoogleClock(func() time.Time { return now }), WithGoogleMinRefreshCooldown(0))

	// Unconfigured client ID.
	unconfigured := NewGoogleTokenVerifier("", log, WithGoogleCertsURL(srv.URL))
	if _, err := unconfigured.VerifyIDToken(context.Background(), "a.b.c"); err == nil || !strings.Contains(err.Error(), "GOOGLE_CLIENT_ID") {
		t.Fatalf("expected unconfigured GOOGLE_CLIENT_ID error, got %v", err)
	}

	// HS256 token signed with secret (algorithm confusion attack).
	hsTok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "s", "iss": "accounts.google.com", "aud": clientID, "email": "a@b.com", "email_verified": true, "exp": now.Add(time.Hour).Unix(),
	})
	hsTok.Header["kid"] = "kid-1"
	hsStr, _ := hsTok.SignedString([]byte("secret_key_for_alg_confusion_test_32b"))

	badSigTok := signRS256(t, otherKey, "kid-1", jwt.MapClaims{
		"sub": "s", "iss": "accounts.google.com", "aud": clientID, "email": "a@b.com", "email_verified": true, "exp": now.Add(time.Hour).Unix(),
	})

	cases := []struct {
		name  string
		token string
		want  string
	}{
		{"blank", "   ", "bắt buộc"},
		{"not_three_parts", "a.b", "không hợp lệ"},
		{"bad_header_b64", "!!!.b.c", "Không thể đọc thông tin"},
		{"missing_kid", signRS256(t, key, "", jwt.MapClaims{"exp": now.Add(time.Hour).Unix()}), "thiếu key id"},
		{"hs256_confusion", hsStr, "Xác thực Google token thất bại"},
		{"wrong_signature", badSigTok, "Xác thực Google token thất bại"},
		{"missing_exp", signRS256(t, key, "kid-1", jwt.MapClaims{"sub": "s", "iss": "accounts.google.com", "aud": clientID, "email": "a@b.com", "email_verified": true}), "Xác thực Google token thất bại"},
		{"expired", signRS256(t, key, "kid-1", jwt.MapClaims{"sub": "s", "iss": "accounts.google.com", "aud": clientID, "email": "a@b.com", "email_verified": true, "exp": now.Add(-time.Minute).Unix()}), "Xác thực Google token thất bại"},
		{"bad_issuer", signRS256(t, key, "kid-1", jwt.MapClaims{"sub": "s", "iss": "https://evil.example", "aud": clientID, "email": "a@b.com", "email_verified": true, "exp": now.Add(time.Hour).Unix()}), "issuer"},
		{"bad_audience", signRS256(t, key, "kid-1", jwt.MapClaims{"sub": "s", "iss": "accounts.google.com", "aud": "wrong-aud", "email": "a@b.com", "email_verified": true, "exp": now.Add(time.Hour).Unix()}), "audience"},
		{"email_not_verified_bool", signRS256(t, key, "kid-1", jwt.MapClaims{"sub": "s", "iss": "accounts.google.com", "aud": clientID, "email": "a@b.com", "email_verified": false, "exp": now.Add(time.Hour).Unix()}), "chưa xác thực email"},
		{"email_not_verified_str", signRS256(t, key, "kid-1", jwt.MapClaims{"sub": "s", "iss": "accounts.google.com", "aud": clientID, "email": "a@b.com", "email_verified": "false", "exp": now.Add(time.Hour).Unix()}), "chưa xác thực email"},
		{"blank_email", signRS256(t, key, "kid-1", jwt.MapClaims{"sub": "s", "iss": "accounts.google.com", "aud": clientID, "email": "  ", "email_verified": true, "exp": now.Add(time.Hour).Unix()}), "Không lấy được email"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := verifier.VerifyIDToken(context.Background(), tc.token)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got err=%v, want substring %q", err, tc.want)
			}
			// Raw token must never appear in logs.
			if len(tc.token) > 20 && strings.Contains(logBuf.String(), tc.token) {
				t.Fatalf("raw id_token leaked into logs")
			}
		})
	}

	// Non-RSA / weak 1024-bit / even-exponent JWKS rejected cleanly.
	badJWKS := NewGoogleTokenVerifier(clientID, log, WithGoogleCertsURL(srv.URL+"/bad-jwks"), WithGoogleClock(func() time.Time { return now }))
	tok := signRS256(t, key, "kid-1", jwt.MapClaims{"exp": now.Add(time.Hour).Unix()})
	if _, err := badJWKS.VerifyIDToken(context.Background(), tok); err == nil || !strings.Contains(err.Error(), "JWKS") {
		t.Fatalf("expected invalid JWKS error, got %v", err)
	}

	// Non-200 status.
	errJWKS := NewGoogleTokenVerifier(clientID, log, WithGoogleCertsURL(srv.URL+"/status-500"), WithGoogleClock(func() time.Time { return now }))
	if _, err := errJWKS.VerifyIDToken(context.Background(), tok); err == nil || !strings.Contains(err.Error(), "Không thể kết nối") {
		t.Fatalf("expected connection error on 500 JWKS, got %v", err)
	}

	// Timeout enforced.
	slowJWKS := NewGoogleTokenVerifier(
		clientID,
		log,
		WithGoogleCertsURL(srv.URL+"/slow"),
		WithGoogleHTTPClient(&http.Client{Timeout: 40 * time.Millisecond}),
		WithGoogleClock(func() time.Time { return now }),
	)
	if _, err := slowJWKS.VerifyIDToken(context.Background(), tok); err == nil || !strings.Contains(err.Error(), "Không thể kết nối") {
		t.Fatalf("expected timeout error on slow JWKS, got %v", err)
	}
}

func TestGoogleTokenVerifierWarmCacheDoesNotBlockOnRefresh(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey: %v", err)
	}
	now := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	clientID := "cinema-hub-client.apps.googleusercontent.com"

	refreshStarted := make(chan struct{})
	releaseRefresh := make(chan struct{})
	var hits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := hits.Add(1)
		if n >= 2 {
			close(refreshStarted)
			<-releaseRefresh
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]string{buildJWK("kid-1", "RSA", &key.PublicKey)},
		})
	}))
	defer srv.Close()

	verifier := NewGoogleTokenVerifier(
		clientID,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		WithGoogleCertsURL(srv.URL),
		WithGoogleClock(func() time.Time { return now }),
		WithGoogleMinRefreshCooldown(0),
	)

	warmTok := signRS256(t, key, "kid-1", jwt.MapClaims{
		"sub": "u1", "iss": "accounts.google.com", "aud": clientID,
		"email": "warm@example.com", "email_verified": true, "exp": now.Add(time.Hour).Unix(),
	})
	if _, err := verifier.VerifyIDToken(context.Background(), warmTok); err != nil {
		t.Fatalf("warm cache seed failed: %v", err)
	}

	unknownTok := signRS256(t, key, "kid-unknown", jwt.MapClaims{
		"sub": "u2", "iss": "accounts.google.com", "aud": clientID,
		"email": "cold@example.com", "email_verified": true, "exp": now.Add(time.Hour).Unix(),
	})
	done := make(chan error, 1)
	go func() {
		_, err := verifier.VerifyIDToken(context.Background(), unknownTok)
		done <- err
	}()

	<-refreshStarted
	warmDone := make(chan error, 1)
	go func() {
		_, err := verifier.VerifyIDToken(context.Background(), warmTok)
		warmDone <- err
	}()

	select {
	case err := <-warmDone:
		if err != nil {
			t.Fatalf("warm cache verification failed while refresh blocked: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		close(releaseRefresh)
		t.Fatal("warm cache hit blocked behind in-flight JWKS HTTP fetch (M-W2-2)")
	}

	close(releaseRefresh)
	if err := <-done; err == nil {
		t.Fatal("expected unknown kid error")
	}
}
