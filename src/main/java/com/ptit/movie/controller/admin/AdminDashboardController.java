package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.service.AdminAnalyticsService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

import java.time.LocalDate;
import java.util.List;
import java.util.Map;

@RestController
@RequiredArgsConstructor
@PreAuthorize("hasRole('ADMIN')")
@Tag(name = "Admin", description = "Quản trị hệ thống & analytics")
public class AdminDashboardController extends BaseAdminController {

    private final AdminAnalyticsService adminAnalyticsService;

    @Operation(summary = "Doanh thu 7 ngày gần nhất", description = "Trả về doanh thu từng ngày trong 7 ngày qua để vẽ biểu đồ cột")
    @GetMapping("/dashboard/revenue-7days")
    public ResponseEntity<ApiResponse<List<Map<String, Object>>>> getRevenueLast7Days() {
        LocalDate to = LocalDate.now();
        LocalDate from = to.minusDays(6);
        List<Map<String, Object>> revenue = adminAnalyticsService.getRevenue(from, to);
        return ResponseEntity.ok(ApiResponse.success(revenue, "Success"));
    }

    @Operation(summary = "Top phim bán chạy", description = "Thống kê top phim có vé bán chạy nhất")
    @GetMapping("/dashboard/top-movies")
    public ResponseEntity<ApiResponse<List<Map<String, Object>>>> getTopMovies(
            @RequestParam(name = "limit", defaultValue = "5") int limit) {
        List<Map<String, Object>> topMovies = adminAnalyticsService.getTopMovies(limit);
        return ResponseEntity.ok(ApiResponse.success(topMovies, "Success"));
    }
}
