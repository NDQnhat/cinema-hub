package com.ptit.movie.dto.request;

import com.fasterxml.jackson.annotation.JsonAlias;
import com.ptit.movie.entity.enums.MovieStatus;
import com.ptit.movie.entity.enums.MovieType;
import jakarta.validation.constraints.Min;
import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Data;
import lombok.NoArgsConstructor;

import java.time.LocalDate;
import java.util.List;

@Data
@Builder
@NoArgsConstructor
@AllArgsConstructor
public class MovieUpdateRequest {
    private String title;
    private String description;

    @Min(value = 1, message = "Duration must be at least 1 minute")
    @JsonAlias("durationMinutes")
    private Integer durationMinutes;

    @JsonAlias("releaseDate")
    private LocalDate releaseDate;

    @JsonAlias("endDate")
    private LocalDate endDate;

    @Min(value = 0, message = "Age limit must be at least 0")
    @JsonAlias("ageLimit")
    private Integer ageLimit;

    @JsonAlias("posterUrl")
    private String posterUrl;
    @JsonAlias("trailerUrl")
    private String trailerUrl;
    private MovieStatus status;
    private String country;
    @JsonAlias("type")
    private MovieType type;
    @JsonAlias("directorId")
    private Long directorId;
    @JsonAlias("genreIds")
    private List<Integer> genreIds;
    @JsonAlias("actorIds")
    private List<Long> actorIds;
}
