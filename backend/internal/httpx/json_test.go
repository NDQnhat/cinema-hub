package httpx

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeJSONBehavior(t *testing.T) {
	type dto struct {
		Name string `json:"name"`
	}

	// Unknown fields tolerated (Jackson default).
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"ok","extra":123}`))
	var d dto
	if err := DecodeJSON(req, &d); err != nil || d.Name != "ok" {
		t.Fatalf("expected unknown fields tolerated, got d=%+v err=%v", d, err)
	}

	// Trailing garbage rejected.
	reqTrail := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"ok"}{"bad":1}`))
	if err := DecodeJSON(reqTrail, &d); err == nil {
		t.Fatal("expected trailing JSON error")
	}

	// Empty body rejected.
	reqEmpty := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(``))
	var be *BadRequestBodyError
	if err := DecodeJSON(reqEmpty, &d); !errors.As(err, &be) {
		t.Fatalf("expected *BadRequestBodyError for empty body, got %v", err)
	}

	// Oversized (> 1 MiB) rejected.
	big := `{"name":"` + strings.Repeat("a", MaxJSONBodyBytes+10) + `"}`
	reqBig := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(big))
	if err := DecodeJSON(reqBig, &d); !errors.As(err, &be) {
		t.Fatalf("expected *BadRequestBodyError for oversized body, got %v", err)
	}
}
