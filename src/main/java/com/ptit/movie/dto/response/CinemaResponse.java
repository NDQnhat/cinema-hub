package com.ptit.movie.dto.response;

import java.time.LocalDateTime;

public record CinemaResponse(
        Long id,
        String name,
        String slug,
        String logoUrl,
        String description,
        Boolean isActive,
        LocalDateTime createdAt
) {
}

