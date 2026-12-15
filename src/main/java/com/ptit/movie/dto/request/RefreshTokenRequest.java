package com.ptit.movie.dto.request;

import com.fasterxml.jackson.annotation.JsonAlias;

// refreshToken là optional trong body khi dùng HttpOnly Cookie; validation được kiểm tra tại controller
public record RefreshTokenRequest(
    @JsonAlias("refresh_token")
    String refreshToken
) {}
