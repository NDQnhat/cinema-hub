package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.LoginRequest;
import com.ptit.movie.entity.User;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.UserRepository;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.security.authentication.AuthenticationManager;
import org.springframework.security.authentication.BadCredentialsException;
import org.springframework.security.authentication.DisabledException;

import java.util.Optional;
import java.util.Set;

import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.when;

/**
 * Unit tests cho luồng xác thực — đảm bảo đúng business rule khi login thất bại.
 */
@ExtendWith(MockitoExtension.class)
class AuthServiceImplTest {

    @Mock
    private UserRepository userRepository;

    @Mock
    private AuthenticationManager authenticationManager;

    @InjectMocks
    private AuthServiceImpl authService;

    @Test
    void login_shouldThrowResourceNotFoundException_whenEmailNotFound() {
        LoginRequest req = new LoginRequest("unknown@test.com", "password");
        when(userRepository.findByEmail(req.email())).thenReturn(Optional.empty());

        assertThatThrownBy(() -> authService.login(req))
                .isInstanceOf(ResourceNotFoundException.class);
    }

    @Test
    void login_shouldThrowBadCredentialsException_whenPasswordDoesNotMatch() {
        User user = buildActiveUser();
        LoginRequest req = new LoginRequest("user@test.com", "wrong");
        when(userRepository.findByEmail(req.email())).thenReturn(Optional.of(user));
        when(authenticationManager.authenticate(any())).thenThrow(new BadCredentialsException("Bad credentials"));

        assertThatThrownBy(() -> authService.login(req))
                .isInstanceOf(BadCredentialsException.class);
    }

    @Test
    void login_shouldThrowDisabledException_whenAccountIsInactive() {
        User user = buildInactiveUser();
        LoginRequest req = new LoginRequest("user@test.com", "password");
        when(userRepository.findByEmail(req.email())).thenReturn(Optional.of(user));

        assertThatThrownBy(() -> authService.login(req))
                .isInstanceOf(DisabledException.class);
    }

    // ---- Helpers ----

    private User buildActiveUser() {
        User u = new User();
        u.setId(1L);
        u.setEmail("user@test.com");
        u.setPasswordHash("hashed");
        u.setIsActive(true);
        u.setRoles(Set.of());
        return u;
    }

    private User buildInactiveUser() {
        User u = buildActiveUser();
        u.setIsActive(false);
        return u;
    }
}
