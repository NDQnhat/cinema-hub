package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.CinemaRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.CinemaResponse;
import com.ptit.movie.dto.response.SoftDeletePreviewResponse;
import com.ptit.movie.service.CinemaService;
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
@Tag(name = "Theater", description = "Quản lý hệ thống rạp chiếu phim")
public class AdminTheaterController extends BaseAdminController {

    private final CinemaService cinemaService;

    @GetMapping("/theaters")
    public ResponseEntity<ApiResponse<List<CinemaResponse>>> getAllTheaters() {
        return ResponseEntity.ok(ApiResponse.success(cinemaService.getAllCinemas(), "Success"));
    }

    @GetMapping("/theaters/{id}")
    public ResponseEntity<ApiResponse<CinemaResponse>> getTheaterById(@PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(cinemaService.getCinemaById(id), "Success"));
    }

    @PostMapping("/theaters")
    public ResponseEntity<ApiResponse<CinemaResponse>> createTheater(@Valid @RequestBody CinemaRequest request) {
        CinemaResponse response = cinemaService.createCinema(request);
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(response, "Created successfully"));
    }

    @PutMapping("/theaters/{id}")
    public ResponseEntity<ApiResponse<CinemaResponse>> updateTheater(
            @PathVariable Long id,
            @Valid @RequestBody CinemaRequest request) {
        CinemaResponse response = cinemaService.updateCinema(id, request);
        return ResponseEntity.ok(ApiResponse.success(response, "Updated successfully"));
    }

    @GetMapping("/theaters/{id}/delete-preview")
    public ResponseEntity<ApiResponse<SoftDeletePreviewResponse>> previewDeleteTheater(@PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(cinemaService.previewDeleteCinema(id), "Delete preview"));
    }

    @DeleteMapping("/theaters/{id}")
    public ResponseEntity<ApiResponse<Void>> deleteTheater(@PathVariable Long id) {
        cinemaService.deleteCinema(id);
        return ResponseEntity.ok(ApiResponse.success(null, "Deleted successfully"));
    }
}

