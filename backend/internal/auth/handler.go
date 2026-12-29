package auth

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/security"

	"github.com/go-chi/chi/v5"
)

const (
	refreshCookieName = "refreshToken"
	refreshCookiePath = "/api/v1/auth"
)

// Handler exposes all 14 Wave 2 auth endpoints on chi.Router under /api/v1.
type Handler struct {
	svc          *Service
	cookieSecure bool
	log          *slog.Logger
}

// NewHandler creates an auth Handler.
func NewHandler(svc *Service, cookieSecure bool, log *slog.Logger) *Handler {
	if log == nil {
		log = slog.Default()
	}
	return &Handler{
		svc:          svc,
		cookieSecure: cookieSecure,
		log:          log,
	}
}

// RegisterRoutes mounts all 14 /auth routes flat under /api/v1.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/auth/register", h.Register)
	r.Post("/auth/register/send-otp", h.SendRegisterOTP)
	r.Post("/auth/register/verify", h.VerifyRegisterOTP)
	r.With(security.RequireRole("ADMIN")).Post("/auth/register-staff", h.RegisterStaff)
	r.Post("/auth/login", h.Login)
	r.Post("/auth/google", h.LoginWithGoogle)
	r.Post("/auth/forgot-password", h.ForgotPassword)
	r.Post("/auth/forgot-password/verify-otp", h.VerifyForgotPasswordOTP)
	r.Post("/auth/reset-password", h.ResetPassword)
	r.Post("/auth/refresh", h.RefreshToken)
	r.Post("/auth/logout", h.Logout)
	r.With(security.RequireAuth).Get("/auth/me", h.GetCurrentUser)
	r.With(security.RequireAuth).Put("/auth/me", h.UpdateProfile)
	r.With(security.RequireAuth).Post("/auth/change-password", h.ChangePassword)
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.Register(r.Context(), req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccessNoData("User registered successfully"))
}

func (h *Handler) SendRegisterOTP(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.SendRegistrationOTP(r.Context(), req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Mã xác thực OTP đã được gửi tới email của bạn"))
}

func (h *Handler) VerifyRegisterOTP(w http.ResponseWriter, r *http.Request) {
	var req RegisterVerifyRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.VerifyAndRegister(r.Context(), req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccessNoData("Xác thực email và đăng ký tài khoản thành công"))
}

func (h *Handler) RegisterStaff(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.RegisterStaff(r.Context(), req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccessNoData("Staff registered successfully"))
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.Login(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	http.SetCookie(w, buildRefreshCookie(resp.RefreshToken, h.svc.RefreshCookieTTL(), h.cookieSecure))
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Login successful"))
}

func (h *Handler) LoginWithGoogle(w http.ResponseWriter, r *http.Request) {
	var req GoogleLoginRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.LoginWithGoogle(r.Context(), req.IDToken)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	http.SetCookie(w, buildRefreshCookie(resp.RefreshToken, h.svc.RefreshCookieTTL(), h.cookieSecure))
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Đăng nhập Google thành công"))
}

func (h *Handler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req ForgotPasswordRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.RequestPasswordResetOTP(r.Context(), req.Email); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData(
		"Nếu email tồn tại trong hệ thống, mã OTP đặt lại mật khẩu đã được gửi tới hộp thư của bạn",
	))
}

func (h *Handler) VerifyForgotPasswordOTP(w http.ResponseWriter, r *http.Request) {
	var req VerifyResetOtpRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resetToken, err := h.svc.VerifyPasswordResetOTP(r.Context(), req.Email, req.OTP)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(VerifyResetOtpResponse{ResetToken: resetToken}, "Xác thực OTP thành công"))
}

func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req ResetPasswordRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.ResetPassword(r.Context(), req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	http.SetCookie(w, buildRefreshCookie("", 0, h.cookieSecure))
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Đặt lại mật khẩu thành công. Vui lòng đăng nhập lại."))
}

func (h *Handler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	token, err := resolveRefreshToken(w, r)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if token == "" {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException("Refresh token is required"))
		return
	}
	resp, err := h.svc.RefreshToken(r.Context(), token)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	http.SetCookie(w, buildRefreshCookie(resp.RefreshToken, h.svc.RefreshCookieTTL(), h.cookieSecure))
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Token refreshed successfully"))
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	token, err := resolveRefreshToken(w, r)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if token != "" {
		if err := h.svc.Logout(r.Context(), token); err != nil {
			httpx.WriteError(w, r, h.log, err)
			return
		}
	}
	http.SetCookie(w, buildRefreshCookie("", 0, h.cookieSecure))
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Logout successful"))
}

func (h *Handler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil || !p.Active {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	resp, err := h.svc.GetCurrentUser(r.Context(), p.ID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Success"))
}

func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil || !p.Active {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	var req UpdateProfileRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.UpdateProfile(r.Context(), p.ID, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(*resp, "Profile updated successfully"))
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	p := security.PrincipalFromContext(r.Context())
	if p == nil || !p.Active {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return
	}
	var req ChangePasswordRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.ChangePassword(r.Context(), p.ID, req.OldPassword, req.NewPassword); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	http.SetCookie(w, buildRefreshCookie("", 0, h.cookieSecure))
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Password changed successfully"))
}

// resolveRefreshToken prefers the HttpOnly refreshToken cookie and tolerates empty bodies.
// Non-empty malformed JSON returns *httpx.BadRequestBodyError even if the cookie is present,
// matching Spring @RequestBody(required = false) deserialization.
func resolveRefreshToken(w http.ResponseWriter, r *http.Request) (string, error) {
	bodyToken, err := decodeOptionalRefreshBody(w, r)
	if err != nil {
		return "", err
	}
	if c, err := r.Cookie(refreshCookieName); err == nil {
		if val := strings.TrimSpace(c.Value); val != "" {
			return val, nil
		}
	}
	return bodyToken, nil
}

func decodeOptionalRefreshBody(w http.ResponseWriter, r *http.Request) (string, error) {
	if r == nil || r.Body == nil {
		return "", nil
	}
	limited := http.MaxBytesReader(w, r.Body, httpx.MaxJSONBodyBytes)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return "", &httpx.BadRequestBodyError{Cause: err}
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return "", nil
	}

	var req RefreshTokenRequest
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	if err := dec.Decode(&req); err != nil {
		return "", &httpx.BadRequestBodyError{Cause: err}
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return "", &httpx.BadRequestBodyError{Cause: errors.New("unexpected trailing JSON content")}
		}
		return "", &httpx.BadRequestBodyError{Cause: err}
	}
	return req.Token(), nil
}

// buildRefreshCookie builds the HttpOnly refreshToken cookie.
// For logout (maxAge <= 0), MaxAge MUST be -1 so Go net/http emits "Max-Age=0" (0 omits it).
func buildRefreshCookie(value string, maxAge time.Duration, secure bool) *http.Cookie {
	c := &http.Cookie{
		Name:     refreshCookieName,
		Value:    value,
		Path:     refreshCookiePath,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}
	if maxAge > 0 {
		sec := int(maxAge.Seconds())
		if sec < 1 {
			sec = 1
		}
		c.MaxAge = sec
	} else {
		c.MaxAge = -1
		c.Expires = time.Unix(0, 0).UTC()
	}
	return c
}
