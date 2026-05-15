package com.ptit.movie.dto.request;

import java.time.LocalDateTime;

public record SeatHoldRequest(
        Long showtimeSeatId,
        Long userId,
        LocalDateTime expiredAt
) {
}

