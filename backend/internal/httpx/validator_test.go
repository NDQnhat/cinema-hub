package httpx

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateStructUsesSnakeCaseJSONTags(t *testing.T) {
	type sampleReq struct {
		FullName string `json:"full_name" validate:"required,min=3"`
		Email    string `json:"email" validate:"required,email"`
	}

	err := ValidateStruct(sampleReq{FullName: "ab", Email: "not-an-email"})
	if err == nil {
		t.Fatal("expected validation error")
	}
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T", err)
	}
	joined := strings.Join(ve.Errors, " | ")
	if !strings.Contains(joined, "full_name:") || !strings.Contains(joined, "email:") {
		t.Fatalf("expected snake_case field names in %q", joined)
	}

	if err := ValidateStruct(sampleReq{FullName: "Alice", Email: "alice@example.com"}); err != nil {
		t.Fatalf("unexpected error on valid struct: %v", err)
	}
}
