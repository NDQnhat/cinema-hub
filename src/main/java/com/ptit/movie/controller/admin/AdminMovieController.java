package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.MovieCreateRequest;
import com.ptit.movie.dto.request.MovieUpdateRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.MovieResponseDTO;
import com.ptit.movie.dto.response.PagedResponse;
import com.ptit.movie.entity.enums.MovieStatus;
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

@PreAuthorize("hasRole('ADMIN')")
@RestController
@RequiredArgsConstructor
@Tag(name = "Movie Controller", description = "Management movies")
public class AdminMovieController extends BaseAdminController {
    private final MovieService movieService;

    @GetMapping("/movies")
    public ResponseEntity<ApiResponse<PagedResponse<MovieResponseDTO>>> getMovies(
            @RequestParam(required = false) MovieStatus status,
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "10") int size) {
        Pageable pageable = PageRequest.of(page, size);
        PagedResponse<MovieResponseDTO> response = movieService.getMovies(status, pageable);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @GetMapping("/movies/{id}")
    public ResponseEntity<ApiResponse<MovieResponseDTO>> getMovieById(@PathVariable Long id) {
        MovieResponseDTO response = movieService.getMovieById(id);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @GetMapping("/movies/now-playing")
    public ResponseEntity<ApiResponse<PagedResponse<MovieResponseDTO>>> getNowPlayingMovies(
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "10") int size) {
        Pageable pageable = PageRequest.of(page, size);
        PagedResponse<MovieResponseDTO> response = movieService.getMovies(MovieStatus.NOW_SHOWING, pageable);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @GetMapping("/movies/upcoming")
    public ResponseEntity<ApiResponse<PagedResponse<MovieResponseDTO>>> getUpcomingMovies(
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "10") int size) {
        Pageable pageable = PageRequest.of(page, size);
        PagedResponse<MovieResponseDTO> response = movieService.getMovies(MovieStatus.COMING_SOON, pageable);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @GetMapping("/movies/search")
    public ResponseEntity<ApiResponse<PagedResponse<MovieResponseDTO>>> searchMovies(
            @RequestParam(required = false) String keyword,
            @RequestParam(required = false) Integer genreId,
            @RequestParam(required = false) String country,
            @RequestParam(required = false) Integer year,
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "10") int size) {
        Pageable pageable = PageRequest.of(page, size);
        PagedResponse<MovieResponseDTO> response = movieService.searchMovies(keyword, genreId, country, year, pageable);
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
}
