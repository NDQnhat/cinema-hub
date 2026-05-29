package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.CinemaResponse;
import com.ptit.movie.service.CinemaService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;

@RestController
@RequiredArgsConstructor
@PreAuthorize("hasRole('ADMIN')")
@Tag(name = "Cinema", description = "Quản lý hệ thống rạp chiếu phim")
public class AdminCinemaController extends BaseAdminController {
    private final CinemaService cinemaService;

    // Danh sách tất cả rạp đang hoạt động
    @Operation(summary = "Danh sách rạp chiếu phim")
    @GetMapping("/cinemas")
    public ResponseEntity<ApiResponse<List<CinemaResponse>>> getAllCinemas() {
        return ResponseEntity.ok(ApiResponse.success(cinemaService.getAllCinemas(), "Success"));
    }

    // Chi tiết rạp theo ID
    @Operation(summary = "Chi tiết rạp chiếu phim")
    @GetMapping("/cinemas/{id}")
    public ResponseEntity<ApiResponse<CinemaResponse>> getCinemaById(@PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(cinemaService.getCinemaById(id), "Success"));
    }

    // Tìm rạp theo thành phố
    @Operation(summary = "Tìm rạp theo thành phố")
    @GetMapping("/cinemas/city/{city}")
    public ResponseEntity<ApiResponse<List<CinemaResponse>>> getCinemasByCity(@PathVariable String city) {
        return ResponseEntity.ok(ApiResponse.success(cinemaService.getCinemasByCity(city), "Success"));
    }
}
