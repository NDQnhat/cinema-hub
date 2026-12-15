package com.ptit.movie.controller.auth;

import com.ptit.movie.dto.request.ChangePasswordRequest;
import com.ptit.movie.dto.request.LoginRequest;
import com.ptit.movie.dto.request.RefreshTokenRequest;
import com.ptit.movie.dto.request.RegisterRequest;
import com.ptit.movie.dto.request.UpdateProfileRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.LoginResponse;
import com.ptit.movie.dto.response.UserResponse;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.security.config.CustomUserDetails;
import com.ptit.movie.service.AuthService;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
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

    @org.springframework.beans.factory.annotation.Value("${app.security.cookie-secure:false}")
    private boolean cookieSecure;

    // Đăng ký tài khoản người dùng mới
    @PostMapping("/register")
    public ResponseEntity<ApiResponse<Void>> register(@Valid @RequestBody RegisterRequest request) {
        authService.register(request);
        return ResponseEntity.status(HttpStatus.CREATED)
                .body(ApiResponse.success(null, "User registered successfully"));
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

        // Đặt refresh token vào HttpOnly Cookie — không truy cập được qua JavaScript
        ResponseCookie refreshCookie = ResponseCookie.from("refreshToken", response.getRefreshToken())
                .httpOnly(true)
                .secure(cookieSecure) // Đặt true khi triển khai HTTPS production (cấu hình qua app.security.cookie-secure)
                .path("/api/v1/auth")
                .maxAge(Duration.ofDays(7))
                .sameSite("Lax")
                .build();

        return ResponseEntity.ok()
                .header(HttpHeaders.SET_COOKIE, refreshCookie.toString())
                .body(ApiResponse.success(response, "Login successful"));
    }

    // Làm mới token — ưu tiên đọc từ HttpOnly Cookie, fallback sang body (cho mobile/Postman)
    @PostMapping("/refresh")
    public ResponseEntity<ApiResponse<LoginResponse>> refreshToken(
            @CookieValue(name = "refreshToken", required = false) String cookieRefreshToken,
            @RequestBody(required = false) RefreshTokenRequest request) {

        // Ưu tiên cookie, fallback sang body
        String token = StringUtils.hasText(cookieRefreshToken)
                ? cookieRefreshToken
                : (request != null ? request.refreshToken() : null);

        if (!StringUtils.hasText(token)) {
            throw new BusinessException("Refresh token is required");
        }

        LoginResponse response = authService.refreshToken(new RefreshTokenRequest(token));

        // Xoay vòng refresh token mới vào cookie
        ResponseCookie refreshCookie = ResponseCookie.from("refreshToken", response.getRefreshToken())
                .httpOnly(true)
                .secure(cookieSecure) // Đặt true khi triển khai HTTPS production (cấu hình qua app.security.cookie-secure)
                .path("/api/v1/auth")
                .maxAge(Duration.ofDays(7))
                .sameSite("Lax")
                .build();

        return ResponseEntity.ok()
                .header(HttpHeaders.SET_COOKIE, refreshCookie.toString())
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

        // Xóa cookie phía browser bằng maxAge(0)
        ResponseCookie cleanCookie = ResponseCookie.from("refreshToken", "")
                .httpOnly(true)
                .secure(cookieSecure)
                .path("/api/v1/auth")
                .maxAge(0)
                .sameSite("Lax")
                .build();

        return ResponseEntity.ok()
                .header(HttpHeaders.SET_COOKIE, cleanCookie.toString())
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
}
