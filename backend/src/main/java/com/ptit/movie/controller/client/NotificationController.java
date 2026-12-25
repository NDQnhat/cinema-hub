package com.ptit.movie.controller.client;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.NotificationResponse;
import com.ptit.movie.security.config.CustomUserDetails;
import com.ptit.movie.service.NotificationService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.*;

import java.util.List;
import java.util.Map;

@RestController
@RequestMapping("/notifications")
@RequiredArgsConstructor
@PreAuthorize("isAuthenticated()")
@Tag(name = "Notifications", description = "Trung tâm thông báo người dùng")
public class NotificationController {

    private final NotificationService notificationService;

    @Operation(summary = "Danh sách thông báo của người dùng hiện tại")
    @GetMapping
    public ResponseEntity<ApiResponse<List<NotificationResponse>>> getMyNotifications(
            @AuthenticationPrincipal CustomUserDetails principal,
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "20") int size) {
        return ResponseEntity.ok(ApiResponse.success(
                notificationService.getMyNotifications(principal.getUser().getId(), page, size),
                "Lấy danh sách thông báo thành công"
        ));
    }

    @Operation(summary = "Đếm số thông báo chưa đọc")
    @GetMapping("/unread-count")
    public ResponseEntity<ApiResponse<Map<String, Long>>> getUnreadCount(
            @AuthenticationPrincipal CustomUserDetails principal) {
        long unreadCount = notificationService.getUnreadCount(principal.getUser().getId());
        return ResponseEntity.ok(ApiResponse.success(
                Map.of("unread_count", unreadCount),
                "Success"
        ));
    }

    @Operation(summary = "Đánh dấu một thông báo là đã đọc")
    @PatchMapping("/{id}/read")
    public ResponseEntity<ApiResponse<NotificationResponse>> markAsRead(
            @AuthenticationPrincipal CustomUserDetails principal,
            @PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(
                notificationService.markAsRead(id, principal.getUser().getId()),
                "Đã đánh dấu đã đọc"
        ));
    }

    @Operation(summary = "Đánh dấu tất cả thông báo là đã đọc")
    @PatchMapping("/read-all")
    public ResponseEntity<ApiResponse<Map<String, Integer>>> markAllAsRead(
            @AuthenticationPrincipal CustomUserDetails principal) {
        int updated = notificationService.markAllAsRead(principal.getUser().getId());
        return ResponseEntity.ok(ApiResponse.success(
                Map.of("updated_count", updated),
                "Đã đánh dấu tất cả thông báo là đã đọc"
        ));
    }

    @Operation(summary = "Xóa thông báo")
    @DeleteMapping("/{id}")
    public ResponseEntity<ApiResponse<Void>> deleteNotification(
            @AuthenticationPrincipal CustomUserDetails principal,
            @PathVariable Long id) {
        notificationService.deleteNotification(id, principal.getUser().getId());
        return ResponseEntity.ok(ApiResponse.success(null, "Đã xóa thông báo"));
    }
}
