package security

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// PasswordEncoder abstracts password hashing and verification.
type PasswordEncoder interface {
	Hash(raw string) (string, error)
	Verify(raw, hashed string) bool
}

// BCryptEncoder wraps golang.org/x/crypto/bcrypt with default cost 10
// matching Spring BCryptPasswordEncoder() ($2a$10$ hashes verify directly).
type BCryptEncoder struct {
	Cost int
}

// NewBCryptEncoder returns a BCryptEncoder using cost (defaults to bcrypt.DefaultCost = 10 when <= 0).
func NewBCryptEncoder(cost int) *BCryptEncoder {
	if cost <= 0 {
		cost = bcrypt.DefaultCost
	}
	return &BCryptEncoder{Cost: cost}
}

// Hash encodes raw using bcrypt; passwords exceeding 72 bytes return bcrypt.ErrPasswordTooLong.
func (e *BCryptEncoder) Hash(raw string) (string, error) {
	cost := e.Cost
	if cost <= 0 {
		cost = bcrypt.DefaultCost
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(raw), cost)
	if err != nil {
		return "", fmt.Errorf("bcrypt hash failed: %w", err)
	}
	return string(hash), nil
}

// Verify returns true iff raw matches the bcrypt hash. Never panics or logs secrets.
func (e *BCryptEncoder) Verify(raw, hashed string) bool {
	if raw == "" || hashed == "" {
		return false
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(raw)); err != nil {
		return false
	}
	return true
}
