package com.ptit.movie.dto.request;

import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;

public record ReviewRequest(
        @NotNull(message = "userId is required")
        Long userId,

        @NotNull(message = "movieId is required")
        Long movieId,

        @NotNull(message = "rating is required")
        @Min(value = 1, message = "rating must be at least 1")
        @Max(value = 5, message = "rating must be at most 5")
        Integer rating,

        @NotBlank(message = "comment must not be blank")
        String comment,

        Boolean isSpoiler
) {
}
