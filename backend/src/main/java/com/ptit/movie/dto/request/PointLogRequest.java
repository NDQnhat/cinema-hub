package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.PointActionType;

public record PointLogRequest(
        Long userId,
        Long bookingId,
        Integer changeAmount,
        PointActionType actionType,
        String reason
) {
}

