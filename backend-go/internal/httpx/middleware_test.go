package httpx

import (
	"bytes"
	"compress/gzip"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestIDSanitizationAndLoggerNoSecretLeak(t *testing.T) {
	var logBuf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&logBuf, nil))

	h := RequestID(Logger(log)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if RequestIDFromContext(r.Context()) == "" {
			t.Error("expected request ID in context")
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("ok"))
	})))

	// Valid header echoed.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"password":"secret-password"}`))
	req.Header.Set(HeaderRequestID, "trace-abc-123")
	req.Header.Set("Authorization", "Bearer top-secret-token")
	req.Header.Set("Cookie", "refresh_token=super-secret-cookie")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if got := rec.Header().Get(HeaderRequestID); got != "trace-abc-123" {
		t.Errorf("X-Request-Id = %q, want trace-abc-123", got)
	}
	logged := logBuf.String()
	for _, secret := range []string{"secret-password", "top-secret-token", "super-secret-cookie"} {
		if strings.Contains(logged, secret) {
			t.Fatalf("logger leaked secret %q: %s", secret, logged)
		}
	}

	// Control char header replaced with UUID v4.
	reqBad := httptest.NewRequest(http.MethodGet, "/test", nil)
	reqBad.Header.Set(HeaderRequestID, "bad\r\ninjected")
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, reqBad)
	got := recBad.Header().Get(HeaderRequestID)
	if strings.Contains(got, "bad") || len(got) != 36 {
		t.Errorf("expected sanitized UUID v4, got %q", got)
	}
}

func TestSecurityHeadersNoCacheAndRecoverer(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := RequestID(Recoverer(silent)(SecurityHeaders(NoCacheAPI(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/panic" {
			panic("unexpected crash")
		}
		w.WriteHeader(http.StatusOK)
	})))))

	recGet := httptest.NewRecorder()
	h.ServeHTTP(recGet, httptest.NewRequest(http.MethodGet, "/ok", nil))
	if recGet.Header().Get("X-Content-Type-Options") != "nosniff" ||
		recGet.Header().Get("X-Frame-Options") != "DENY" ||
		recGet.Header().Get("Referrer-Policy") != "strict-origin-when-cross-origin" {
		t.Fatalf("missing security headers: %v", recGet.Header())
	}
	if recGet.Header().Get("Cache-Control") != "no-store, no-cache, must-revalidate, max-age=0" ||
		recGet.Header().Get("Pragma") != "no-cache" {
		t.Fatalf("missing NoCache headers on GET: %v", recGet.Header())
	}

	recPost := httptest.NewRecorder()
	h.ServeHTTP(recPost, httptest.NewRequest(http.MethodPost, "/ok", nil))
	if recPost.Header().Get("Cache-Control") != "" {
		t.Errorf("NoCache headers must apply only to GET, got %q", recPost.Header().Get("Cache-Control"))
	}

	recPanic := httptest.NewRecorder()
	h.ServeHTTP(recPanic, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if recPanic.Code != http.StatusInternalServerError {
		t.Fatalf("panic status = %d, want 500", recPanic.Code)
	}
	if !strings.Contains(recPanic.Body.String(), `"message":"Internal server error"`) {
		t.Errorf("unexpected panic body: %s", recPanic.Body.String())
	}
}

func TestCompressJSONAndSkipSSE(t *testing.T) {
	h := Compress(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sse" {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("data: hello\n\n"))
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		_, _ = w.Write([]byte(`{"hello":"world","pad":"` + strings.Repeat("a", 200) + `"}`))
	}))

	req := httptest.NewRequest(http.MethodGet, "/json", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected gzip Content-Encoding, got %q", rec.Header().Get("Content-Encoding"))
	}
	gr, err := gzip.NewReader(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	plain, _ := io.ReadAll(gr)
	_ = gr.Close()
	if !strings.Contains(string(plain), `"hello":"world"`) {
		t.Errorf("decompressed body unexpected: %s", string(plain))
	}

	reqSSE := httptest.NewRequest(http.MethodGet, "/sse", nil)
	reqSSE.Header.Set("Accept-Encoding", "gzip")
	recSSE := httptest.NewRecorder()
	h.ServeHTTP(recSSE, reqSSE)
	if recSSE.Header().Get("Content-Encoding") != "" {
		t.Fatalf("SSE must NOT be gzip compressed, got %q", recSSE.Header().Get("Content-Encoding"))
	}
	if recSSE.Body.String() != "data: hello\n\n" {
		t.Errorf("SSE body corrupted: %q", recSSE.Body.String())
	}
}
