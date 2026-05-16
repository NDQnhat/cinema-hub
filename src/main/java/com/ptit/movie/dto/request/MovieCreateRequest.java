package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.MovieStatus;
import jakarta.validation.constraints.Future;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotBlank;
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

    private String description;

    @Min(value = 1, message = "Duration must be at least 1 minute")
    private Integer durationMinutes;

    @Future(message = "Release date must be in the future")
    private LocalDate releaseDate;

    private Integer ageLimit;
    private String posterUrl;
    private String trailerUrl;
    private MovieStatus status;
    private String country;
    
    private Long directorId;
    private List<Integer> genreIds;
    private List<Long> actorIds;
}
