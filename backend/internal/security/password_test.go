package security

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestBCryptEncoder(t *testing.T) {
	enc := NewBCryptEncoder(0)
	if enc.Cost != bcrypt.DefaultCost {
		t.Fatalf("default cost = %d, want %d", enc.Cost, bcrypt.DefaultCost)
	}

	hash, err := enc.Hash("P@ssword123")
	if err != nil {
		t.Fatalf("Hash failed: %v", err)
	}
	if !enc.Verify("P@ssword123", hash) {
		t.Fatal("Verify failed for valid password")
	}
	if enc.Verify("wrong", hash) {
		t.Fatal("Verify must fail for wrong password")
	}
	if enc.Verify("", hash) || enc.Verify("x", "") {
		t.Fatal("Verify must fail for blank input")
	}

	// Spring BCryptPasswordEncoder emits $2a$10$ hashes; verify compatibility directly.
	springStyle := strings.Replace(hash, "$2b$", "$2a$", 1)
	if !enc.Verify("P@ssword123", springStyle) {
		t.Fatal("Verify must accept Spring $2a$10$ bcrypt hashes")
	}

	// >72 bytes must return error cleanly.
	if _, err := enc.Hash(strings.Repeat("a", 73)); err == nil {
		t.Fatal("expected error for password > 72 bytes")
	}
}
