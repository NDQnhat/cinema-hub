package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.MovieCreateRequest;
import com.ptit.movie.dto.request.MovieUpdateRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.MovieResponseDTO;
import com.ptit.movie.dto.response.PagedResponse;
import com.ptit.movie.entity.enums.MovieStatus;
import com.ptit.movie.entity.enums.MovieType;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.service.MovieService;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Pageable;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

import java.util.Arrays;
import java.util.Locale;
import java.util.stream.Collectors;

@PreAuthorize("hasRole('ADMIN')")
@RestController
@RequiredArgsConstructor
@Tag(name = "Movie Controller", description = "Management movies")
public class AdminMovieController extends BaseAdminController {
    private final MovieService movieService;

    @GetMapping("/movies")
    public ResponseEntity<ApiResponse<PagedResponse<MovieResponseDTO>>> getMovies(
            @RequestParam(name = "status", required = false) String status,
            @RequestParam(name = "page", defaultValue = "0") int page,
            @RequestParam(name = "size", defaultValue = "10") int size) {
        Pageable pageable = safePageRequest(page, size);
        PagedResponse<MovieResponseDTO> response = movieService.getMovies(parseMovieStatus(status), pageable);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @GetMapping("/movies/{id}")
    public ResponseEntity<ApiResponse<MovieResponseDTO>> getMovieById(@PathVariable Long id) {
        MovieResponseDTO response = movieService.getMovieById(id);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @GetMapping("/movies/now-playing")
    public ResponseEntity<ApiResponse<PagedResponse<MovieResponseDTO>>> getNowPlayingMovies(
            @RequestParam(name = "page", defaultValue = "0") int page,
            @RequestParam(name = "size", defaultValue = "10") int size) {
        Pageable pageable = safePageRequest(page, size);
        PagedResponse<MovieResponseDTO> response = movieService.getMovies(MovieStatus.NOW_SHOWING, pageable);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @GetMapping("/movies/upcoming")
    public ResponseEntity<ApiResponse<PagedResponse<MovieResponseDTO>>> getUpcomingMovies(
            @RequestParam(name = "page", defaultValue = "0") int page,
            @RequestParam(name = "size", defaultValue = "10") int size) {
        Pageable pageable = safePageRequest(page, size);
        PagedResponse<MovieResponseDTO> response = movieService.getMovies(MovieStatus.COMING_SOON, pageable);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @GetMapping("/movies/search")
    public ResponseEntity<ApiResponse<PagedResponse<MovieResponseDTO>>> searchMovies(
            @RequestParam(name = "keyword", required = false) String keyword,
            @RequestParam(name = "genreId", required = false) Integer genreId,
            @RequestParam(name = "type", required = false) MovieType type,
            @RequestParam(name = "country", required = false) String country,
            @RequestParam(name = "year", required = false) Integer year,
            @RequestParam(name = "page", defaultValue = "0") int page,
            @RequestParam(name = "size", defaultValue = "10") int size) {
        Pageable pageable = safePageRequest(page, size);
        PagedResponse<MovieResponseDTO> response = movieService.searchMovies(keyword, genreId, type, country, year, pageable);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @PostMapping("/movies")
    public ResponseEntity<ApiResponse<MovieResponseDTO>> createMovie(@Valid @RequestBody MovieCreateRequest request) {
        MovieResponseDTO response = movieService.createMovie(request);
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(response, "Created successfully"));
    }

    @PutMapping("/movies/{id}")
    public ResponseEntity<ApiResponse<MovieResponseDTO>> updateMovie(
            @PathVariable Long id,
            @Valid @RequestBody MovieUpdateRequest request) {
        MovieResponseDTO response = movieService.updateMovie(id, request);
        return ResponseEntity.ok(ApiResponse.success(response, "Updated successfully"));
    }

    @DeleteMapping("/movies/{id}")
    public ResponseEntity<ApiResponse<Void>> deleteMovie(@PathVariable Long id) {
        movieService.deleteMovie(id);
        return ResponseEntity.ok(ApiResponse.success(null, "Deleted successfully"));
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
