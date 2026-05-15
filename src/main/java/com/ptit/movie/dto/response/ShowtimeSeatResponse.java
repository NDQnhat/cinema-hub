package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import java.math.BigDecimal;
import java.time.LocalDateTime;

public record ShowtimeSeatResponse(
        Long id,
        Long showtimeId,
        Long seatId,
        ShowtimeSeatStatus status,
        BigDecimal price,
        LocalDateTime bookedAt
) {
}

