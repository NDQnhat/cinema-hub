package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"cinema-hub-backend-go/internal/domain"

	"github.com/go-sql-driver/mysql"
)

func TestWriteErrorAll18Mappings(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	previewID := int64(7)
	preview := domain.NewSoftDeletePreviewResponse("HALL", &previewID, "Hall A", 1, 20, nil, nil)

	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantMsg    string
		wantCode   string
		hasCode    bool
		wantErrLen int
		hasData    bool
	}{
		{"validation", &ValidationError{Errors: []string{"email: required"}}, 400, "Dữ liệu không hợp lệ", "VALIDATION_ERROR", true, 1, false},
		{"constraint", &ConstraintViolationError{Errors: []string{"id: min"}}, 400, "Dữ liệu không hợp lệ", "VALIDATION_ERROR", true, 1, false},
		{"bad_body", &BadRequestBodyError{Cause: errors.New("eof")}, 400, "Dữ liệu gửi lên không đúng định dạng", "INVALID_REQUEST_BODY", true, 1, false},
		{"missing_param", &MissingParamError{Param: "movie_id"}, 400, "Thiếu tham số bắt buộc", "MISSING_PARAMETER", true, 1, false},
		{"bad_creds", domain.NewInvalidCredentialsError(""), 401, "Email hoặc mật khẩu không đúng", "INVALID_CREDENTIALS", true, 0, false},
		{"disabled", domain.NewAccountDisabledError("Tài khoản bị khóa"), 403, "Tài khoản bị khóa", "ACCOUNT_DISABLED", true, 0, false},
		{"unauth_default", domain.NewUnauthorizedException(""), 401, "Không thể xác thực tài khoản", "AUTHENTICATION_FAILED", true, 0, false},
		{"not_found", domain.NewResourceNotFoundException("Not found"), 404, "Not found", "", false, 0, false},
		{"conflict", domain.NewConflictException("Already exists"), 409, "Already exists", "", false, 0, false},
		{"too_many", domain.NewTooManyRequestsException("Too many"), 429, "Too many", "TOO_MANY_REQUESTS", true, 0, false},
		{"method_val_empty", &MethodParamValidationError{}, 400, "Dữ liệu không hợp lệ", "VALIDATION_ERROR", true, 1, false},
		{"access_denied", domain.NewAccessDeniedError(""), 403, "Access denied", "ACCESS_DENIED", true, 0, false},
		{"forbidden", domain.NewForbiddenException("IDOR denied"), 403, "IDOR denied", "", false, 0, false},
		{"business", domain.NewBusinessException("Invalid state"), 400, "Invalid state", "", false, 0, false},
		{"soft_delete", domain.NewSoftDeleteBlockedException("Blocked", preview), 409, "Blocked", "SOFT_DELETE_BLOCKED", true, 0, true},
		{"mysql_1451", &mysql.MySQLError{Number: 1451}, 400, "Cannot complete request because related data still exists.", "", false, 0, false},
		{"mysql_1452", &mysql.MySQLError{Number: 1452}, 400, "Cannot complete request because related data still exists.", "", false, 0, false},
		{"mysql_1062", &mysql.MySQLError{Number: 1062}, 400, "Cannot complete request because related data still exists.", "", false, 0, false},
		{"mysql_1048", &mysql.MySQLError{Number: 1048}, 400, "Cannot complete request because related data still exists.", "", false, 0, false},
		{"mysql_1406", &mysql.MySQLError{Number: 1406}, 400, "Cannot complete request because related data still exists.", "", false, 0, false},
		{"mysql_1264", &mysql.MySQLError{Number: 1264}, 400, "Cannot complete request because related data still exists.", "", false, 0, false},
		{"generic_500", errors.New("secret sql error"), 500, "Internal server error", "", false, 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
			req = req.WithContext(ContextWithRequestID(req.Context(), "req-123"))
			rec := httptest.NewRecorder()

			WriteError(rec, req, silent, tc.err)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tc.wantStatus, rec.Body.String())
			}

			var raw map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if raw["success"] != false {
				t.Errorf("success = %v, want false", raw["success"])
			}
			if raw["message"] != tc.wantMsg {
				t.Errorf("message = %q, want %q", raw["message"], tc.wantMsg)
			}
			if tc.hasCode {
				if raw["code"] != tc.wantCode {
					t.Errorf("code = %v, want %q", raw["code"], tc.wantCode)
				}
			} else if _, exists := raw["code"]; exists {
				t.Errorf("expected code omitted, got %v", raw["code"])
			}
			if tc.wantErrLen > 0 {
				errs, ok := raw["errors"].([]any)
				if !ok || len(errs) != tc.wantErrLen {
					t.Errorf("errors = %v, want len %d", raw["errors"], tc.wantErrLen)
				}
			}
			if tc.hasData {
				if _, ok := raw["data"]; !ok {
					t.Errorf("expected data field in %s", rec.Body.String())
				}
			}
			if raw["error_id"] != "req-123" {
				t.Errorf("error_id = %v, want req-123", raw["error_id"])
			}
			if raw["timestamp"] == "" || raw["timestamp"] == nil {
				t.Errorf("missing ISO-8601 timestamp in %s", rec.Body.String())
			}
		})
	}
}

func TestWriteNotFoundExactASCIIMessage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	req = req.WithContext(ContextWithRequestID(req.Context(), "rid-404"))
	rec := httptest.NewRecorder()

	WriteNotFound(rec, req, "/missing")
	if rec.Code != 404 {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	var resp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	want := "Endpoint khong ton tai. Vui long kiem tra dung context path /api/v1."
	if resp["message"] != want || resp["code"] != "NOT_FOUND" {
		t.Fatalf("unexpected 404 body: %s", rec.Body.String())
	}
}
