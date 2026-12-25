package com.ptit.movie.dto.request;

import jakarta.validation.constraints.NotBlank;

public record GenreRequest(
        @NotBlank(message = "name is required")
        String name,
        String slug
) {
}

