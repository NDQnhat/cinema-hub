package security

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAuthRateLimitExactWindowsAndPaths(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	mw := AuthRateLimit(AuthRateLimitConfig{
		TrustProxyHeaders: false,
		Window:            60 * time.Second,
		MaxBuckets:        100,
		BasePath:          "/api/v1",
		Now:               func() time.Time { return now },
	})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	cases := []struct {
		path  string
		limit int
	}{
		{"/api/v1/auth/login", 20},
		{"/api/v1/auth/google", 20},
		{"/api/v1/auth/register", 10},
		{"/api/v1/auth/register/send-otp", 10},
		{"/api/v1/auth/register/verify", 10},
		{"/api/v1/auth/forgot-password", 10},
		{"/api/v1/auth/forgot-password/verify-otp", 10},
		{"/api/v1/auth/reset-password", 10},
		{"/api/v1/auth/refresh", 30},
	}

	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			for i := range tc.limit {
				req := httptest.NewRequest(http.MethodPost, tc.path, nil)
				// Varying port AND spoofed X-Forwarded-For must NOT bypass bucket when TrustProxyHeaders=false.
				req.RemoteAddr = fmt.Sprintf("10.0.0.1:%d", 40000+i)
				req.Header.Set("X-Forwarded-For", fmt.Sprintf("203.0.113.%d", i))
				rec := httptest.NewRecorder()
				mw.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					t.Fatalf("req %d/%d got %d, want 200", i+1, tc.limit, rec.Code)
				}
			}

			// Limit+1 MUST return 429 with Retry-After: 60 and raw Java body format.
			reqOver := httptest.NewRequest(http.MethodPost, tc.path, nil)
			reqOver.RemoteAddr = "10.0.0.1:50000"
			reqOver.Header.Set("X-Forwarded-For", "198.51.100.99")
			recOver := httptest.NewRecorder()
			mw.ServeHTTP(recOver, reqOver)
			if recOver.Code != http.StatusTooManyRequests {
				t.Fatalf("over-limit got %d, want 429", recOver.Code)
			}
			if recOver.Header().Get("Retry-After") != "60" {
				t.Errorf("Retry-After = %q, want 60", recOver.Header().Get("Retry-After"))
			}
			var body map[string]any
			if err := json.Unmarshal(recOver.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal 429 body: %v", err)
			}
			if body["status"] != float64(429) || body["error"] != "Too Many Requests" ||
				body["message"] != "Too many authentication attempts, please try again later" || body["timestamp"] == "" {
				t.Fatalf("unexpected 429 body: %s", recOver.Body.String())
			}
		})
	}

	// Non-POST and /auth/logout are exempt.
	for _, r := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/api/v1/auth/login", nil),
		httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil),
	} {
		r.RemoteAddr = "10.0.0.1:1234"
		rec := httptest.NewRecorder()
		mw.ServeHTTP(rec, r)
		if rec.Code != http.StatusOK {
			t.Errorf("exempt request %s %s got %d, want 200", r.Method, r.URL.Path, rec.Code)
		}
	}

	// Inclusive expiry boundary: at +60s exact, oldest timestamps expire and requests pass again.
	now = now.Add(60 * time.Second)
	reqAfter := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", nil)
	reqAfter.RemoteAddr = "10.0.0.1:9999"
	recAfter := httptest.NewRecorder()
	mw.ServeHTTP(recAfter, reqAfter)
	if recAfter.Code != http.StatusOK {
		t.Fatalf("expected request allowed at exact window expiry boundary, got %d", recAfter.Code)
	}
}

func TestAuthRateLimitTrustProxyMaxBucketsAndConcurrency(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	mw := AuthRateLimit(AuthRateLimitConfig{
		TrustProxyHeaders: true,
		TrustProxyHops:    1,
		Window:            60 * time.Second,
		MaxBuckets:        3,
		BasePath:          "/api/v1",
		Now:               func() time.Time { return now },
	})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Spoofing leftmost X-Forwarded-For while rightmost (proxy-appended) IP is constant
	// MUST still hit HTTP 429 after 30 requests on /auth/refresh.
	var spoofOK, spoof429 int
	for i := range 35 {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
		req.RemoteAddr = "127.0.0.1:1234"
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("198.51.100.%d, 203.0.113.9", i))
		rec := httptest.NewRecorder()
		mw.ServeHTTP(rec, req)
		switch rec.Code {
		case http.StatusOK:
			spoofOK++
		case http.StatusTooManyRequests:
			spoof429++
		default:
			t.Fatalf("unexpected status %d", rec.Code)
		}
	}
	if spoofOK != 30 || spoof429 != 5 {
		t.Fatalf("expected leftmost XFF spoofing to be blocked (30 ok, 5 429), got ok=%d 429=%d", spoofOK, spoof429)
	}

	// Concurrent distinct rightmost IPs stay bounded safely.
	var okCount, tooManyCount, unexpectedCount atomic.Int64
	var wg sync.WaitGroup
	for g := range 10 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 20 {
				req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
				req.RemoteAddr = "127.0.0.1:1234"
				req.Header.Set("X-Forwarded-For", fmt.Sprintf("10.0.0.1, 203.0.113.%d", (id+i)%6))
				rec := httptest.NewRecorder()
				mw.ServeHTTP(rec, req)
				switch rec.Code {
				case http.StatusOK:
					okCount.Add(1)
				case http.StatusTooManyRequests:
					tooManyCount.Add(1)
				default:
					unexpectedCount.Add(1)
				}
			}
		}(g)
	}
	wg.Wait()
	if unexpectedCount.Load() != 0 {
		t.Fatalf("expected 0 unexpected HTTP statuses, got %d", unexpectedCount.Load())
	}
	if okCount.Load()+tooManyCount.Load() != 200 {
		t.Fatalf("expected 200 total responses, got ok=%d 429=%d", okCount.Load(), tooManyCount.Load())
	}
	if okCount.Load() == 0 {
		t.Fatal("expected at least some 200 OK responses")
	}
}
