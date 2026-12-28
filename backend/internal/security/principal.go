package security

import (
	"context"
	"strings"
)

type principalCtxKey struct{}

// AuthPrincipal represents an authenticated active user and their normalized ROLE_* authorities.
type AuthPrincipal struct {
	ID       int64
	Email    string
	FullName string
	Roles    []string
	Active   bool
}

// UserLoader fetches an AuthPrincipal by email (mirroring UserRepository.findByEmailWithRoles).
type UserLoader interface {
	LoadByEmail(ctx context.Context, email string) (*AuthPrincipal, error)
}

// NormalizeRole matches CustomUserDetails role normalization:
// prefers slug over name, trims, uppercases, and prefixes "ROLE_" if missing.
func NormalizeRole(slug, name string) string {
	raw := strings.TrimSpace(slug)
	if raw == "" {
		raw = strings.TrimSpace(name)
	}
	if raw == "" {
		return ""
	}
	upper := strings.ToUpper(raw)
	if !strings.HasPrefix(upper, "ROLE_") {
		return "ROLE_" + upper
	}
	return upper
}

// HasRole checks whether the principal possesses role (accepting either "ADMIN" or "ROLE_ADMIN").
func (p *AuthPrincipal) HasRole(role string) bool {
	if p == nil || !p.Active {
		return false
	}
	want := NormalizeRole(role, "")
	if want == "" {
		return false
	}
	for _, r := range p.Roles {
		if NormalizeRole(r, "") == want {
			return true
		}
	}
	return false
}

// HasAnyRole returns true if the principal possesses at least one of roles.
func (p *AuthPrincipal) HasAnyRole(roles ...string) bool {
	for _, r := range roles {
		if p.HasRole(r) {
			return true
		}
	}
	return false
}

// ContextWithPrincipal stores p on ctx.
func ContextWithPrincipal(ctx context.Context, p *AuthPrincipal) context.Context {
	return context.WithValue(ctx, principalCtxKey{}, p)
}

// PrincipalFromContext retrieves the active AuthPrincipal from ctx, if present.
func PrincipalFromContext(ctx context.Context) *AuthPrincipal {
	if ctx == nil {
		return nil
	}
	p, _ := ctx.Value(principalCtxKey{}).(*AuthPrincipal)
	return p
}
