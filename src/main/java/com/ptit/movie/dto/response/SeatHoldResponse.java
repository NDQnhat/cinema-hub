package com.ptit.movie.dto.response;

import java.time.LocalDateTime;

public record SeatHoldResponse(
        Long id,
        Long showtimeSeatId,
        Long userId,
        LocalDateTime expiredAt,
        LocalDateTime createdAt
) {
}

