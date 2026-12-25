package com.ptit.movie.dto.request;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Positive;

public record RoomRequest(
        @NotNull(message = "cinemaId is required")
        Long cinemaId,
        @NotBlank(message = "name is required")
        String name,
        @NotBlank(message = "roomType is required")
        String roomType,
        @NotNull(message = "capacity is required")
        @Positive(message = "capacity must be greater than 0")
        Integer capacity,
        @NotNull(message = "isActive is required")
        Boolean isActive
) {
}

