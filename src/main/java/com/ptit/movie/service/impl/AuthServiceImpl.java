package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.LoginRequest;
import com.ptit.movie.dto.request.RefreshTokenRequest;
import com.ptit.movie.dto.request.RegisterRequest;
import com.ptit.movie.dto.request.UpdateProfileRequest;
import com.ptit.movie.dto.response.LoginResponse;
import com.ptit.movie.dto.response.UserResponse;
import com.ptit.movie.entity.RefreshToken;
import com.ptit.movie.entity.Role;
import com.ptit.movie.entity.User;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ConflictException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.RefreshTokenRepository;
import com.ptit.movie.repository.RoleRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.security.jwt.JwtUtil;
import com.ptit.movie.service.AuthService;
import lombok.RequiredArgsConstructor;
import net.javacrumbs.shedlock.spring.annotation.SchedulerLock;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.security.authentication.AuthenticationManager;
import org.springframework.security.authentication.BadCredentialsException;
import org.springframework.security.authentication.DisabledException;
import org.springframework.security.authentication.UsernamePasswordAuthenticationToken;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;
import java.util.Collections;
import java.util.Optional;

@Service
@RequiredArgsConstructor
public class AuthServiceImpl implements AuthService {

    private final UserRepository userRepository;
    private final RoleRepository roleRepository;
    private final RefreshTokenRepository refreshTokenRepository;
    private final PasswordEncoder passwordEncoder;
    private final AuthenticationManager authenticationManager;
    private final JwtUtil jwtUtil;

    // Đăng ký tài khoản mới — kiểm tra trùng email, gán role mặc định ROLE_USER
    @Override
    @Transactional
    public void register(RegisterRequest request) {
        registerWithRole(request, "ROLE_USER", "Default role not found: ROLE_USER");
    }

    @Override
    @Transactional
    public void registerStaff(RegisterRequest request) {
        registerWithRole(request, "ROLE_STAFF", "Staff role not found: ROLE_STAFF");
    }

    private void registerWithRole(RegisterRequest request, String roleSlug, String roleMissingMessage) {
        String normalizedEmail = request.email() != null ? request.email().trim().toLowerCase() : null;
        if (userRepository.existsByEmail(normalizedEmail)) {
            throw new ConflictException("Email đã được sử dụng");
        }
        String normalizedPhone = normalizePhone(request.phone());
        if (userRepository.existsByPhone(normalizedPhone)) {
            throw new ConflictException("Số điện thoại đã được sử dụng");
        }

        Role role = roleRepository.findBySlug(roleSlug)
                .orElseThrow(() -> new ResourceNotFoundException(roleMissingMessage));

        User user = User.builder()
                .fullName(request.fullName())
                .email(normalizedEmail)
                .phone(normalizedPhone)
                .passwordHash(passwordEncoder.encode(request.password()))
                .roles(Collections.singleton(role))
                .isActive(true)
                .build();

        userRepository.save(user);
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

        user.setLastLoginAt(LocalDateTime.now());
        userRepository.save(user);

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

    // Dọn dẹp refresh token hết hạn hoặc đã thu hồi quá 7 ngày
    @Scheduled(cron = "0 0 3 * * *")
    @SchedulerLock(name = "purgeExpiredRefreshTokens", lockAtMostFor = "10m", lockAtLeastFor = "1m")
    @Transactional
    public void purgeExpiredAndRevokedTokens() {
        LocalDateTime now = LocalDateTime.now();
        refreshTokenRepository.deleteExpiredOrOldRevoked(now, now.minusDays(7));
    }

    private UserResponse mapToUserResponse(User user) {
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
                user.getUpdatedAt()
        );
    }

    private String normalizePhone(String phone) {
        return phone == null ? null : phone.replaceAll("\\s+", "");
    }
}
