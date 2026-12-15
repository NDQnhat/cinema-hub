package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.LoginRequest;
import com.ptit.movie.dto.request.RefreshTokenRequest;
import com.ptit.movie.dto.request.RegisterRequest;
import com.ptit.movie.dto.request.RegisterVerifyRequest;
import com.ptit.movie.dto.request.ResetPasswordRequest;
import com.ptit.movie.dto.request.UpdateProfileRequest;
import com.ptit.movie.dto.response.LoginResponse;
import com.ptit.movie.dto.response.UserResponse;
import com.ptit.movie.entity.RefreshToken;
import com.ptit.movie.entity.Role;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.NotificationType;
import com.ptit.movie.entity.enums.OtpPurpose;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ConflictException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.RefreshTokenRepository;
import com.ptit.movie.repository.RoleRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.security.jwt.JwtUtil;
import com.ptit.movie.service.AuthService;
import com.ptit.movie.service.NotificationService;
import com.ptit.movie.service.OtpService;
import lombok.RequiredArgsConstructor;
import net.javacrumbs.shedlock.spring.annotation.SchedulerLock;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.security.authentication.AuthenticationManager;
import org.springframework.security.authentication.BadCredentialsException;
import org.springframework.security.authentication.DisabledException;
import org.springframework.security.authentication.UsernamePasswordAuthenticationToken;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.util.StringUtils;

import java.time.LocalDateTime;
import java.util.Collections;
import java.util.Map;
import java.util.Optional;
import java.util.UUID;

@Service
@RequiredArgsConstructor
public class AuthServiceImpl implements AuthService {

    private final UserRepository userRepository;
    private final RoleRepository roleRepository;
    private final RefreshTokenRepository refreshTokenRepository;
    private final PasswordEncoder passwordEncoder;
    private final AuthenticationManager authenticationManager;
    private final JwtUtil jwtUtil;

    @Autowired(required = false)
    private OtpService otpService;

    @Autowired(required = false)
    private GoogleTokenVerifierService googleTokenVerifierService;

    @Autowired(required = false)
    private NotificationService notificationService;

    @Value("${app.auth.require-email-otp:false}")
    private boolean requireEmailOtp = false;

    // Đăng ký tài khoản mới — kiểm tra trùng email, gán role mặc định ROLE_USER
    @Override
    @Transactional
    public void register(RegisterRequest request) {
        if (requireEmailOtp) {
            throw new BusinessException("Vui lòng xác thực email bằng mã OTP qua /auth/register/send-otp và /auth/register/verify");
        }
        registerWithRole(request.fullName(), request.email(), request.phone(), request.password(), "ROLE_USER", "Default role not found: ROLE_USER", false);
    }

    @Override
    @Transactional
    public void sendRegistrationOtp(RegisterRequest request) {
        String normalizedEmail = request.email() != null ? request.email().trim().toLowerCase() : null;
        if (userRepository.existsByEmail(normalizedEmail)) {
            throw new ConflictException("Email đã được sử dụng");
        }
        String normalizedPhone = normalizePhone(request.phone());
        if (StringUtils.hasText(normalizedPhone) && userRepository.existsByPhone(normalizedPhone)) {
            throw new ConflictException("Số điện thoại đã được sử dụng");
        }
        if (otpService == null) {
            throw new BusinessException("Dịch vụ OTP chưa sẵn sàng");
        }
        otpService.sendOtp(normalizedEmail, OtpPurpose.REGISTER, request.fullName());
    }

    @Override
    @Transactional
    public void verifyAndRegister(RegisterVerifyRequest request) {
        if (otpService == null) {
            throw new BusinessException("Dịch vụ OTP chưa sẵn sàng");
        }
        String normalizedEmail = request.email().trim().toLowerCase();
        otpService.verifyOtp(normalizedEmail, OtpPurpose.REGISTER, request.otp());
        registerWithRole(
                request.fullName(),
                normalizedEmail,
                request.phone(),
                request.password(),
                "ROLE_USER",
                "Default role not found: ROLE_USER",
                true
        );
    }

    @Override
    @Transactional
    public void registerStaff(RegisterRequest request) {
        registerWithRole(request.fullName(), request.email(), request.phone(), request.password(), "ROLE_STAFF", "Staff role not found: ROLE_STAFF", true);
    }

    private void registerWithRole(
            String fullName,
            String email,
            String phone,
            String rawPassword,
            String roleSlug,
            String roleMissingMessage,
            boolean markVerified) {
        String normalizedEmail = email != null ? email.trim().toLowerCase() : null;
        if (userRepository.existsByEmail(normalizedEmail)) {
            throw new ConflictException("Email đã được sử dụng");
        }
        String normalizedPhone = normalizePhone(phone);
        if (StringUtils.hasText(normalizedPhone) && userRepository.existsByPhone(normalizedPhone)) {
            throw new ConflictException("Số điện thoại đã được sử dụng");
        }

        Role role = roleRepository.findBySlug(roleSlug)
                .orElseThrow(() -> new ResourceNotFoundException(roleMissingMessage));

        User user = User.builder()
                .fullName(fullName.trim())
                .email(normalizedEmail)
                .phone(normalizedPhone)
                .passwordHash(passwordEncoder.encode(rawPassword))
                .roles(Collections.singleton(role))
                .isActive(true)
                .authProvider("LOCAL")
                .emailVerifiedAt(markVerified ? LocalDateTime.now() : null)
                .build();

        User savedUser = userRepository.save(user);
        if (notificationService != null && "ROLE_USER".equals(roleSlug)) {
            notificationService.createNotificationSafe(
                    savedUser.getId(),
                    "Chào mừng đến với Cinema Hub!",
                    "Tài khoản của bạn đã sẵn sàng. Đặt vé ngay để trải nghiệm điện ảnh đỉnh cao và tích điểm thành viên.",
                    NotificationType.SYSTEM,
                    Map.of("kind", "WELCOME")
            );
        }
    }

    // Xác thực đăng nhập — cấp access token (15p) và refresh token (7 ngày)
    @Override
    @Transactional
    public LoginResponse login(LoginRequest request) {
        String normalizedEmail = request.email() != null ? request.email().trim().toLowerCase() : null;
        User user = userRepository.findByEmail(normalizedEmail)
                .orElseThrow(() -> new ResourceNotFoundException("Email khong ton tai"));

        if (!Boolean.TRUE.equals(user.getIsActive())) {
            throw new DisabledException("Tài khoản đã bị vô hiệu hóa");
        }

        authenticationManager.authenticate(
                new UsernamePasswordAuthenticationToken(normalizedEmail, request.password())
        );

        return issueTokensForUser(user);
    }

    @Override
    @Transactional
    public LoginResponse loginWithGoogle(String idToken) {
        if (googleTokenVerifierService == null) {
            throw new BusinessException("Đăng nhập Google chưa được kích hoạt");
        }
        GoogleTokenVerifierService.GoogleUserInfo info = googleTokenVerifierService.verifyIdToken(idToken);
        LocalDateTime now = LocalDateTime.now();

        User user = userRepository.findByEmailWithRoles(info.email()).orElse(null);
        if (user == null) {
            Role role = roleRepository.findBySlug("ROLE_USER")
                    .orElseThrow(() -> new ResourceNotFoundException("Default role not found: ROLE_USER"));
            user = User.builder()
                    .fullName(info.fullName())
                    .email(info.email())
                    .passwordHash(passwordEncoder.encode(UUID.randomUUID().toString()))
                    .avatarUrl(info.avatarUrl())
                    .roles(Collections.singleton(role))
                    .isActive(true)
                    .authProvider("GOOGLE")
                    .providerId(info.sub())
                    .emailVerifiedAt(now)
                    .build();
            user = userRepository.save(user);
        } else {
            if (!Boolean.TRUE.equals(user.getIsActive())) {
                throw new DisabledException("Tài khoản đã bị vô hiệu hóa");
            }
            if (user.getEmailVerifiedAt() == null) {
                user.setEmailVerifiedAt(now);
            }
            if (!StringUtils.hasText(user.getProviderId())) {
                user.setProviderId(info.sub());
            }
            if (!StringUtils.hasText(user.getAuthProvider())) {
                user.setAuthProvider("GOOGLE");
            }
            if (!StringUtils.hasText(user.getAvatarUrl()) && StringUtils.hasText(info.avatarUrl())) {
                user.setAvatarUrl(info.avatarUrl());
            }
        }

        return issueTokensForUser(user);
    }

    private LoginResponse issueTokensForUser(User user) {
        user.setLastLoginAt(LocalDateTime.now());
        user = userRepository.save(user);

        String accessToken = jwtUtil.generateAccessToken(user);
        String refreshTokenStr = jwtUtil.generateRefreshToken(user);

        RefreshToken refreshToken = RefreshToken.builder()
                .user(user)
                .token(refreshTokenStr)
                .expiryDate(LocalDateTime.now().plusDays(7))
                .isRevoked(false)
                .build();
        refreshTokenRepository.save(refreshToken);

        return LoginResponse.builder()
                .accessToken(accessToken)
                .refreshToken(refreshTokenStr)
                .user(mapToUserResponse(user))
                .build();
    }

    // Làm mới token — thu hồi token cũ, cấp cặp token mới (Token Rotation)
    @Override
    @Transactional
    public LoginResponse refreshToken(RefreshTokenRequest request) {
        String token = request.refreshToken();

        if (!jwtUtil.validateRefreshToken(token)) {
            throw new BusinessException("Invalid refresh token");
        }

        RefreshToken refreshToken = refreshTokenRepository.findWithLockByToken(token)
                .orElseThrow(() -> new ResourceNotFoundException("Refresh token not found"));

        if (Boolean.TRUE.equals(refreshToken.getIsRevoked()) || refreshToken.getExpiryDate().isBefore(LocalDateTime.now())) {
            throw new BusinessException("Refresh token is expired or revoked");
        }

        User user = refreshToken.getUser();
        if (!Boolean.TRUE.equals(user.getIsActive())) {
            throw new DisabledException("Tài khoản đã bị vô hiệu hóa");
        }

        // Rotate token
        refreshToken.setIsRevoked(true);
        refreshTokenRepository.save(refreshToken);

        String newAccessToken = jwtUtil.generateAccessToken(user);
        String newRefreshTokenStr = jwtUtil.generateRefreshToken(user);

        RefreshToken newRefreshToken = RefreshToken.builder()
                .user(user)
                .token(newRefreshTokenStr)
                .expiryDate(LocalDateTime.now().plusDays(7))
                .isRevoked(false)
                .build();
        refreshTokenRepository.save(newRefreshToken);

        return LoginResponse.builder()
                .accessToken(newAccessToken)
                .refreshToken(newRefreshTokenStr)
                .user(mapToUserResponse(user))
                .build();
    }

    // Đăng xuất — đánh dấu refresh token là đã thu hồi
    @Override
    @Transactional
    public void logout(RefreshTokenRequest request) {
        Optional<RefreshToken> refreshTokenOpt = refreshTokenRepository.findByToken(request.refreshToken());
        if (refreshTokenOpt.isPresent()) {
            RefreshToken token = refreshTokenOpt.get();
            token.setIsRevoked(true);
            refreshTokenRepository.save(token);
        }
    }

    @Override
    @Transactional(readOnly = true)
    public UserResponse getCurrentUser(Long userId) {
        User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("User not found: " + userId));
        return mapToUserResponse(user);
    }

    @Override
    @Transactional
    public UserResponse updateProfile(Long userId, UpdateProfileRequest request) {
        User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("User not found: " + userId));

        user.setFullName(request.fullName().trim());
        if (request.phone() != null) {
            String normalizedPhone = normalizePhone(request.phone());
            if (!normalizedPhone.isEmpty()) {
                if (userRepository.existsByPhoneAndIdNot(normalizedPhone, userId)) {
                    throw new ConflictException("Số điện thoại đã được sử dụng");
                }
                user.setPhone(normalizedPhone);
            } else {
                user.setPhone(null);
            }
        }

        User saved = userRepository.save(user);
        return mapToUserResponse(saved);
    }

    @Override
    @Transactional
    public void changePassword(Long userId, String oldPassword, String newPassword) {
        User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("User not found: " + userId));

        if (!passwordEncoder.matches(oldPassword, user.getPasswordHash())) {
            throw new BadCredentialsException("Mat khau hien tai khong dung");
        }
        if (passwordEncoder.matches(newPassword, user.getPasswordHash())) {
            throw new BusinessException("Mat khau moi phai khac mat khau hien tai");
        }

        user.setPasswordHash(passwordEncoder.encode(newPassword));
        userRepository.save(user);
        refreshTokenRepository.revokeAllByUserId(userId);
    }

    @Override
    @Transactional
    public void requestPasswordResetOtp(String email) {
        if (otpService == null) {
            throw new BusinessException("Dịch vụ OTP chưa sẵn sàng");
        }
        String normalizedEmail = email != null ? email.trim().toLowerCase() : null;
        Optional<User> userOpt = userRepository.findByEmail(normalizedEmail);
        if (userOpt.isPresent() && Boolean.TRUE.equals(userOpt.get().getIsActive())) {
            otpService.sendOtp(normalizedEmail, OtpPurpose.RESET_PASSWORD, userOpt.get().getFullName());
        }
    }

    @Override
    public String verifyPasswordResetOtp(String email, String otp) {
        if (otpService == null) {
            throw new BusinessException("Dịch vụ OTP chưa sẵn sàng");
        }
        return otpService.verifyResetOtpAndIssueToken(email, otp);
    }

    @Override
    @Transactional
    public void resetPassword(ResetPasswordRequest request) {
        if (otpService == null) {
            throw new BusinessException("Dịch vụ OTP chưa sẵn sàng");
        }
        String normalizedEmail = request.email().trim().toLowerCase();
        otpService.consumeResetToken(normalizedEmail, request.resetToken());

        User user = userRepository.findByEmail(normalizedEmail)
                .orElseThrow(() -> new ResourceNotFoundException("Không tìm thấy tài khoản"));

        if (!Boolean.TRUE.equals(user.getIsActive())) {
            throw new DisabledException("Tài khoản đã bị vô hiệu hóa");
        }

        user.setPasswordHash(passwordEncoder.encode(request.newPassword()));
        if (user.getEmailVerifiedAt() == null) {
            user.setEmailVerifiedAt(LocalDateTime.now());
        }
        userRepository.save(user);
        refreshTokenRepository.revokeAllByUserId(user.getId());
        if (notificationService != null) {
            notificationService.createNotificationSafe(
                    user.getId(),
                    "Đặt lại mật khẩu thành công",
                    "Mật khẩu tài khoản Cinema Hub của bạn vừa được thay đổi thành công.",
                    NotificationType.SYSTEM,
                    Map.of("kind", "PASSWORD_RESET")
            );
        }
    }

    // Dọn dẹp refresh token hết hạn hoặc đã thu hồi quá 7 ngày
    @Scheduled(cron = "0 0 3 * * *")
    @SchedulerLock(name = "purgeExpiredRefreshTokens", lockAtMostFor = "10m", lockAtLeastFor = "1m")
    @Transactional
    public void purgeExpiredAndRevokedTokens() {
        LocalDateTime now = LocalDateTime.now();
        refreshTokenRepository.deleteExpiredOrOldRevoked(now, now.minusDays(7));
    }

    private UserResponse mapToUserResponse(User user) {
        String primaryRoleSlug = resolvePrimaryRoleSlug(user);
        return new UserResponse(
                user.getId(),
                user.getEmail(),
                user.getPhone(),
                user.getFullName(),
                user.getAvatarUrl(),
                user.getDateOfBirth(),
                user.getGender(),
                user.getRoles().isEmpty() ? null : user.getRoles().iterator().next().getId(),
                user.getIsActive(),
                user.getEmailVerifiedAt(),
                user.getLastLoginAt(),
                user.getCreatedAt(),
                user.getUpdatedAt(),
                primaryRoleSlug
        );
    }

    private String resolvePrimaryRoleSlug(User user) {
        if (user.getRoles() == null || user.getRoles().isEmpty()) {
            return null;
        }
        return user.getRoles().stream()
                .map(Role::getSlug)
                .filter(s -> "ROLE_ADMIN".equalsIgnoreCase(s))
                .findFirst()
                .or(() -> user.getRoles().stream()
                        .map(Role::getSlug)
                        .filter(s -> "ROLE_STAFF".equalsIgnoreCase(s))
                        .findFirst())
                .orElseGet(() -> user.getRoles().iterator().next().getSlug());
    }

    private String normalizePhone(String phone) {
        return phone == null ? null : phone.replaceAll("\\s+", "");
    }
}
