package security

import (
	"encoding/json"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultRateLimitWindow     = 60 * time.Second
	DefaultRateLimitMaxBuckets = 10_000
	DefaultAPIBasePath         = "/api/v1"
)

// AuthRateLimitConfig configures AuthRateLimit middleware mirroring AuthRateLimitFilter.java.
type AuthRateLimitConfig struct {
	TrustProxyHeaders bool
	TrustProxyHops    int
	Window            time.Duration
	MaxBuckets        int
	BasePath          string
	Now               func() time.Time
}

type rateLimitBucket struct {
	timestamps []time.Time
	lastSeen   time.Time
}

type rateLimitResponse struct {
	Status    int    `json:"status"`
	Error     string `json:"error"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

// AuthRateLimit enforces per-IP POST-only sliding-window limits matching AuthRateLimitFilter.java:
//   - 20 / 60s: /auth/login, /auth/google
//   - 10 / 60s: /auth/register, /auth/register/send-otp, /auth/register/verify,
//     /auth/forgot-password, /auth/forgot-password/verify-otp, /auth/reset-password
//   - 30 / 60s: /auth/refresh
func AuthRateLimit(cfg AuthRateLimitConfig) func(http.Handler) http.Handler {
	window := cfg.Window
	if window <= 0 {
		window = DefaultRateLimitWindow
	}
	maxBuckets := cfg.MaxBuckets
	if maxBuckets <= 0 {
		maxBuckets = DefaultRateLimitMaxBuckets
	}
	basePath := cfg.BasePath
	if basePath == "" {
		basePath = DefaultAPIBasePath
	}
	basePath = strings.TrimRight(basePath, "/")
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	retryAfterSec := strconv.Itoa(int(window.Seconds()))
	if window.Seconds() < 1 {
		retryAfterSec = "1"
	}

	var (
		mu      sync.Mutex
		buckets = make(map[string]*rateLimitBucket)
	)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			relPath := stripBasePath(r.URL.Path, basePath)
			limit := resolveAuthRateLimit(r.Method, relPath)
			if limit <= 0 {
				next.ServeHTTP(w, r)
				return
			}

			clientIP := extractClientIP(r, cfg.TrustProxyHeaders, cfg.TrustProxyHops)
			key := clientIP + "|" + relPath
			now := nowFn()

			mu.Lock()
			// Evict expired entries when reaching capacity so memory remains strictly bounded.
			bucket, exists := buckets[key]
			if !exists && len(buckets) >= maxBuckets {
				pruneExpiredBuckets(buckets, now, window)
				if len(buckets) >= maxBuckets {
					evictOldestBucket(buckets)
				}
			}
			if bucket == nil {
				bucket = &rateLimitBucket{}
				buckets[key] = bucket
			}
			evictExpiredTimestamps(bucket, now, window)
			bucket.lastSeen = now

			var allowed bool
			if len(bucket.timestamps) < limit {
				bucket.timestamps = append(bucket.timestamps, now)
				allowed = true
			}
			mu.Unlock()

			if !allowed {
				payload, _ := json.Marshal(rateLimitResponse{
					Status:    http.StatusTooManyRequests,
					Error:     "Too Many Requests",
					Message:   "Too many authentication attempts, please try again later",
					Timestamp: now.UTC().Format(time.RFC3339Nano),
				})
				w.Header().Set("Content-Type", "application/json; charset=UTF-8")
				w.Header().Set("Retry-After", retryAfterSec)
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write(payload)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func resolveAuthRateLimit(method, path string) int {
	if !strings.EqualFold(method, http.MethodPost) {
		return -1
	}
	switch path {
	case "/auth/login", "/auth/google":
		return 20
	case "/auth/register",
		"/auth/register/send-otp",
		"/auth/register/verify",
		"/auth/forgot-password",
		"/auth/forgot-password/verify-otp",
		"/auth/reset-password",
		"/auth/change-password":
		return 10
	case "/auth/refresh":
		return 30
	default:
		return -1
	}
}

func stripBasePath(path, basePath string) string {
	if basePath == "" {
		return path
	}
	if strings.HasPrefix(path, basePath+"/") {
		return strings.TrimPrefix(path, basePath)
	}
	if path == basePath {
		return "/"
	}
	return path
}

func extractClientIP(r *http.Request, trustProxy bool, hops int) string {
	remote := remoteHostIP(r.RemoteAddr)
	if !trustProxy {
		return remote
	}
	if hops <= 0 {
		hops = 1
	}
	values := r.Header.Values("X-Forwarded-For")
	if len(values) == 0 {
		return remote
	}
	var chain []string
	for _, raw := range values {
		for _, part := range strings.Split(raw, ",") {
			candidate := strings.TrimSpace(part)
			if candidate != "" {
				chain = append(chain, candidate)
			}
		}
	}
	if len(chain) < hops {
		return remote
	}
	picked := chain[len(chain)-hops]
	addr, err := netip.ParseAddr(picked)
	if err != nil {
		return remote
	}
	return normalizeRateLimitIP(addr)
}

func normalizeRateLimitIP(addr netip.Addr) string {
	addr = addr.Unmap()
	if addr.Is6() {
		return netip.PrefixFrom(addr, 64).Masked().String()
	}
	return addr.String()
}

func remoteHostIP(remoteAddr string) string {
	raw := strings.TrimSpace(remoteAddr)
	if host, _, err := net.SplitHostPort(raw); err == nil && host != "" {
		return host
	}
	return raw
}

func evictExpiredTimestamps(b *rateLimitBucket, now time.Time, window time.Duration) {
	threshold := now.Add(-window)
	keep := 0
	for keep < len(b.timestamps) && !b.timestamps[keep].After(threshold) {
		keep++
	}
	if keep > 0 {
		// Copy remaining slice forward to release old backing references.
		n := copy(b.timestamps, b.timestamps[keep:])
		b.timestamps = b.timestamps[:n]
	}
}

func pruneExpiredBuckets(buckets map[string]*rateLimitBucket, now time.Time, window time.Duration) {
	for k, b := range buckets {
		evictExpiredTimestamps(b, now, window)
		if len(b.timestamps) == 0 {
			delete(buckets, k)
		}
	}
}

func evictOldestBucket(buckets map[string]*rateLimitBucket) {
	var oldestKey string
	var oldestTime time.Time
	first := true
	for k, b := range buckets {
		if first || b.lastSeen.Before(oldestTime) {
			oldestKey = k
			oldestTime = b.lastSeen
			first = false
		}
	}
	if !first {
		delete(buckets, oldestKey)
	}
}
