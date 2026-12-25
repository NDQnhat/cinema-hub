package com.ptit.movie.exception;

import com.ptit.movie.dto.response.ErrorResponse;
import jakarta.validation.ConstraintViolationException;
import org.springframework.http.converter.HttpMessageNotReadableException;
import org.springframework.security.access.AccessDeniedException;
import org.springframework.security.authentication.BadCredentialsException;
import org.springframework.security.authentication.DisabledException;
import org.springframework.security.core.AuthenticationException;
import org.springframework.web.method.annotation.HandlerMethodValidationException;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.slf4j.MDC;
import org.springframework.dao.DataIntegrityViolationException;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.MissingServletRequestParameterException;
import org.springframework.web.bind.MethodArgumentNotValidException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;
import org.springframework.web.servlet.resource.NoResourceFoundException;

import java.time.LocalDateTime;
import java.util.List;
import java.util.UUID;
import java.util.stream.Collectors;

@RestControllerAdvice
public class GlobalExceptionHandler {

    private static final Logger logger = LoggerFactory.getLogger(GlobalExceptionHandler.class);

    @ExceptionHandler(MethodArgumentNotValidException.class)
    public ResponseEntity<ErrorResponse> handleValidationExceptions(MethodArgumentNotValidException ex) {
        List<String> errors = ex.getBindingResult()
                .getFieldErrors()
                .stream()
                .map(error -> error.getField() + ": " + error.getDefaultMessage())
                .collect(Collectors.toList());

        ErrorResponse response = buildErrorBody("Dữ liệu không hợp lệ", "VALIDATION_ERROR", errors, null);

        logger.warn("Validation failed: {}", errors);
        return new ResponseEntity<>(response, HttpStatus.BAD_REQUEST);
    }

    @ExceptionHandler(ConstraintViolationException.class)
    public ResponseEntity<ErrorResponse> handleConstraintViolationException(ConstraintViolationException ex) {
        List<String> errors = ex.getConstraintViolations().stream()
                .map(violation -> violation.getPropertyPath() + ": " + violation.getMessage())
                .collect(Collectors.toList());
        logger.warn("Constraint validation failed: {}", errors);
        return new ResponseEntity<>(buildErrorBody("Dữ liệu không hợp lệ", "VALIDATION_ERROR", errors, null), HttpStatus.BAD_REQUEST);
    }

    @ExceptionHandler(HttpMessageNotReadableException.class)
    public ResponseEntity<ErrorResponse> handleHttpMessageNotReadableException(HttpMessageNotReadableException ex) {
        logger.warn("Malformed request body: {}", ex.getMessage());
        return new ResponseEntity<>(
                buildErrorBody("Dữ liệu gửi lên không đúng định dạng", "INVALID_REQUEST_BODY", List.of("Request body không hợp lệ"), null),
                HttpStatus.BAD_REQUEST
        );
    }

    @ExceptionHandler(MissingServletRequestParameterException.class)
    public ResponseEntity<ErrorResponse> handleMissingServletRequestParameterException(MissingServletRequestParameterException ex) {
        String error = ex.getParameterName() + ": parameter is required";
        logger.warn("Missing request parameter: {}", error);
        return new ResponseEntity<>(
                buildErrorBody("Thiếu tham số bắt buộc", "MISSING_PARAMETER", List.of(error), null),
                HttpStatus.BAD_REQUEST
        );
    }

    @ExceptionHandler(BadCredentialsException.class)
    public ResponseEntity<ErrorResponse> handleBadCredentialsException(BadCredentialsException ex) {
        return new ResponseEntity<>(
                buildErrorBody("Email hoặc mật khẩu không đúng", "INVALID_CREDENTIALS", null, null),
                HttpStatus.UNAUTHORIZED
        );
    }

    @ExceptionHandler(DisabledException.class)
    public ResponseEntity<ErrorResponse> handleDisabledException(DisabledException ex) {
        return new ResponseEntity<>(
                buildErrorBody(ex.getMessage(), "ACCOUNT_DISABLED", null, null),
                HttpStatus.FORBIDDEN
        );
    }

    @ExceptionHandler(AuthenticationException.class)
    public ResponseEntity<ErrorResponse> handleAuthenticationException(AuthenticationException ex) {
        return new ResponseEntity<>(
                buildErrorBody("Không thể xác thực tài khoản", "AUTHENTICATION_FAILED", null, null),
                HttpStatus.UNAUTHORIZED
        );
    }

    @ExceptionHandler(ResourceNotFoundException.class)
    public ResponseEntity<ErrorResponse> handleResourceNotFoundException(ResourceNotFoundException ex) {
        return buildErrorResponse(ex, HttpStatus.NOT_FOUND);
    }

    @ExceptionHandler(ConflictException.class)
    public ResponseEntity<ErrorResponse> handleConflictException(ConflictException ex) {
        return buildErrorResponse(ex, HttpStatus.CONFLICT);
    }

    @ExceptionHandler(TooManyRequestsException.class)
    public ResponseEntity<ErrorResponse> handleTooManyRequestsException(TooManyRequestsException ex) {
        logger.warn("Rate/lockout limit triggered: {}", ex.getMessage());
        return new ResponseEntity<>(
                buildErrorBody(ex.getMessage(), "TOO_MANY_REQUESTS", null, null),
                HttpStatus.TOO_MANY_REQUESTS
        );
    }

    @ExceptionHandler(HandlerMethodValidationException.class)
    public ResponseEntity<ErrorResponse> handleMethodValidationException(HandlerMethodValidationException ex) {
        List<String> errors = ex.getParameterValidationResults().stream()
                .flatMap(result -> result.getResolvableErrors().stream())
                .map(err -> err.getDefaultMessage() != null ? err.getDefaultMessage() : "Invalid parameter")
                .collect(Collectors.toList());
        logger.warn("Method parameter validation failed: {}", errors);
        return new ResponseEntity<>(
                buildErrorBody("Dữ liệu không hợp lệ", "VALIDATION_ERROR", errors, null),
                HttpStatus.BAD_REQUEST
        );
    }

    @ExceptionHandler(AccessDeniedException.class)
    public ResponseEntity<ErrorResponse> handleAccessDeniedException(AccessDeniedException ex) {
        logger.warn("Access denied: {}", ex.getMessage());
        return new ResponseEntity<>(
                buildErrorBody(ex.getMessage() != null ? ex.getMessage() : "Access denied", "ACCESS_DENIED", null, null),
                HttpStatus.FORBIDDEN
        );
    }

    @ExceptionHandler(ForbiddenException.class)
    public ResponseEntity<ErrorResponse> handleForbiddenException(ForbiddenException ex) {
        return buildErrorResponse(ex, HttpStatus.FORBIDDEN);
    }

    @ExceptionHandler(BusinessException.class)
    public ResponseEntity<ErrorResponse> handleBusinessException(BusinessException ex) {
        return buildErrorResponse(ex, HttpStatus.BAD_REQUEST);
    }

    @ExceptionHandler(SoftDeleteBlockedException.class)
    public ResponseEntity<ErrorResponse> handleSoftDeleteBlockedException(SoftDeleteBlockedException ex) {
        logger.warn("Soft delete blocked: {}", ex.getMessage());
        ErrorResponse response = ErrorResponse.builder()
                .success(false)
                .message(ex.getMessage())
                .code("SOFT_DELETE_BLOCKED")
                .data(ex.getPreview())
                .errorId(MDC.get("requestId"))
                .timestamp(LocalDateTime.now())
                .build();
        return new ResponseEntity<>(response, HttpStatus.CONFLICT);
    }

    @ExceptionHandler(DataIntegrityViolationException.class)
    public ResponseEntity<ErrorResponse> handleDataIntegrityViolationException(DataIntegrityViolationException ex) {
        logger.warn("Data integrity violation: {}", ex.getMostSpecificCause().getMessage());
        return buildErrorResponse(new BusinessException("Cannot complete request because related data still exists."), HttpStatus.BAD_REQUEST);
    }

    @ExceptionHandler(NoResourceFoundException.class)
    public ResponseEntity<ErrorResponse> handleNoResourceFoundException(NoResourceFoundException ex) {
        logger.warn("No route/static resource found: {}", ex.getMessage());
        return new ResponseEntity<>(
                buildErrorBody(
                        "Endpoint khong ton tai. Vui long kiem tra dung context path /api/v1.",
                        "NOT_FOUND",
                        List.of(ex.getMessage()),
                        null
                ),
                HttpStatus.NOT_FOUND
        );
    }

    @ExceptionHandler(Exception.class)
    public ResponseEntity<ErrorResponse> handleGenericException(Exception ex) {
        String errorId = MDC.get("requestId");
        if (errorId == null) {
            errorId = UUID.randomUUID().toString();
        }
        
        logger.error("Internal server error [errorId={}]: ", errorId, ex);

        ErrorResponse response = ErrorResponse.builder()
                .success(false)
                .message("Internal server error")
                .errorId(errorId)
                .timestamp(LocalDateTime.now())
                .build();

        return new ResponseEntity<>(response, HttpStatus.INTERNAL_SERVER_ERROR);
    }

    private ResponseEntity<ErrorResponse> buildErrorResponse(Exception ex, HttpStatus status) {
        logger.warn("{} occurred: {}", ex.getClass().getSimpleName(), ex.getMessage());
        ErrorResponse response = buildErrorBody(ex.getMessage(), null, null, null);
        return new ResponseEntity<>(response, status);
    }

    private ErrorResponse buildErrorBody(String message, String code, List<String> errors, Object data) {
        return ErrorResponse.builder()
                .success(false)
                .message(message)
                .code(code)
                .errors(errors)
                .data(data)
                .errorId(MDC.get("requestId"))
                .timestamp(LocalDateTime.now())
                .build();
    }
}
