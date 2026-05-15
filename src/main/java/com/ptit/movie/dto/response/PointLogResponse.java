package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.PointActionType;
import java.time.LocalDateTime;

public record PointLogResponse(
        Long id,
        Long userId,
        Long bookingId,
        Integer changeAmount,
        PointActionType actionType,
        String reason,
        LocalDateTime createdAt
) {
}

