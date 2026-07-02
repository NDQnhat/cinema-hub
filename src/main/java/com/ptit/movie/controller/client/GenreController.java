package com.ptit.movie.controller.client;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.GenreResponse;
import com.ptit.movie.service.GenreService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;

@RestController
@RequestMapping("/genres")
@RequiredArgsConstructor
@Tag(name = "Genre", description = "Movie genres for client browsing")
public class GenreController {

    private final GenreService genreService;

    @Operation(summary = "List movie genres")
    @GetMapping
    public ResponseEntity<ApiResponse<List<GenreResponse>>> getAllGenres() {
        return ResponseEntity.ok(ApiResponse.success(genreService.getAllGenres(), "Success"));
    }

    @Operation(summary = "Get genre detail")
    @GetMapping("/{id}")
    public ResponseEntity<ApiResponse<GenreResponse>> getGenreById(@PathVariable Integer id) {
        return ResponseEntity.ok(ApiResponse.success(genreService.getGenreById(id), "Success"));
    }
}
