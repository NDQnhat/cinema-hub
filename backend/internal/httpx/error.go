package httpx

import (
	"errors"
	"log/slog"
	"net/http"

	"cinema-hub-backend-go/internal/domain"

	"github.com/go-sql-driver/mysql"
)

// ValidationError mirrors MethodArgumentNotValidException (HTTP 400, VALIDATION_ERROR).
type ValidationError struct {
	Errors []string
}

func (e *ValidationError) Error() string {
	return "Dữ liệu không hợp lệ"
}

// ConstraintViolationError mirrors ConstraintViolationException (HTTP 400, VALIDATION_ERROR).
type ConstraintViolationError struct {
	Errors []string
}

func (e *ConstraintViolationError) Error() string {
	return "Dữ liệu không hợp lệ"
}

// BadRequestBodyError mirrors HttpMessageNotReadableException (HTTP 400, INVALID_REQUEST_BODY).
type BadRequestBodyError struct {
	Cause error
}

func (e *BadRequestBodyError) Error() string {
	if e.Cause != nil {
		return e.Cause.Error()
	}
	return "Request body không hợp lệ"
}

func (e *BadRequestBodyError) Unwrap() error {
	return e.Cause
}

// MissingParamError mirrors MissingServletRequestParameterException (HTTP 400, MISSING_PARAMETER).
type MissingParamError struct {
	Param string
}

func (e *MissingParamError) Error() string {
	return e.Param + ": parameter is required"
}

// MethodParamValidationError mirrors HandlerMethodValidationException (HTTP 400, VALIDATION_ERROR).
type MethodParamValidationError struct {
	Errors []string
}

func (e *MethodParamValidationError) Error() string {
	return "Dữ liệu không hợp lệ"
}

// WriteError maps errors to exact HTTP status codes and ErrorResponse envelopes matching GlobalExceptionHandler.java.
func WriteError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	if err == nil {
		return
	}
	if log == nil {
		log = slog.Default()
	}
	reqID := RequestIDFromContext(r.Context())

	var (
		valErr       *ValidationError
		cvErr        *ConstraintViolationError
		bodyErr      *BadRequestBodyError
		missingErr   *MissingParamError
		methodValErr *MethodParamValidationError
		badCredsErr  *domain.InvalidCredentialsError
		disabledErr  *domain.AccountDisabledError
		unauthErr    *domain.UnauthorizedException
		notFoundErr  *domain.ResourceNotFoundException
		conflictErr  *domain.ConflictException
		tooManyErr   *domain.TooManyRequestsException
		accessErr    *domain.AccessDeniedError
		forbiddenErr *domain.ForbiddenException
		businessErr  *domain.BusinessException
		softDelErr   *domain.SoftDeleteBlockedException
		mysqlErr     *mysql.MySQLError
	)

	switch {
	case errors.As(err, &valErr):
		log.Warn("Validation failed", "request_id", reqID, "errors", valErr.Errors)
		writeErrorBody(w, http.StatusBadRequest, "Dữ liệu không hợp lệ", "VALIDATION_ERROR", valErr.Errors, nil, reqID)

	case errors.As(err, &cvErr):
		log.Warn("Constraint validation failed", "request_id", reqID, "errors", cvErr.Errors)
		writeErrorBody(w, http.StatusBadRequest, "Dữ liệu không hợp lệ", "VALIDATION_ERROR", cvErr.Errors, nil, reqID)

	case errors.As(err, &bodyErr):
		log.Warn("Malformed request body", "request_id", reqID, "error", bodyErr.Error())
		writeErrorBody(w, http.StatusBadRequest, "Dữ liệu gửi lên không đúng định dạng", "INVALID_REQUEST_BODY", []string{"Request body không hợp lệ"}, nil, reqID)

	case errors.As(err, &missingErr):
		msg := missingErr.Param + ": parameter is required"
		log.Warn("Missing request parameter", "request_id", reqID, "error", msg)
		writeErrorBody(w, http.StatusBadRequest, "Thiếu tham số bắt buộc", "MISSING_PARAMETER", []string{msg}, nil, reqID)

	case errors.As(err, &badCredsErr):
		writeErrorBody(w, http.StatusUnauthorized, "Email hoặc mật khẩu không đúng", "INVALID_CREDENTIALS", nil, nil, reqID)

	case errors.As(err, &disabledErr):
		writeErrorBody(w, http.StatusForbidden, disabledErr.Message, "ACCOUNT_DISABLED", nil, nil, reqID)

	case errors.As(err, &unauthErr):
		msg := unauthErr.Message
		if msg == "" {
			msg = "Không thể xác thực tài khoản"
		}
		writeErrorBody(w, http.StatusUnauthorized, msg, "AUTHENTICATION_FAILED", nil, nil, reqID)

	case errors.As(err, &notFoundErr):
		log.Warn("ResourceNotFoundException occurred", "request_id", reqID, "message", notFoundErr.Message)
		writeErrorBody(w, http.StatusNotFound, notFoundErr.Message, "", nil, nil, reqID)

	case errors.As(err, &conflictErr):
		log.Warn("ConflictException occurred", "request_id", reqID, "message", conflictErr.Message)
		writeErrorBody(w, http.StatusConflict, conflictErr.Message, "", nil, nil, reqID)

	case errors.As(err, &tooManyErr):
		log.Warn("Rate/lockout limit triggered", "request_id", reqID, "message", tooManyErr.Message)
		writeErrorBody(w, http.StatusTooManyRequests, tooManyErr.Message, "TOO_MANY_REQUESTS", nil, nil, reqID)

	case errors.As(err, &methodValErr):
		errs := methodValErr.Errors
		if len(errs) == 0 {
			errs = []string{"Invalid parameter"}
		}
		log.Warn("Method parameter validation failed", "request_id", reqID, "errors", errs)
		writeErrorBody(w, http.StatusBadRequest, "Dữ liệu không hợp lệ", "VALIDATION_ERROR", errs, nil, reqID)

	case errors.As(err, &accessErr):
		msg := accessErr.Message
		if msg == "" {
			msg = "Access denied"
		}
		log.Warn("Access denied", "request_id", reqID, "message", msg)
		writeErrorBody(w, http.StatusForbidden, msg, "ACCESS_DENIED", nil, nil, reqID)

	case errors.As(err, &forbiddenErr):
		log.Warn("ForbiddenException occurred", "request_id", reqID, "message", forbiddenErr.Message)
		writeErrorBody(w, http.StatusForbidden, forbiddenErr.Message, "", nil, nil, reqID)

	case errors.As(err, &businessErr):
		log.Warn("BusinessException occurred", "request_id", reqID, "message", businessErr.Message)
		writeErrorBody(w, http.StatusBadRequest, businessErr.Message, "", nil, nil, reqID)

	case errors.As(err, &softDelErr):
		log.Warn("Soft delete blocked", "request_id", reqID, "message", softDelErr.Message)
		writeErrorBody(w, http.StatusConflict, softDelErr.Message, "SOFT_DELETE_BLOCKED", nil, softDelErr.Preview, reqID)

	case errors.As(err, &mysqlErr) && mysqlErr.Number == 1062:
		log.Warn("Duplicate key violation", "request_id", reqID, "mysql_code", mysqlErr.Number)
		writeErrorBody(w, http.StatusConflict, "Data already exists.", "", nil, nil, reqID)

	case errors.As(err, &mysqlErr) && mysqlErr.Number == 1406:
		log.Warn("Data too long violation", "request_id", reqID, "mysql_code", mysqlErr.Number)
		writeErrorBody(w, http.StatusBadRequest, "Input value exceeds maximum allowed length.", "", nil, nil, reqID)

	case errors.As(err, &mysqlErr) && (mysqlErr.Number == 1048 || mysqlErr.Number == 1264 || mysqlErr.Number == 3819):
		log.Warn("Invalid column constraint violation", "request_id", reqID, "mysql_code", mysqlErr.Number)
		writeErrorBody(w, http.StatusBadRequest, "Invalid or missing required field value.", "", nil, nil, reqID)

	case errors.As(err, &mysqlErr) && (mysqlErr.Number == 1451 || mysqlErr.Number == 1452):
		log.Warn("Foreign key constraint violation", "request_id", reqID, "mysql_code", mysqlErr.Number)
		writeErrorBody(w, http.StatusBadRequest, "Cannot complete request because related data still exists.", "", nil, nil, reqID)

	default:
		errorID := reqID
		if errorID == "" {
			errorID = generateUUIDv4()
		}
		log.Error("Internal server error", "error_id", errorID, "error", err)
		writeErrorBody(w, http.StatusInternalServerError, "Internal server error", "", nil, nil, errorID)
	}
}

// WriteNotFound mirrors GlobalExceptionHandler.handleNoResourceFoundException (HTTP 404).
// Note: ASCII Vietnamese message matches Java line 175 verbatim.
func WriteNotFound(w http.ResponseWriter, r *http.Request, resourcePath string) {
	reqID := RequestIDFromContext(r.Context())
	detail := "No static resource " + resourcePath + "."
	writeErrorBody(
		w,
		http.StatusNotFound,
		"Endpoint khong ton tai. Vui long kiem tra dung context path /api/v1.",
		"NOT_FOUND",
		[]string{detail},
		nil,
		reqID,
	)
}

// WriteMethodNotAllowed writes a JSON 405 ErrorResponse.
func WriteMethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	reqID := RequestIDFromContext(r.Context())
	writeErrorBody(w, http.StatusMethodNotAllowed, "Method not allowed", "METHOD_NOT_ALLOWED", nil, nil, reqID)
}

func writeErrorBody(w http.ResponseWriter, status int, message, code string, errs []string, data any, errorID string) {
	resp := ErrorResponse{
		Success:   false,
		Message:   strPtrIfNotEmpty(message),
		Code:      strPtrIfNotEmpty(code),
		Data:      data,
		ErrorID:   strPtrIfNotEmpty(errorID),
		Timestamp: NowTimestamp(),
	}
	if len(errs) > 0 {
		resp.Errors = errs
	}
	WriteJSON(w, status, resp)
}
