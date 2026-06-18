package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.LoginRequest;
import com.ptit.movie.dto.request.RefreshTokenRequest;
import com.ptit.movie.dto.request.RegisterRequest;
import com.ptit.movie.dto.response.LoginResponse;
import com.ptit.movie.dto.response.UserResponse;
import com.ptit.movie.entity.RefreshToken;
import com.ptit.movie.entity.Role;
import com.ptit.movie.entity.User;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.RefreshTokenRepository;
import com.ptit.movie.repository.RoleRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.security.jwt.JwtUtil;
import com.ptit.movie.service.AuthService;
import lombok.RequiredArgsConstructor;
import org.springframework.security.authentication.AuthenticationManager;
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
        if (userRepository.existsByEmail(request.email())) {
            throw new RuntimeException("Email is already taken");
        }

        Role role = roleRepository.findBySlug(roleSlug)
                .orElseThrow(() -> new ResourceNotFoundException(roleMissingMessage));

        User user = User.builder()
                .fullName(request.fullName())
                .email(request.email())
                .phone(request.phone())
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
        User user = userRepository.findByEmail(request.email())
                .orElseThrow(() -> new RuntimeException("Invalid email or password"));

        if (!user.getIsActive()) {
            throw new RuntimeException("Account is disabled");
        }

        authenticationManager.authenticate(
                new UsernamePasswordAuthenticationToken(request.email(), request.password())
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

        if (!jwtUtil.validateToken(token)) {
            throw new BusinessException("Invalid refresh token");
        }

        RefreshToken refreshToken = refreshTokenRepository.findByToken(token)
                .orElseThrow(() -> new ResourceNotFoundException("Refresh token not found"));

        if (refreshToken.getIsRevoked() || refreshToken.getExpiryDate().isBefore(LocalDateTime.now())) {
            throw new BusinessException("Refresh token is expired or revoked");
        }

        User user = refreshToken.getUser();
        if (!user.getIsActive()) {
            throw new RuntimeException("Account is disabled");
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
}
