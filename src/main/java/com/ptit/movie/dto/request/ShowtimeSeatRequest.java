package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import java.math.BigDecimal;
import java.time.LocalDateTime;

public record ShowtimeSeatRequest(
        Long showtimeId,
        Long seatId,
        ShowtimeSeatStatus status,
        BigDecimal price,
        LocalDateTime bookedAt
) {
}

