package httpx

import (
	"net/http"
	"strings"
)

const (
	corsAllowMethods   = "GET, POST, PUT, PATCH, DELETE, OPTIONS"
	corsExposeHeaders  = "Authorization, Set-Cookie"
	corsDefaultHeaders = "Content-Type, Authorization, X-Request-Id"
	corsMaxAge         = "3600"
)

// CORS mirrors SecurityConfig.java:56-76 verbatim: exact origin allowlist,
// Allow-Credentials: true (never echoing "*"), Exposed Authorization & Set-Cookie,
// Max-Age 3600s, fail-closed 403 on disallowed preflight requests.
func CORS(allowedOrigins []string) func(http.Handler) http.Handler {
	allowlist := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" && trimmed != "*" {
			allowlist[trimmed] = struct{}{}
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := strings.TrimSpace(r.Header.Get("Origin"))
			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}

			w.Header().Add("Vary", "Origin")
			isPreflight := r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""

			if _, ok := allowlist[origin]; !ok {
				if isPreflight {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				next.ServeHTTP(w, r)
				return
			}

			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Set("Access-Control-Expose-Headers", corsExposeHeaders)

			if isPreflight {
				w.Header().Add("Vary", "Access-Control-Request-Method")
				w.Header().Add("Vary", "Access-Control-Request-Headers")
				h.Set("Access-Control-Allow-Methods", corsAllowMethods)
				h.Set("Access-Control-Max-Age", corsMaxAge)
				reqHeaders := sanitizeCORSHeaders(r.Header.Get("Access-Control-Request-Headers"))
				if reqHeaders == "" {
					reqHeaders = corsDefaultHeaders
				}
				h.Set("Access-Control-Allow-Headers", reqHeaders)
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func sanitizeCORSHeaders(raw string) string {
	raw = strings.ReplaceAll(raw, "\r", "")
	raw = strings.ReplaceAll(raw, "\n", "")
	return strings.TrimSpace(raw)
}
