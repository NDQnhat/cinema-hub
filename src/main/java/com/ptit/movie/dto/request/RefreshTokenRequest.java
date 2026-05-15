package com.ptit.movie.dto.request;

import java.time.LocalDateTime;

public record RefreshTokenRequest(
        Long userId,
        String tokenHash,
        String deviceInfo,
        String ipAddress,
        LocalDateTime expiresAt
) {
}

