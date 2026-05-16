package com.ptit.movie.controller;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.service.AdminAnalyticsService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

import java.time.LocalDate;
import java.util.List;
import java.util.Map;

@RestController
@RequestMapping("/admin")
@RequiredArgsConstructor
@PreAuthorize("hasRole('ADMIN')")
@Tag(name = "Admin", description = "Quản trị hệ thống & analytics")
public class AdminController {

    private final AdminAnalyticsService analyticsService;

    // Báo cáo doanh thu theo khoảng thời gian
    @Operation(summary = "Thống kê doanh thu")
    @GetMapping("/analytics/revenue")
    public ResponseEntity<ApiResponse<List<Map<String, Object>>>> getRevenue(
            @RequestParam LocalDate from,
            @RequestParam LocalDate to) {
        return ResponseEntity.ok(ApiResponse.success(analyticsService.getRevenue(from, to), "Success"));
    }

    // Thống kê vé bán theo chu kỳ
    @Operation(summary = "Thống kê vé bán")
    @GetMapping("/analytics/tickets")
    public ResponseEntity<ApiResponse<List<Map<String, Object>>>> getTickets(
            @RequestParam(defaultValue = "WEEKLY") String period) {
        return ResponseEntity.ok(ApiResponse.success(analyticsService.getTickets(period), "Success"));
    }

    // Top phim có doanh thu cao nhất
    @Operation(summary = "Top phim doanh thu")
    @GetMapping("/analytics/top-movies")
    public ResponseEntity<ApiResponse<List<Map<String, Object>>>> getTopMovies(
            @RequestParam(defaultValue = "10") int limit) {
        return ResponseEntity.ok(ApiResponse.success(analyticsService.getTopMovies(limit), "Success"));
    }

    // Thống kê người dùng hệ thống
    @Operation(summary = "Thống kê người dùng")
    @GetMapping("/analytics/users")
    public ResponseEntity<ApiResponse<Map<String, Object>>> getUserStats() {
        return ResponseEntity.ok(ApiResponse.success(analyticsService.getUserStats(), "Success"));
    }
}
