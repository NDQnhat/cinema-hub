package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.ShowtimeStatus;
import jakarta.validation.constraints.PositiveOrZero;
import java.math.BigDecimal;
import java.time.LocalDateTime;

public record ShowtimeRequest(
        Long movieId,
        Long roomId,
        LocalDateTime startTime,
        LocalDateTime endTime,
        @PositiveOrZero(message = "basePrice must be greater than or equal to 0")
        BigDecimal basePrice,
        ShowtimeStatus status
) {
}
