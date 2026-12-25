package com.ptit.movie.mapper;

import com.ptit.movie.dto.response.MovieResponseDTO;
import com.ptit.movie.entity.Movie;
import com.ptit.movie.entity.enums.MovieStatus;
import com.ptit.movie.entity.Genre;
import com.ptit.movie.entity.MovieActor;
import org.springframework.stereotype.Component;

import java.time.LocalDate;
import java.util.stream.Collectors;

@Component
public class MovieMapper {
    
    public MovieResponseDTO toResponseDTO(Movie movie) {
        if (movie == null) return null;

        return MovieResponseDTO.builder()
                .id(movie.getId())
                .title(movie.getTitle())
                .description(movie.getDescription())
                .durationMinutes(movie.getDurationMinutes())
                .releaseDate(movie.getReleaseDate())
                .endDate(movie.getEndDate())
                .ageLimit(movie.getAgeLimit())
                .posterUrl(movie.getPosterUrl())
                .trailerUrl(movie.getTrailerUrl())
                .status(resolveStatus(movie))
                .type(movie.getType())
                .country(movie.getCountry())
                .createdAt(movie.getCreatedAt())
                .updatedAt(movie.getUpdatedAt())
                .directorId(movie.getDirector() != null ? movie.getDirector().getId() : null)
                .directorName(movie.getDirector() != null ? movie.getDirector().getFullName() : null)
                .genreIds(movie.getGenres().stream().map(Genre::getId).collect(Collectors.toList()))
                .genreNames(movie.getGenres().stream().map(Genre::getName).collect(Collectors.toList()))
                .actorIds(movie.getActors().stream().map(ma -> ma.getActor().getId()).collect(Collectors.toList()))
                .actorNames(movie.getActors().stream().map(ma -> ma.getActor().getFullName()).collect(Collectors.toList()))
                .build();
    }

    private MovieStatus resolveStatus(Movie movie) {
        LocalDate today = LocalDate.now();
        if (movie.getEndDate() != null && today.isAfter(movie.getEndDate())) {
            return MovieStatus.ENDED;
        }
        if (movie.getReleaseDate() != null && today.isBefore(movie.getReleaseDate())) {
            return MovieStatus.COMING_SOON;
        }
        return MovieStatus.NOW_SHOWING;
    }
}
