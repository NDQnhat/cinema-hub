package com.ptit.movie.dto.response;

import java.time.LocalDateTime;

public record RefreshTokenResponse(
        Long id,
        Long userId,
        String tokenHash,
        String deviceInfo,
        String ipAddress,
        LocalDateTime expiresAt,
        LocalDateTime createdAt
) {
}

