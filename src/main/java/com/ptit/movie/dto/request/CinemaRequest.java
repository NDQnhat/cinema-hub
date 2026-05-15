package com.ptit.movie.dto.request;

public record CinemaRequest(
        String name,
        String slug,
        String logoUrl,
        String description,
        Boolean isActive
) {
}

