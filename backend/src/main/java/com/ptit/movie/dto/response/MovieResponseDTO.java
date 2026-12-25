package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.MovieStatus;
import com.ptit.movie.entity.enums.MovieType;
import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Data;
import lombok.NoArgsConstructor;

import java.time.LocalDate;
import java.time.LocalDateTime;
import java.util.List;

@Data
@Builder
@NoArgsConstructor
@AllArgsConstructor
public class MovieResponseDTO {
    private Long id;
    private String title;
    private String description;
    private Integer durationMinutes;
    private LocalDate releaseDate;
    private LocalDate endDate;
    private Integer ageLimit;
    private String posterUrl;
    private String trailerUrl;
    private MovieStatus status;
    private MovieType type;
    private String country;

    private LocalDateTime createdAt;
    private LocalDateTime updatedAt;

    private Long directorId;
    private String directorName;
    private List<Integer> genreIds;
    private List<String> genreNames;
    private List<Long> actorIds;
    private List<String> actorNames;
}
