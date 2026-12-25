package com.ptit.movie.dto.response;

public record PersonResponse(
        Long id,
        String name,
        String fullName,
        String avatarUrl,
        String bio,
        Long movieCount
) {
}
