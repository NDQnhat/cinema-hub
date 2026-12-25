package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.NotificationType;
import java.time.LocalDateTime;

public record NotificationResponse(
        Long id,
        Long userId,
        String title,
        String message,
        NotificationType type,
        String metadata,
        Boolean isRead,
        LocalDateTime createdAt
) {
}

