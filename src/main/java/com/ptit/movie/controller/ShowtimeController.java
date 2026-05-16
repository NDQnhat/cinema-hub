package com.ptit.movie.controller;

import com.ptit.movie.dto.request.ShowtimeCreateRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.service.ShowtimeService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

import java.time.LocalDate;
import java.util.List;

@RestController
@RequestMapping("/showtimes")
@RequiredArgsConstructor
@Tag(name = "Showtime", description = "Quản lý suất chiếu")
public class ShowtimeController {

    private final ShowtimeService showtimeService;

    // Lấy lịch chiếu theo phim và ngày
    @Operation(summary = "Lịch chiếu theo phim và ngày")
    @GetMapping("/by-movie")
    public ResponseEntity<ApiResponse<List<Object>>> getByMovieAndDate(
            @RequestParam Long movieId,
            @RequestParam LocalDate date) {
        return ResponseEntity.ok(ApiResponse.success(
                showtimeService.getShowtimesByMovieAndDate(movieId, date), "Success"));
    }

    // Lấy lịch chiếu theo rạp và ngày
    @Operation(summary = "Lịch chiếu theo rạp và ngày")
    @GetMapping("/by-cinema")
    public ResponseEntity<ApiResponse<List<Object>>> getByCinemaAndDate(
            @RequestParam Long cinemaId,
            @RequestParam LocalDate date) {
        return ResponseEntity.ok(ApiResponse.success(
                showtimeService.getShowtimesByCinemaAndDate(cinemaId, date), "Success"));
    }

    // [ADMIN] Tạo suất chiếu mới
    @Operation(summary = "[Admin] Tạo suất chiếu")
    @PostMapping
    @PreAuthorize("hasRole('ADMIN')")
    public ResponseEntity<ApiResponse<Object>> createShowtime(@Valid @RequestBody ShowtimeCreateRequest request) {
        Object showtime = showtimeService.createShowtime(request);
        return ResponseEntity.status(HttpStatus.CREATED)
                .body(ApiResponse.success(showtime, "Tạo suất chiếu thành công"));
    }
}
