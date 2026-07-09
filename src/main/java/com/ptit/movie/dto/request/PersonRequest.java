package com.ptit.movie.dto.request;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

public record PersonRequest(
        @NotBlank(message = "fullName is required")
        @Size(max = 255, message = "fullName must not exceed 255 characters")
        String fullName,
        @Size(max = 500, message = "avatarUrl must not exceed 500 characters")
        String avatarUrl,
        String bio
) {
}
