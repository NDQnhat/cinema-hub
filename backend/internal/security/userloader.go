package security

import (
	"context"
	"database/sql"
	"fmt"
)

const loadUserByEmailSQL = `
SELECT u.id, u.email, u.full_name, COALESCE(u.is_active = b'1', 0) AS is_active, r.slug, r.name
FROM users u
LEFT JOIN user_roles ur ON ur.user_id = u.id
LEFT JOIN roles r ON r.id = ur.role_id
WHERE u.email = ?
ORDER BY r.id ASC`

// SQLUserLoader loads users and their roles from MySQL avoiding BIT(1) scan failures.
type SQLUserLoader struct {
	db *sql.DB
}

// NewSQLUserLoader constructs a SQLUserLoader backed by db.
func NewSQLUserLoader(db *sql.DB) *SQLUserLoader {
	return &SQLUserLoader{db: db}
}

// LoadByEmail returns the user matching email with normalized roles, or (nil, nil) when not found.
func (l *SQLUserLoader) LoadByEmail(ctx context.Context, email string) (*AuthPrincipal, error) {
	if l == nil || l.db == nil {
		return nil, fmt.Errorf("user loader database is nil")
	}
	rows, err := l.db.QueryContext(ctx, loadUserByEmailSQL, email)
	if err != nil {
		return nil, fmt.Errorf("query user by email: %w", err)
	}
	defer rows.Close()

	var (
		principal *AuthPrincipal
		seenRoles = make(map[string]struct{})
	)
	for rows.Next() {
		var (
			id       int64
			uEmail   string
			fullName string
			isActive int64
			slug     sql.NullString
			name     sql.NullString
		)
		if err := rows.Scan(&id, &uEmail, &fullName, &isActive, &slug, &name); err != nil {
			return nil, fmt.Errorf("scan user row: %w", err)
		}
		if principal == nil {
			principal = &AuthPrincipal{
				ID:       id,
				Email:    uEmail,
				FullName: fullName,
				Roles:    make([]string, 0),
				Active:   isActive != 0,
			}
		}
		role := NormalizeRole(slug.String, name.String)
		if role != "" {
			if _, exists := seenRoles[role]; !exists {
				seenRoles[role] = struct{}{}
				principal.Roles = append(principal.Roles, role)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user rows: %w", err)
	}
	return principal, nil
}
