package security

import (
	"log/slog"
	"net/http"
	"strings"
)

// OptionalAuth mirrors JwtAuthFilter.java:33-53.
// If an Authorization Bearer ACCESS token is valid and belongs to an active user,
// attaches *AuthPrincipal to the request context. Otherwise leaves principal unset
// and continues the chain (never short-circuiting public routes).
func OptionalAuth(jwtSvc *JWTService, loader UserLoader, log *slog.Logger) func(http.Handler) http.Handler {
	if log == nil {
		log = slog.Default()
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := extractBearerToken(r.Header.Get("Authorization"))
			if token == "" || jwtSvc == nil || loader == nil {
				next.ServeHTTP(w, r)
				return
			}

			claims, err := jwtSvc.ParseAccessToken(token)
			if err != nil {
				log.Warn("Rejected JWT in OptionalAuth", "reason", err.Error())
				next.ServeHTTP(w, r)
				return
			}

			principal, err := loader.LoadByEmail(r.Context(), claims.Subject)
			if err != nil {
				log.Error("Failed to load user for authenticated JWT", "error", err)
				next.ServeHTTP(w, r)
				return
			}
			if principal == nil || !principal.Active {
				next.ServeHTTP(w, r)
				return
			}

			next.ServeHTTP(w, r.WithContext(ContextWithPrincipal(r.Context(), principal)))
		})
	}
}

// RequireAuth fails closed with HTTP 401 when no active AuthPrincipal is present.
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := PrincipalFromContext(r.Context())
		if p == nil || !p.Active {
			WriteAuthEntryPoint(w, r, "Authentication required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireRole fails closed with HTTP 401 (unauthenticated) or 403 (missing role).
func RequireRole(role string) func(http.Handler) http.Handler {
	return RequireAnyRole(role)
}

// RequireAnyRole fails closed with HTTP 401 (unauthenticated) or 403 (none of roles present).
func RequireAnyRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := PrincipalFromContext(r.Context())
			if p == nil || !p.Active {
				WriteAuthEntryPoint(w, r, "Authentication required")
				return
			}
			if !p.HasAnyRole(roles...) {
				WriteAccessDenied(w, r, "Access denied")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func extractBearerToken(header string) string {
	trimmed := strings.TrimSpace(header)
	if len(trimmed) < 7 {
		return ""
	}
	if !strings.EqualFold(trimmed[:7], "Bearer ") {
		return ""
	}
	return strings.TrimSpace(trimmed[7:])
}
