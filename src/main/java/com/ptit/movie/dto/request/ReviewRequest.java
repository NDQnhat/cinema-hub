package com.ptit.movie.dto.request;

public record ReviewRequest(
        Long userId,
        Long movieId,
        Integer rating,
        String comment,
        Boolean isSpoiler
) {
}

