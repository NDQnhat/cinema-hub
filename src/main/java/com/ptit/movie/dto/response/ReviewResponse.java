package com.ptit.movie.dto.response;

import java.time.LocalDateTime;

public record ReviewResponse(
        Long id,
        Long userId,
        Long movieId,
        Integer rating,
        String comment,
        Boolean isSpoiler,
        LocalDateTime createdAt
) {
}

