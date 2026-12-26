package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
)

// MaxJSONBodyBytes caps JSON request bodies at 1 MiB.
const MaxJSONBodyBytes = 1 << 20

// DecodeJSON reads and parses a single JSON value from r.Body into dst.
// Unknown fields are tolerated to match Jackson FAIL_ON_UNKNOWN_PROPERTIES=false,
// while empty bodies, malformed JSON, oversized bodies, and trailing tokens return *BadRequestBodyError.
func DecodeJSON(r *http.Request, dst any) error {
	if r == nil || r.Body == nil {
		return &BadRequestBodyError{Cause: errors.New("empty request body")}
	}
	return DecodeJSONWithWriter(nil, r, dst)
}

// DecodeJSONWithWriter decodes JSON enforcing MaxJSONBodyBytes via http.MaxBytesReader.
func DecodeJSONWithWriter(w http.ResponseWriter, r *http.Request, dst any) error {
	if r == nil || r.Body == nil {
		return &BadRequestBodyError{Cause: errors.New("empty request body")}
	}
	limited := http.MaxBytesReader(w, r.Body, MaxJSONBodyBytes)
	dec := json.NewDecoder(limited)
	if err := dec.Decode(dst); err != nil {
		return &BadRequestBodyError{Cause: err}
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return &BadRequestBodyError{Cause: errors.New("unexpected trailing JSON content")}
		}
		return &BadRequestBodyError{Cause: err}
	}
	return nil
}

// WriteJSON marshals payload before writing headers so encoding failures never leave a partial 200.
func WriteJSON(w http.ResponseWriter, status int, payload any) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		slog.Error("Failed to marshal JSON response", "error", err)
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"success":false,"message":"Internal server error"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	_, _ = w.Write(encoded)
}
