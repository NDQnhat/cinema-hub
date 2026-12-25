package com.ptit.movie.controller.auth;

import com.ptit.movie.dto.request.ChangePasswordRequest;
import com.ptit.movie.dto.request.ForgotPasswordRequest;
import com.ptit.movie.dto.request.GoogleLoginRequest;
import com.ptit.movie.dto.request.LoginRequest;
import com.ptit.movie.dto.request.RefreshTokenRequest;
import com.ptit.movie.dto.request.RegisterRequest;
import com.ptit.movie.dto.request.RegisterVerifyRequest;
import com.ptit.movie.dto.request.ResetPasswordRequest;
import com.ptit.movie.dto.request.UpdateProfileRequest;
import com.ptit.movie.dto.request.VerifyResetOtpRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.LoginResponse;
import com.ptit.movie.dto.response.UserResponse;
import com.ptit.movie.dto.response.VerifyResetOtpResponse;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.security.config.CustomUserDetails;
import com.ptit.movie.service.AuthService;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.http.HttpHeaders;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseCookie;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.util.StringUtils;
import org.springframework.web.bind.annotation.CookieValue;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.time.Duration;

@RestController
@RequestMapping("/auth")
@RequiredArgsConstructor
public class AuthController {

    private final AuthService authService;

    @Value("${app.security.cookie-secure:false}")
    private boolean cookieSecure;

    // Đăng ký truyền thống (khi tắt AUTH_REQUIRE_EMAIL_OTP)
    @PostMapping("/register")
    public ResponseEntity<ApiResponse<Void>> register(@Valid @RequestBody RegisterRequest request) {
        authService.register(request);
        return ResponseEntity.status(HttpStatus.CREATED)
                .body(ApiResponse.success(null, "User registered successfully"));
    }

    // Bước 1 đăng ký: gửi OTP xác thực email
    @PostMapping("/register/send-otp")
    public ResponseEntity<ApiResponse<Void>> sendRegisterOtp(@Valid @RequestBody RegisterRequest request) {
        authService.sendRegistrationOtp(request);
        return ResponseEntity.ok(ApiResponse.success(null, "Mã xác thực OTP đã được gửi tới email của bạn"));
    }

    // Bước 2 đăng ký: xác thực OTP & kích hoạt tài khoản
    @PostMapping("/register/verify")
    public ResponseEntity<ApiResponse<Void>> verifyRegisterOtp(@Valid @RequestBody RegisterVerifyRequest request) {
        authService.verifyAndRegister(request);
        return ResponseEntity.status(HttpStatus.CREATED)
                .body(ApiResponse.success(null, "Xác thực email và đăng ký tài khoản thành công"));
    }

    // Đăng ký nhân viên — chỉ ADMIN mới có quyền
    @PostMapping("/register-staff")
    @PreAuthorize("hasRole('ADMIN')")
    public ResponseEntity<ApiResponse<Void>> registerStaff(@Valid @RequestBody RegisterRequest request) {
        authService.registerStaff(request);
        return ResponseEntity.status(HttpStatus.CREATED)
                .body(ApiResponse.success(null, "Staff registered successfully"));
    }

    // Đăng nhập — trả về access token trong body, refresh token trong HttpOnly Cookie
    @PostMapping("/login")
    public ResponseEntity<ApiResponse<LoginResponse>> login(@Valid @RequestBody LoginRequest request) {
        LoginResponse response = authService.login(request);
        return ResponseEntity.ok()
                .header(HttpHeaders.SET_COOKIE, buildRefreshCookie(response.getRefreshToken(), Duration.ofDays(7)).toString())
                .body(ApiResponse.success(response, "Login successful"));
    }

    // Đăng nhập bằng Google OAuth 2.0 id_token
    @PostMapping("/google")
    public ResponseEntity<ApiResponse<LoginResponse>> loginWithGoogle(@Valid @RequestBody GoogleLoginRequest request) {
        LoginResponse response = authService.loginWithGoogle(request.idToken());
        return ResponseEntity.ok()
                .header(HttpHeaders.SET_COOKIE, buildRefreshCookie(response.getRefreshToken(), Duration.ofDays(7)).toString())
                .body(ApiResponse.success(response, "Đăng nhập Google thành công"));
    }

    // Quên mật khẩu - Bước 1: gửi OTP đặt lại mật khẩu
    @PostMapping("/forgot-password")
    public ResponseEntity<ApiResponse<Void>> forgotPassword(@Valid @RequestBody ForgotPasswordRequest request) {
        authService.requestPasswordResetOtp(request.email());
        return ResponseEntity.ok(ApiResponse.success(
                null,
                "Nếu email tồn tại trong hệ thống, mã OTP đặt lại mật khẩu đã được gửi tới hộp thư của bạn"));
    }

    // Quên mật khẩu - Bước 2: xác thực OTP, cấp resetToken ngắn hạn
    @PostMapping("/forgot-password/verify-otp")
    public ResponseEntity<ApiResponse<VerifyResetOtpResponse>> verifyForgotPasswordOtp(
            @Valid @RequestBody VerifyResetOtpRequest request) {
        String resetToken = authService.verifyPasswordResetOtp(request.email(), request.otp());
        return ResponseEntity.ok(ApiResponse.success(new VerifyResetOtpResponse(resetToken), "Xác thực OTP thành công"));
    }

    // Quên mật khẩu - Bước 3: đặt mật khẩu mới
    @PostMapping("/reset-password")
    public ResponseEntity<ApiResponse<Void>> resetPassword(@Valid @RequestBody ResetPasswordRequest request) {
        authService.resetPassword(request);
        return ResponseEntity.ok(ApiResponse.success(null, "Đặt lại mật khẩu thành công. Vui lòng đăng nhập lại."));
    }

    // Làm mới token — ưu tiên đọc từ HttpOnly Cookie, fallback sang body (cho mobile/Postman)
    @PostMapping("/refresh")
    public ResponseEntity<ApiResponse<LoginResponse>> refreshToken(
            @CookieValue(name = "refreshToken", required = false) String cookieRefreshToken,
            @RequestBody(required = false) RefreshTokenRequest request) {

        String token = StringUtils.hasText(cookieRefreshToken)
                ? cookieRefreshToken
                : (request != null ? request.refreshToken() : null);

        if (!StringUtils.hasText(token)) {
            throw new BusinessException("Refresh token is required");
        }

        LoginResponse response = authService.refreshToken(new RefreshTokenRequest(token));
        return ResponseEntity.ok()
                .header(HttpHeaders.SET_COOKIE, buildRefreshCookie(response.getRefreshToken(), Duration.ofDays(7)).toString())
                .body(ApiResponse.success(response, "Token refreshed successfully"));
    }

    // Đăng xuất — thu hồi refresh token, xóa cookie phía browser
    @PostMapping("/logout")
    public ResponseEntity<ApiResponse<Void>> logout(
            @CookieValue(name = "refreshToken", required = false) String cookieRefreshToken,
            @RequestBody(required = false) RefreshTokenRequest request) {

        String token = StringUtils.hasText(cookieRefreshToken)
                ? cookieRefreshToken
                : (request != null ? request.refreshToken() : null);

        if (StringUtils.hasText(token)) {
            authService.logout(new RefreshTokenRequest(token));
        }

        return ResponseEntity.ok()
                .header(HttpHeaders.SET_COOKIE, buildRefreshCookie("", Duration.ZERO).toString())
                .body(ApiResponse.success(null, "Logout successful"));
    }

    @GetMapping("/me")
    @PreAuthorize("isAuthenticated()")
    public ResponseEntity<ApiResponse<UserResponse>> getCurrentUser(@AuthenticationPrincipal CustomUserDetails principal) {
        UserResponse response = authService.getCurrentUser(principal.getUser().getId());
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @PutMapping("/me")
    @PreAuthorize("isAuthenticated()")
    public ResponseEntity<ApiResponse<UserResponse>> updateProfile(
            @AuthenticationPrincipal CustomUserDetails principal,
            @Valid @RequestBody UpdateProfileRequest request) {
        UserResponse response = authService.updateProfile(principal.getUser().getId(), request);
        return ResponseEntity.ok(ApiResponse.success(response, "Profile updated successfully"));
    }

    @PostMapping("/change-password")
    @PreAuthorize("isAuthenticated()")
    public ResponseEntity<ApiResponse<Void>> changePassword(
            @AuthenticationPrincipal CustomUserDetails principal,
            @Valid @RequestBody ChangePasswordRequest request) {
        authService.changePassword(principal.getUser().getId(), request.oldPassword(), request.newPassword());
        return ResponseEntity.ok(ApiResponse.success(null, "Password changed successfully"));
    }

    private ResponseCookie buildRefreshCookie(String value, Duration maxAge) {
        return ResponseCookie.from("refreshToken", value)
                .httpOnly(true)
                .secure(cookieSecure)
                .path("/api/v1/auth")
                .maxAge(maxAge)
                .sameSite("Lax")
                .build();
    }
}
