package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.ShowtimeStatus;
import java.math.BigDecimal;
import java.time.LocalDateTime;

public record ShowtimeRequest(
        Long movieId,
        Long hallId,
        LocalDateTime startTime,
        LocalDateTime endTime,
        BigDecimal basePrice,
        ShowtimeStatus status
) {
}

