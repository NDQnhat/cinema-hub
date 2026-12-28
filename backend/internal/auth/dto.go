package auth

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

var (
	phoneDigitsRegex = regexp.MustCompile(`^[0-9]{9,11}$`)
	phoneRegex       = regexp.MustCompile(`^(0|\+84)[0-9\s]{8,13}$`)
	otpRegex         = regexp.MustCompile(`^[0-9]{6}$`)
	wsRegex          = regexp.MustCompile(`\s+`)
)

func isValidPhone(raw string) bool {
	if !phoneRegex.MatchString(raw) {
		return false
	}
	digits := wsRegex.ReplaceAllString(raw, "")
	digits = strings.TrimPrefix(digits, "+84")
	if strings.HasPrefix(raw, "+84") {
		digits = "0" + digits
	}
	return phoneDigitsRegex.MatchString(digits)
}

const (
	maxBCryptPasswordBytes = 72
	maxFullNameRunes       = 150
	maxEmailRunes          = 255
)

// RegisterRequest mirrors com.ptit.movie.dto.request.RegisterRequest.
type RegisterRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Phone    string `json:"phone"`
}

func (r RegisterRequest) Validate() error {
	var errs []string
	if isBlank(r.FullName) {
		errs = append(errs, "full_name: Vui lòng nhập họ tên")
	} else if utf8.RuneCountInString(strings.TrimSpace(r.FullName)) > maxFullNameRunes {
		errs = append(errs, "full_name: Họ tên tối đa 150 ký tự")
	}
	if isBlank(r.Email) {
		errs = append(errs, "email: Vui lòng nhập email")
	} else if utf8.RuneCountInString(strings.TrimSpace(r.Email)) > maxEmailRunes || !isValidEmail(r.Email) {
		errs = append(errs, "email: Email không hợp lệ")
	}
	if isBlank(r.Password) {
		errs = append(errs, "password: Vui lòng nhập mật khẩu")
	} else if utf8.RuneCountInString(r.Password) < 8 {
		errs = append(errs, "password: Mật khẩu phải có ít nhất 8 ký tự")
	}
	if isBlank(r.Phone) {
		errs = append(errs, "phone: Vui lòng nhập số điện thoại")
	} else if !isValidPhone(r.Phone) {
		errs = append(errs, "phone: Số điện thoại không hợp lệ")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// RegisterVerifyRequest mirrors com.ptit.movie.dto.request.RegisterVerifyRequest.
type RegisterVerifyRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Phone    string `json:"phone"`
	OTP      string `json:"otp"`
}

func (r RegisterVerifyRequest) Validate() error {
	var errs []string
	if isBlank(r.FullName) {
		errs = append(errs, "full_name: Vui lòng nhập họ tên")
	} else if utf8.RuneCountInString(strings.TrimSpace(r.FullName)) > maxFullNameRunes {
		errs = append(errs, "full_name: Họ tên tối đa 150 ký tự")
	}
	if isBlank(r.Email) {
		errs = append(errs, "email: Vui lòng nhập email")
	} else if utf8.RuneCountInString(strings.TrimSpace(r.Email)) > maxEmailRunes || !isValidEmail(r.Email) {
		errs = append(errs, "email: Email không hợp lệ")
	}
	if isBlank(r.Password) {
		errs = append(errs, "password: Vui lòng nhập mật khẩu")
	} else if utf8.RuneCountInString(r.Password) < 8 {
		errs = append(errs, "password: Mật khẩu phải có ít nhất 8 ký tự")
	}
	if isBlank(r.Phone) {
		errs = append(errs, "phone: Vui lòng nhập số điện thoại")
	} else if !isValidPhone(r.Phone) {
		errs = append(errs, "phone: Số điện thoại không hợp lệ")
	}
	if isBlank(r.OTP) {
		errs = append(errs, "otp: Vui lòng nhập mã OTP")
	} else if !otpRegex.MatchString(r.OTP) {
		errs = append(errs, "otp: Mã OTP phải gồm 6 chữ số")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// LoginRequest mirrors com.ptit.movie.dto.request.LoginRequest.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r LoginRequest) Validate() error {
	var errs []string
	if isBlank(r.Email) {
		errs = append(errs, "email: Vui lòng nhập email")
	} else if !isValidEmail(r.Email) {
		errs = append(errs, "email: Email không hợp lệ")
	}
	if isBlank(r.Password) {
		errs = append(errs, "password: Vui lòng nhập mật khẩu")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// GoogleLoginRequest mirrors com.ptit.movie.dto.request.GoogleLoginRequest.
type GoogleLoginRequest struct {
	IDToken string `json:"id_token"`
}

func (r GoogleLoginRequest) Validate() error {
	if isBlank(r.IDToken) {
		return &httpx.ValidationError{Errors: []string{"id_token: Google ID token là bắt buộc"}}
	}
	return nil
}

// ForgotPasswordRequest mirrors com.ptit.movie.dto.request.ForgotPasswordRequest.
type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

func (r ForgotPasswordRequest) Validate() error {
	var errs []string
	if isBlank(r.Email) {
		errs = append(errs, "email: Vui lòng nhập email")
	} else if !isValidEmail(r.Email) {
		errs = append(errs, "email: Email không hợp lệ")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// VerifyResetOtpRequest mirrors com.ptit.movie.dto.request.VerifyResetOtpRequest.
type VerifyResetOtpRequest struct {
	Email string `json:"email"`
	OTP   string `json:"otp"`
}

func (r VerifyResetOtpRequest) Validate() error {
	var errs []string
	if isBlank(r.Email) {
		errs = append(errs, "email: Vui lòng nhập email")
	} else if !isValidEmail(r.Email) {
		errs = append(errs, "email: Email không hợp lệ")
	}
	if isBlank(r.OTP) {
		errs = append(errs, "otp: Vui lòng nhập mã OTP")
	} else if !otpRegex.MatchString(r.OTP) {
		errs = append(errs, "otp: Mã OTP phải gồm 6 chữ số")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// ResetPasswordRequest mirrors com.ptit.movie.dto.request.ResetPasswordRequest.
type ResetPasswordRequest struct {
	Email       string `json:"email"`
	ResetToken  string `json:"reset_token"`
	NewPassword string `json:"new_password"`
}

func (r ResetPasswordRequest) Validate() error {
	var errs []string
	if isBlank(r.Email) {
		errs = append(errs, "email: Vui lòng nhập email")
	} else if !isValidEmail(r.Email) {
		errs = append(errs, "email: Email không hợp lệ")
	}
	if isBlank(r.ResetToken) {
		errs = append(errs, "reset_token: Thiếu mã phiên đặt lại mật khẩu")
	}
	if isBlank(r.NewPassword) {
		errs = append(errs, "new_password: Vui lòng nhập mật khẩu mới")
	} else if utf8.RuneCountInString(r.NewPassword) < 8 {
		errs = append(errs, "new_password: Mật khẩu mới phải có ít nhất 8 ký tự")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// RefreshTokenRequest mirrors RefreshTokenRequest.java (@JsonAlias("refresh_token")).
// Accepts both snake_case "refresh_token" and camelCase "refreshToken".
type RefreshTokenRequest struct {
	RefreshToken      string `json:"refresh_token"`
	RefreshTokenCamel string `json:"refreshToken"`
}

// Token returns the trimmed refresh token preferring snake_case over camelCase.
func (r RefreshTokenRequest) Token() string {
	if t := strings.TrimSpace(r.RefreshToken); t != "" {
		return t
	}
	return strings.TrimSpace(r.RefreshTokenCamel)
}

// UpdateProfileRequest mirrors com.ptit.movie.dto.request.UpdateProfileRequest.
type UpdateProfileRequest struct {
	FullName string  `json:"full_name"`
	Phone    *string `json:"phone"`
}

func (r UpdateProfileRequest) Validate() error {
	var errs []string
	if isBlank(r.FullName) {
		errs = append(errs, "full_name: Vui lòng nhập họ tên")
	} else if utf8.RuneCountInString(r.FullName) > 150 {
		errs = append(errs, "full_name: Họ tên tối đa 150 ký tự")
	}
	if r.Phone != nil && *r.Phone != "" && !phoneRegex.MatchString(*r.Phone) {
		errs = append(errs, "phone: Số điện thoại không hợp lệ")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// ChangePasswordRequest mirrors com.ptit.movie.dto.request.ChangePasswordRequest.
// ASCII validation messages match ChangePasswordRequest.java verbatim.
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func (r ChangePasswordRequest) Validate() error {
	var errs []string
	if isBlank(r.OldPassword) {
		errs = append(errs, "old_password: Vui long nhap mat khau hien tai")
	}
	if isBlank(r.NewPassword) {
		errs = append(errs, "new_password: Vui long nhap mat khau moi")
	} else if utf8.RuneCountInString(r.NewPassword) < 8 {
		errs = append(errs, "new_password: Mat khau moi phai co it nhat 8 ky tu")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// LoginResponse mirrors com.ptit.movie.dto.response.LoginResponse.
type LoginResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	User         UserResponse `json:"user"`
}

// VerifyResetOtpResponse mirrors com.ptit.movie.dto.response.VerifyResetOtpResponse.
type VerifyResetOtpResponse struct {
	ResetToken string `json:"reset_token"`
}

// UserResponse mirrors com.ptit.movie.dto.response.UserResponse (14 fields, Jackson non_null).
// IsActive intentionally omits `omitempty` so false always serializes.
type UserResponse struct {
	ID              int64          `json:"id"`
	Email           string         `json:"email"`
	Phone           *string        `json:"phone,omitempty"`
	FullName        string         `json:"full_name"`
	AvatarURL       *string        `json:"avatar_url,omitempty"`
	DateOfBirth     *string        `json:"date_of_birth,omitempty"`
	Gender          *domain.Gender `json:"gender,omitempty"`
	RoleID          *int32         `json:"role_id,omitempty"`
	IsActive        bool           `json:"is_active"`
	EmailVerifiedAt *string        `json:"email_verified_at,omitempty"`
	LastLoginAt     *string        `json:"last_login_at,omitempty"`
	CreatedAt       *string        `json:"created_at,omitempty"`
	UpdatedAt       *string        `json:"updated_at,omitempty"`
	Role            *string        `json:"role,omitempty"`
}

// GoogleUserInfo mirrors GoogleTokenVerifierService.GoogleUserInfo.
type GoogleUserInfo struct {
	Sub       string
	Email     string
	FullName  string
	AvatarURL *string
}

func isBlank(s string) bool {
	return strings.TrimSpace(s) == ""
}

func isValidEmail(s string) bool {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" || strings.ContainsAny(trimmed, " \t\r\n") {
		return false
	}
	return httpx.Validator().Var(trimmed, "email") == nil
}

func normalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func normalizePhone(s string) string {
	return wsRegex.ReplaceAllString(s, "")
}

func maskEmail(email string) string {
	at := strings.IndexByte(email, '@')
	if at <= 1 {
		return "***"
	}
	return email[:1] + "***" + email[at:]
}

func validateBCryptLen(raw string) error {
	if len([]byte(raw)) > maxBCryptPasswordBytes {
		return domain.NewBusinessException("Mật khẩu không được vượt quá 72 byte")
	}
	return nil
}
