package com.ptit.movie.controller.client;

import com.ptit.movie.dto.request.ShowtimeCreateRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.ShowtimeResponse;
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

    @Operation(summary = "Chi tiet suat chieu")
    @GetMapping("/{id}")
    public ResponseEntity<ApiResponse<ShowtimeResponse>> getShowtimeById(@PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(showtimeService.getShowtimeById(id), "Success"));
    }

    // Lấy lịch chiếu theo phim và ngày
    @Operation(summary = "Lịch chiếu theo phim và ngày")
    @GetMapping("/by-movie")
    public ResponseEntity<ApiResponse<List<Object>>> getByMovieAndDate(
            @RequestParam Long movieId,
            @RequestParam LocalDate date) {
        return ResponseEntity.ok(ApiResponse.success(
                showtimeService.getShowtimesByMovieAndDate(movieId, date), "Success"));
    }

    // Lấy các ngày có lịch chiếu của phim
    @Operation(summary = "Danh sách ngày có lịch chiếu của phim")
    @GetMapping("/by-movie/dates")
    public ResponseEntity<ApiResponse<List<LocalDate>>> getDatesByMovie(
            @RequestParam Long movieId) {
        return ResponseEntity.ok(ApiResponse.success(
                showtimeService.getShowtimeDatesByMovie(movieId), "Success"));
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
}
