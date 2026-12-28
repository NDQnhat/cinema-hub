package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCORSAllowlistCredentialsAndCRLF(t *testing.T) {
	allowed := []string{
		"http://localhost:5173",
		"http://127.0.0.1:5173",
		"http://localhost:5174",
		"http://127.0.0.1:5174",
		"http://localhost:5175",
		"http://127.0.0.1:5175",
		"http://localhost:5176",
		"http://127.0.0.1:5176",
		"*", // must be ignored fail-closed alongside Allow-Credentials: true
	}

	h := CORS(allowed)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Every allowlisted origin echoed (never "*").
	for _, origin := range allowed[:8] {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/actuator/health", nil)
		req.Header.Set("Origin", origin)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Header().Get("Access-Control-Allow-Origin") != origin {
			t.Errorf("origin %s not echoed: got %q", origin, rec.Header().Get("Access-Control-Allow-Origin"))
		}
		if rec.Header().Get("Access-Control-Allow-Credentials") != "true" {
			t.Errorf("missing Allow-Credentials: true")
		}
		if rec.Header().Get("Access-Control-Expose-Headers") != "Authorization, Set-Cookie" {
			t.Errorf("unexpected Expose-Headers: %q", rec.Header().Get("Access-Control-Expose-Headers"))
		}
	}

	// Preflight allowed origin + CRLF sanitized.
	reqPre := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	reqPre.Header.Set("Origin", "http://localhost:5173")
	reqPre.Header.Set("Access-Control-Request-Method", "POST")
	reqPre.Header.Set("Access-Control-Request-Headers", "Content-Type\r\nX-Evil: 1")
	recPre := httptest.NewRecorder()
	h.ServeHTTP(recPre, reqPre)
	if recPre.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want 204", recPre.Code)
	}
	if strings.ContainsAny(recPre.Header().Get("Access-Control-Allow-Headers"), "\r\n") {
		t.Fatalf("CRLF leaked into Allow-Headers: %q", recPre.Header().Get("Access-Control-Allow-Headers"))
	}

	// Disallowed origin preflight fails closed with 403 and zero ACAO header.
	reqBad := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	reqBad.Header.Set("Origin", "https://evil.example")
	reqBad.Header.Set("Access-Control-Request-Method", "POST")
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusForbidden {
		t.Fatalf("disallowed preflight status = %d, want 403", recBad.Code)
	}
	if recBad.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("disallowed origin must not receive ACAO header")
	}
}
