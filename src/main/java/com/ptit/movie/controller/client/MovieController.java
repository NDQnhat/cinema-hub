package com.ptit.movie.controller.client;

import com.ptit.movie.dto.request.MovieCreateRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.MovieResponseDTO;
import com.ptit.movie.dto.response.PagedResponse;
import com.ptit.movie.entity.enums.MovieStatus;
import com.ptit.movie.entity.enums.MovieType;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.service.MovieService;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Pageable;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.Parameter;
import io.swagger.v3.oas.annotations.tags.Tag;

import java.util.Arrays;
import java.util.Locale;
import java.util.stream.Collectors;

@RestController
@RequestMapping("/movies")
@RequiredArgsConstructor
@Tag(name = "Movie Controller", description = "Endpoints for managing movies")
public class MovieController {

    private final MovieService movieService;

    @Operation(summary = "Get all movies", description = "Fetch a paginated list of movies based on status")
    @GetMapping
    public ResponseEntity<ApiResponse<PagedResponse<MovieResponseDTO>>> getMovies(
            @RequestParam(required = false) String status,
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "10") int size) {
        Pageable pageable = safePageRequest(page, size);
        PagedResponse<MovieResponseDTO> response = movieService.getMovies(parseMovieStatus(status), pageable);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @GetMapping("/{id}")
    public ResponseEntity<ApiResponse<MovieResponseDTO>> getMovieById(@PathVariable Long id) {
        MovieResponseDTO response = movieService.getMovieById(id);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @GetMapping("/coming-soon")
    public ResponseEntity<ApiResponse<PagedResponse<MovieResponseDTO>>> getComingSoonMovies(
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "10") int size) {
        Pageable pageable = safePageRequest(page, size);
        PagedResponse<MovieResponseDTO> response = movieService.getComingSoonMovies(pageable);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @Operation(summary = "Sort movies by duration", description = "Fetch paginated movies sorted by duration (asc/desc)")
    @GetMapping("/sort-by-duration")
    public ResponseEntity<ApiResponse<PagedResponse<MovieResponseDTO>>> getMoviesSortedByDuration(
            @RequestParam(defaultValue = "asc") @Parameter(description = "Sort order: asc or desc") String order,
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "10") int size) {
        Pageable pageable = safePageRequest(page, size);
        PagedResponse<MovieResponseDTO> response = movieService.getMoviesSortedByDuration(order, pageable);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @Operation(summary = "Get movies by type", description = "Fetch paginated movies filtered by type (ACTION, COMEDY, DRAMA, HORROR, ...)")
    @GetMapping("/by-type")
    public ResponseEntity<ApiResponse<PagedResponse<MovieResponseDTO>>> getMoviesByType(
            @RequestParam MovieType type,
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "10") int size) {
        Pageable pageable = safePageRequest(page, size);
        PagedResponse<MovieResponseDTO> response = movieService.getMoviesByType(type, pageable);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @GetMapping("/search")
    public ResponseEntity<ApiResponse<PagedResponse<MovieResponseDTO>>> searchMovies(
            @RequestParam(required = false) String keyword,
            @RequestParam(required = false) Integer genreId,
            @RequestParam(required = false) MovieType type,
            @RequestParam(required = false) String country,
            @RequestParam(required = false) Integer year,
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "10") int size) {
        Pageable pageable = safePageRequest(page, size);
        PagedResponse<MovieResponseDTO> response = movieService.searchMovies(keyword, genreId, type, country, year, pageable);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    private Pageable safePageRequest(int page, int size) {
        int safePage = Math.max(0, page);
        int safeSize = Math.max(1, Math.min(size, 100));
        return PageRequest.of(safePage, safeSize);
    }

    private MovieStatus parseMovieStatus(String rawStatus) {
        if (rawStatus == null || rawStatus.trim().isEmpty()) {
            return null;
        }

        String normalized = rawStatus.trim().toUpperCase(Locale.ROOT);
        if ("STOPPED".equals(normalized)) {
            return MovieStatus.ENDED;
        }

        try {
            return MovieStatus.valueOf(normalized);
        } catch (IllegalArgumentException ex) {
            String allowedValues = Arrays.stream(MovieStatus.values())
                    .map(Enum::name)
                    .collect(Collectors.joining(", "));
            throw new BusinessException("Invalid movie status: " + rawStatus + ". Allowed values: " + allowedValues);
        }
    }
}
