package com.ptit.movie.dto.request;

import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.PositiveOrZero;

import java.math.BigDecimal;
import java.time.LocalDateTime;

public record ShowtimeCreateRequest(
        @NotNull(message = "movieId is required")
        Long movieId,

        @NotNull(message = "roomId is required")
        Long roomId,

        @NotNull(message = "startTime is required")
        LocalDateTime startTime,

        @NotNull(message = "basePrice is required")
        @PositiveOrZero(message = "basePrice must be greater than or equal to 0")
        BigDecimal basePrice
) {
}
