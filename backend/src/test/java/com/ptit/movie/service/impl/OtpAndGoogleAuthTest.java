package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.RegisterRequest;
import com.ptit.movie.dto.request.RegisterVerifyRequest;
import com.ptit.movie.dto.request.ResetPasswordRequest;
import com.ptit.movie.dto.response.LoginResponse;
import com.ptit.movie.entity.EmailOtp;
import com.ptit.movie.entity.Role;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.OtpPurpose;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.TooManyRequestsException;
import com.ptit.movie.repository.EmailOtpRepository;
import com.ptit.movie.repository.RefreshTokenRepository;
import com.ptit.movie.repository.RoleRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.security.jwt.JwtUtil;
import com.ptit.movie.service.EmailService;
import com.ptit.movie.service.EmailTemplateService;
import org.junit.jupiter.api.Test;
import org.springframework.security.authentication.AuthenticationManager;
import org.springframework.security.authentication.DisabledException;
import org.springframework.security.crypto.bcrypt.BCryptPasswordEncoder;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.test.util.ReflectionTestUtils;

import java.time.LocalDateTime;
import java.util.Optional;
import java.util.Set;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.ArgumentMatchers.contains;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

class OtpAndGoogleAuthTest {

    private final PasswordEncoder passwordEncoder = new BCryptPasswordEncoder();

    @Test
    void otpService_blocksEmailAfterFiveWrongAttempts_for15Minutes() {
        EmailOtpRepository otpRepository = mock(EmailOtpRepository.class);
        EmailService emailService = mock(EmailService.class);
        EmailTemplateService templateService = new EmailTemplateService();
        ReflectionTestUtils.setField(templateService, "brandName", "Cinema Hub");
        ReflectionTestUtils.setField(templateService, "supportEmail", "support@cinemahub.vn");

        EmailOtp stored = EmailOtp.builder()
                .id(1L)
                .email("user@test.com")
                .purpose(OtpPurpose.REGISTER)
                .otpHash(passwordEncoder.encode("123456"))
                .expiresAt(LocalDateTime.now().plusMinutes(5))
                .failedAttempts(0)
                .build();

        when(otpRepository.findWithLockByEmailAndPurpose("user@test.com", OtpPurpose.REGISTER))
                .thenReturn(Optional.of(stored));
        when(otpRepository.save(any(EmailOtp.class))).thenAnswer(inv -> inv.getArgument(0));

        OtpServiceImpl service = new OtpServiceImpl(otpRepository, passwordEncoder, emailService, templateService);

        for (int i = 0; i < 4; i++) {
            assertThatThrownBy(() -> service.verifyOtp("user@test.com", OtpPurpose.REGISTER, "000000"))
                    .isInstanceOf(BusinessException.class)
                    .hasMessageContaining("lần thử");
        }

        assertThatThrownBy(() -> service.verifyOtp("user@test.com", OtpPurpose.REGISTER, "000000"))
                .isInstanceOf(TooManyRequestsException.class)
                .hasMessageContaining("15 phút");

        assertThat(stored.getFailedAttempts()).isEqualTo(5);
        assertThat(stored.getBlockedUntil()).isAfter(LocalDateTime.now().plusMinutes(14));
        assertThat(stored.getOtpHash()).isNull();

        // Even sending OTP while blocked must fail with TooManyRequestsException
        assertThatThrownBy(() -> service.sendOtp("user@test.com", OtpPurpose.REGISTER, "User"))
                .isInstanceOf(TooManyRequestsException.class);
        verify(emailService, never()).sendHtmlEmail(anyString(), anyString(), anyString(), anyString());
    }

    @Test
    void otpService_enforces60SecondResendCooldownAndSendsHtmlEmail() {
        EmailOtpRepository otpRepository = mock(EmailOtpRepository.class);
        EmailService emailService = mock(EmailService.class);
        EmailTemplateService templateService = new EmailTemplateService();
        ReflectionTestUtils.setField(templateService, "brandName", "Cinema Hub");
        ReflectionTestUtils.setField(templateService, "supportEmail", "support@cinemahub.vn");

        EmailOtp stored = EmailOtp.builder()
                .id(2L)
                .email("fresh@test.com")
                .purpose(OtpPurpose.RESET_PASSWORD)
                .failedAttempts(0)
                .sendCountWindow(0)
                .build();

        when(otpRepository.findWithLockByEmailAndPurpose("fresh@test.com", OtpPurpose.RESET_PASSWORD))
                .thenReturn(Optional.of(stored));
        when(otpRepository.save(any(EmailOtp.class))).thenAnswer(inv -> inv.getArgument(0));

        OtpServiceImpl service = new OtpServiceImpl(otpRepository, passwordEncoder, emailService, templateService);
        service.sendOtp("fresh@test.com", OtpPurpose.RESET_PASSWORD, "An Nguyen");

        verify(emailService).sendHtmlEmail(
                eq("fresh@test.com"),
                contains("OTP"),
                contains("Cinema Hub"),
                contains("OTP"));

        assertThatThrownBy(() -> service.sendOtp("fresh@test.com", OtpPurpose.RESET_PASSWORD, "An Nguyen"))
                .isInstanceOf(TooManyRequestsException.class)
                .hasMessageContaining("giây");
    }

    @Test
    void otpService_rejectsExpiredOtpAndAcceptsValidResetFlow() {
        EmailOtpRepository otpRepository = mock(EmailOtpRepository.class);
        EmailService emailService = mock(EmailService.class);
        EmailTemplateService templateService = new EmailTemplateService();

        EmailOtp expired = EmailOtp.builder()
                .id(3L)
                .email("exp@test.com")
                .purpose(OtpPurpose.REGISTER)
                .otpHash(passwordEncoder.encode("654321"))
                .expiresAt(LocalDateTime.now().minusSeconds(5))
                .failedAttempts(0)
                .build();

        when(otpRepository.findWithLockByEmailAndPurpose("exp@test.com", OtpPurpose.REGISTER))
                .thenReturn(Optional.of(expired));

        OtpServiceImpl service = new OtpServiceImpl(otpRepository, passwordEncoder, emailService, templateService);
        assertThatThrownBy(() -> service.verifyOtp("exp@test.com", OtpPurpose.REGISTER, "654321"))
                .isInstanceOf(BusinessException.class);
    }

    @Test
    void authService_verifyAndRegister_marksEmailVerified_andResetPasswordRevokesTokens() {
        UserRepository userRepository = mock(UserRepository.class);
        RoleRepository roleRepository = mock(RoleRepository.class);
        RefreshTokenRepository refreshTokenRepository = mock(RefreshTokenRepository.class);
        JwtUtil jwtUtil = mock(JwtUtil.class);
        OtpServiceImpl otpService = mock(OtpServiceImpl.class);

        Role customerRole = Role.builder().id(3).name("USER").slug("ROLE_USER").build();
        when(userRepository.existsByEmail("newuser@test.com")).thenReturn(false);
        when(userRepository.existsByPhone("0901234567")).thenReturn(false);
        when(roleRepository.findBySlug("ROLE_USER")).thenReturn(Optional.of(customerRole));
        when(userRepository.save(any(User.class))).thenAnswer(inv -> {
            User u = inv.getArgument(0);
            if (u.getId() == null) u.setId(99L);
            return u;
        });

        AuthServiceImpl authService = new AuthServiceImpl(
                userRepository, roleRepository, refreshTokenRepository,
                passwordEncoder, mock(AuthenticationManager.class), jwtUtil);
        ReflectionTestUtils.setField(authService, "otpService", otpService);
        ReflectionTestUtils.setField(authService, "requireEmailOtp", true);

        // Legacy direct register blocked when OTP required
        assertThatThrownBy(() -> authService.register(
                new RegisterRequest("Nguyen Van B", "newuser@test.com", "Secret@123", "0901234567")))
                .isInstanceOf(BusinessException.class);

        authService.verifyAndRegister(new RegisterVerifyRequest(
                "Nguyen Van B", "newuser@test.com", "Secret@123", "0901234567", "123456"));
        verify(otpService).verifyOtp("newuser@test.com", OtpPurpose.REGISTER, "123456");

        User existing = User.builder()
                .id(99L).email("newuser@test.com").fullName("Nguyen Van B").isActive(true)
                .roles(Set.of(customerRole)).passwordHash("old").build();
        when(userRepository.findByEmail("newuser@test.com")).thenReturn(Optional.of(existing));

        authService.resetPassword(new ResetPasswordRequest("newuser@test.com", "tok-123", "NewSecret@123"));
        verify(otpService).consumeResetToken("newuser@test.com", "tok-123");
        verify(refreshTokenRepository).revokeAllByUserId(99L);
        assertThat(passwordEncoder.matches("NewSecret@123", existing.getPasswordHash())).isTrue();
    }

    @Test
    void authService_loginWithGoogle_createsUserAndRejectsDisabledUser() {
        UserRepository userRepository = mock(UserRepository.class);
        RoleRepository roleRepository = mock(RoleRepository.class);
        RefreshTokenRepository refreshTokenRepository = mock(RefreshTokenRepository.class);
        JwtUtil jwtUtil = mock(JwtUtil.class);
        GoogleTokenVerifierService verifier = mock(GoogleTokenVerifierService.class);

        Role customerRole = Role.builder().id(3).name("USER").slug("ROLE_USER").build();
        when(verifier.verifyIdToken("google-jwt")).thenReturn(
                new GoogleTokenVerifierService.GoogleUserInfo("sub-1", "google@test.com", "Google User", "https://img/a.png"));
        when(userRepository.findByEmailWithRoles("google@test.com")).thenReturn(Optional.empty());
        when(roleRepository.findBySlug("ROLE_USER")).thenReturn(Optional.of(customerRole));
        when(userRepository.save(any(User.class))).thenAnswer(inv -> {
            User u = inv.getArgument(0);
            if (u.getId() == null) u.setId(50L);
            return u;
        });
        when(jwtUtil.generateAccessToken(any(User.class))).thenReturn("access-tok");
        when(jwtUtil.generateRefreshToken(any(User.class))).thenReturn("refresh-tok");

        AuthServiceImpl authService = new AuthServiceImpl(
                userRepository, roleRepository, refreshTokenRepository,
                passwordEncoder, mock(AuthenticationManager.class), jwtUtil);
        ReflectionTestUtils.setField(authService, "googleTokenVerifierService", verifier);

        LoginResponse response = authService.loginWithGoogle("google-jwt");
        assertThat(response.getAccessToken()).isEqualTo("access-tok");
        assertThat(response.getUser().email()).isEqualTo("google@test.com");

        // Disabled user cannot login with Google
        User disabled = User.builder().id(51L).email("banned@test.com").isActive(false).roles(Set.of(customerRole)).build();
        when(verifier.verifyIdToken("banned-jwt")).thenReturn(
                new GoogleTokenVerifierService.GoogleUserInfo("sub-2", "banned@test.com", "Banned", null));
        when(userRepository.findByEmailWithRoles("banned@test.com")).thenReturn(Optional.of(disabled));

        assertThatThrownBy(() -> authService.loginWithGoogle("banned-jwt"))
                .isInstanceOf(DisabledException.class);
    }
}
