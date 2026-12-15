package com.ptit.movie.dto.response;

import java.time.LocalDateTime;

public record ReviewResponse(
        Long id,
        Long userId,
        Long movieId,
        Integer rating,
        String comment,
        Boolean isSpoiler,
        LocalDateTime createdAt,
        String userName,
        String userAvatar
) {
    // Backward-compatible 7-argument constructor
    public ReviewResponse(
            Long id,
            Long userId,
            Long movieId,
            Integer rating,
            String comment,
            Boolean isSpoiler,
            LocalDateTime createdAt
    ) {
        this(id, userId, movieId, rating, comment, isSpoiler, createdAt, null, null);
    }
}
