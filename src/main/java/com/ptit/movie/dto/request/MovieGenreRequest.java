package com.ptit.movie.dto.request;

public record MovieGenreRequest(
        Long movieId,
        Integer genreId
) {
}

