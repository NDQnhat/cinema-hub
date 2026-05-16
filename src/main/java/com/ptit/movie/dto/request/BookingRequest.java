package com.ptit.movie.dto.request;

import jakarta.validation.constraints.NotEmpty;
import jakarta.validation.constraints.NotNull;

import java.util.List;

public record BookingRequest(
        @NotNull(message = "userId is required")
        Long userId,

        @NotNull(message = "showtimeId is required")
        Long showtimeId,

        @NotEmpty(message = "seatIds must not be empty")
        List<Long> seatIds
) {
}
