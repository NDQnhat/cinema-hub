package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.AgeRating;
import com.ptit.movie.entity.enums.MovieStatus;
import java.math.BigDecimal;
import java.time.LocalDate;

public record MovieRequest(
        String title,
        String originalTitle,
        String slug,
        String description,
        Integer durationMinutes,
        String language,
        String subtitle,
        String director,
        String cast,
        String country,
        AgeRating ageRating,
        String posterUrl,
        String bannerUrl,
        String trailerUrl,
        LocalDate releaseDate,
        LocalDate endDate,
        MovieStatus status,
        BigDecimal imdbRating,
        Boolean is3d
) {
}

