package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.GenreRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.GenreResponse;
import com.ptit.movie.service.GenreService;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@PreAuthorize("hasRole('ADMIN')")
@RequiredArgsConstructor
@Tag(name = "Genre", description = "Quản lý thể loại phim")
public class AdminGenreController extends BaseAdminController {

    private final GenreService genreService;

    @GetMapping("/genres")
    public ResponseEntity<ApiResponse<List<GenreResponse>>> getAllGenres() {
        return ResponseEntity.ok(ApiResponse.success(genreService.getAllGenres(), "Success"));
    }

    @GetMapping("/genres/{id}")
    public ResponseEntity<ApiResponse<GenreResponse>> getGenreById(@PathVariable Integer id) {
        return ResponseEntity.ok(ApiResponse.success(genreService.getGenreById(id), "Success"));
    }

    @PostMapping("/genres")
    public ResponseEntity<ApiResponse<GenreResponse>> createGenre(@Valid @RequestBody GenreRequest request) {
        GenreResponse response = genreService.createGenre(request);
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(response, "Created successfully"));
    }

    @PutMapping("/genres/{id}")
    public ResponseEntity<ApiResponse<GenreResponse>> updateGenre(
            @PathVariable Integer id,
            @Valid @RequestBody GenreRequest request) {
        GenreResponse response = genreService.updateGenre(id, request);
        return ResponseEntity.ok(ApiResponse.success(response, "Updated successfully"));
    }

    @DeleteMapping("/genres/{id}")
    public ResponseEntity<ApiResponse<Void>> deleteGenre(@PathVariable Integer id) {
        genreService.deleteGenre(id);
        return ResponseEntity.ok(ApiResponse.success(null, "Deleted successfully"));
    }
}

