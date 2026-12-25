package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.NotificationType;

public record NotificationRequest(
        Long userId,
        String title,
        String message,
        NotificationType type,
        String metadata,
        Boolean isRead
) {
}

