package com.ptit.movie.controller.client;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.CinemaResponse;
import com.ptit.movie.service.CinemaService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/cinemas")
@RequiredArgsConstructor
@Tag(name = "Cinema", description = "Quản lý hệ thống rạp chiếu phim")
public class CinemaController {

    private final CinemaService cinemaService;

    // Danh sách tất cả rạp đang hoạt động
    @Operation(summary = "Danh sách rạp chiếu phim")
    @GetMapping
    public ResponseEntity<ApiResponse<List<CinemaResponse>>> getAllCinemas() {
        return ResponseEntity.ok(ApiResponse.success(cinemaService.getAllCinemas(), "Success"));
    }

    // Chi tiết rạp theo ID
    @Operation(summary = "Chi tiết rạp chiếu phim")
    @GetMapping("/{id}")
    public ResponseEntity<ApiResponse<CinemaResponse>> getCinemaById(@PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(cinemaService.getCinemaById(id), "Success"));
    }

    // Tìm rạp theo thành phố
    @Operation(summary = "Tìm rạp theo thành phố")
    @GetMapping("/city/{city}")
    public ResponseEntity<ApiResponse<List<CinemaResponse>>> getCinemasByCity(@PathVariable String city) {
        return ResponseEntity.ok(ApiResponse.success(cinemaService.getCinemasByCity(city), "Success"));
    }

    // Tìm rạp gần nhất theo bán kính (Geolocation)
    @Operation(summary = "Tìm rạp gần nhất theo tọa độ")
    @GetMapping("/nearby")
    public ResponseEntity<ApiResponse<List<CinemaResponse>>> getNearbyCinemas(
            @RequestParam Double lat,
            @RequestParam Double lng,
            @RequestParam(required = false) Double radius) {
        List<CinemaResponse> response = cinemaService.getNearbyCinemas(lat, lng, radius);
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }
}
