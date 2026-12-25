package com.ptit.movie.dto.request;

import com.fasterxml.jackson.annotation.JsonAlias;
import com.ptit.movie.entity.enums.MovieStatus;
import com.ptit.movie.entity.enums.MovieType;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotEmpty;
import jakarta.validation.constraints.NotNull;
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
public class MovieCreateRequest {
    @NotBlank(message = "Title is required")
    private String title;

    @NotBlank(message = "Description is required")
    private String description;

    @NotNull(message = "Duration is required")
    @Min(value = 1, message = "Duration must be at least 1 minute")
    @JsonAlias("durationMinutes")
    private Integer durationMinutes;

    @NotNull(message = "Release date is required")
    @JsonAlias("releaseDate")
    private LocalDate releaseDate;

    @NotNull(message = "End date is required")
    @JsonAlias("endDate")
    private LocalDate endDate;

    @NotNull(message = "Age limit is required")
    @Min(value = 0, message = "Age limit must be at least 0")
    @JsonAlias("ageLimit")
    private Integer ageLimit;

    @NotBlank(message = "Poster URL is required")
    @JsonAlias("posterUrl")
    private String posterUrl;

    @NotBlank(message = "Trailer URL is required")
    @JsonAlias("trailerUrl")
    private String trailerUrl;

    private MovieStatus status;

    @NotBlank(message = "Country is required")
    private String country;

    @JsonAlias("type")
    private MovieType type;
    
    @NotNull(message = "Director is required")
    @JsonAlias("directorId")
    private Long directorId;

    @NotEmpty(message = "At least one genre is required")
    @JsonAlias("genreIds")
    private List<Integer> genreIds;

    @NotEmpty(message = "At least one actor is required")
    @JsonAlias("actorIds")
    private List<Long> actorIds;
}
