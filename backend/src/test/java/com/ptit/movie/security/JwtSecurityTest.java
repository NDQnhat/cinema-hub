package com.ptit.movie.security;

import com.ptit.movie.entity.Role;
import com.ptit.movie.entity.User;
import com.ptit.movie.filter.JwtAuthFilter;
import com.ptit.movie.security.config.CustomUserDetails;
import com.ptit.movie.security.config.CustomUserDetailsService;
import com.ptit.movie.security.jwt.JwtUtil;
import jakarta.servlet.FilterChain;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.mock.web.MockHttpServletRequest;
import org.springframework.mock.web.MockHttpServletResponse;
import org.springframework.security.core.context.SecurityContextHolder;
import org.springframework.test.util.ReflectionTestUtils;

import java.util.Set;

import static org.assertj.core.api.Assertions.assertThat;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class JwtSecurityTest {

    private JwtUtil jwtUtil;

    @Mock
    private CustomUserDetailsService userDetailsService;

    @Mock
    private FilterChain filterChain;

    private JwtAuthFilter jwtAuthFilter;

    @BeforeEach
    void setUp() {
        jwtUtil = new JwtUtil();
        ReflectionTestUtils.setField(jwtUtil, "jwtSecret", "super_secret_test_key_at_least_32_characters_long");
        ReflectionTestUtils.setField(jwtUtil, "jwtExpirationMs", 900_000L);
        ReflectionTestUtils.setField(jwtUtil, "refreshExpirationMs", 604_800_000L);
        jwtAuthFilter = new JwtAuthFilter(jwtUtil, userDetailsService);
        SecurityContextHolder.clearContext();
    }

    @AfterEach
    void tearDown() {
        SecurityContextHolder.clearContext();
    }

    @Test
    void refreshToken_mustBeRejectedAsAccessToken() {
        User user = buildUser(true);
        String refreshToken = jwtUtil.generateRefreshToken(user);

        assertThat(jwtUtil.validateRefreshToken(refreshToken)).isTrue();
        assertThat(jwtUtil.validateAccessToken(refreshToken)).isFalse();
    }

    @Test
    void accessToken_mustBeRejectedAsRefreshToken() {
        User user = buildUser(true);
        String accessToken = jwtUtil.generateAccessToken(user);

        assertThat(jwtUtil.validateAccessToken(accessToken)).isTrue();
        assertThat(jwtUtil.validateRefreshToken(accessToken)).isFalse();
    }

    @Test
    void generateRefreshToken_producesUniqueTokensWithinSameMillisecond() {
        User user = buildUser(true);
        String token1 = jwtUtil.generateRefreshToken(user);
        String token2 = jwtUtil.generateRefreshToken(user);

        assertThat(token1).isNotEqualTo(token2);
    }

    @Test
    void jwtAuthFilter_rejectsDisabledUserEvenWithValidAccessToken() throws Exception {
        User bannedUser = buildUser(false);
        String accessToken = jwtUtil.generateAccessToken(bannedUser);
        when(userDetailsService.loadUserByUsername("user@test.com"))
                .thenReturn(new CustomUserDetails(bannedUser));

        MockHttpServletRequest request = new MockHttpServletRequest();
        request.addHeader("Authorization", "Bearer " + accessToken);
        MockHttpServletResponse response = new MockHttpServletResponse();

        jwtAuthFilter.doFilter(request, response, filterChain);

        assertThat(SecurityContextHolder.getContext().getAuthentication()).isNull();
        verify(filterChain).doFilter(request, response);
    }

    @Test
    void jwtAuthFilter_rejectsRefreshTokenInAuthorizationHeader() throws Exception {
        User activeUser = buildUser(true);
        String refreshToken = jwtUtil.generateRefreshToken(activeUser);

        MockHttpServletRequest request = new MockHttpServletRequest();
        request.addHeader("Authorization", "Bearer " + refreshToken);
        MockHttpServletResponse response = new MockHttpServletResponse();

        jwtAuthFilter.doFilter(request, response, filterChain);

        assertThat(SecurityContextHolder.getContext().getAuthentication()).isNull();
        verifyNoInteractions(userDetailsService);
        verify(filterChain).doFilter(request, response);
    }

    @Test
    void jwtAuthFilter_authenticatesActiveUserWithValidAccessToken() throws Exception {
        User activeUser = buildUser(true);
        String accessToken = jwtUtil.generateAccessToken(activeUser);
        when(userDetailsService.loadUserByUsername("user@test.com"))
                .thenReturn(new CustomUserDetails(activeUser));

        MockHttpServletRequest request = new MockHttpServletRequest();
        request.addHeader("Authorization", "Bearer " + accessToken);
        MockHttpServletResponse response = new MockHttpServletResponse();

        jwtAuthFilter.doFilter(request, response, filterChain);

        assertThat(SecurityContextHolder.getContext().getAuthentication()).isNotNull();
        assertThat(SecurityContextHolder.getContext().getAuthentication().getName()).isEqualTo("user@test.com");
    }

    private User buildUser(boolean active) {
        Role role = Role.builder().id(3).name("Customer").slug("ROLE_USER").build();
        return User.builder()
                .id(1L)
                .email("user@test.com")
                .passwordHash("hashed")
                .isActive(active)
                .roles(Set.of(role))
                .build();
    }
}
