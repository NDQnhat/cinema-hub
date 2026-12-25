package com.ptit.movie.controller.client;

import com.ptit.movie.dto.request.BookingRequest;
import com.ptit.movie.dto.request.RefundSubmitRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.BookingResponse;
import com.ptit.movie.dto.response.RefundRequestResponse;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.security.config.CustomUserDetails;
import com.ptit.movie.service.BookingService;
import com.ptit.movie.service.RefundService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.AccessDeniedException;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.*;

import java.util.List;
import java.util.Objects;

@RestController
@RequestMapping("/bookings")
@RequiredArgsConstructor
@Tag(name = "Booking", description = "Quản lý đặt vé")
public class BookingController {

    private final BookingService bookingService;

    @Autowired(required = false)
    private RefundService refundService;

    @Operation(summary = "Danh sach booking cua user dang dang nhap")
    @GetMapping("/my")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<List<BookingResponse>>> getMyBookings(
            @AuthenticationPrincipal CustomUserDetails principal,
            @RequestParam(required = false) BookingStatus status) {
        List<BookingResponse> response = bookingService.getBookingsByUserId(currentUserId(principal));
        if (status != null) {
            response = response.stream()
                    .filter(item -> item.status() == status)
                    .toList();
        }
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    @Operation(summary = "Chi tiet booking cua user dang dang nhap")
    @GetMapping("/{id}")
    @PreAuthorize("hasRole('USER') or hasRole('ADMIN')")
    public ResponseEntity<ApiResponse<BookingResponse>> getBookingById(
            @AuthenticationPrincipal CustomUserDetails principal,
            @PathVariable Long id) {
        BookingResponse response = bookingService.getBookingById(id);
        if (!hasAdminRole(principal) && !Objects.equals(response.userId(), currentUserId(principal))) {
            throw new AccessDeniedException("You do not own this booking");
        }
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }

    // Tạo đơn đặt vé mới — chọn suất chiếu + ghế
    @Operation(summary = "Tạo đơn đặt vé")
    @PostMapping
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<BookingResponse>> createBooking(
            @AuthenticationPrincipal CustomUserDetails principal,
            @Valid @RequestBody BookingRequest request) {
        BookingResponse response = bookingService.createBooking(currentUserId(principal), request.showtimeId(), request.seatIds());
        return ResponseEntity.status(HttpStatus.CREATED)
                .body(ApiResponse.success(response, "Đặt vé thành công"));
    }

    // Xác nhận đơn đặt vé
    @Operation(summary = "Xác nhận đơn đặt vé")
    @PutMapping("/{id}/confirm")
    @PreAuthorize("hasRole('USER') or hasRole('ADMIN')")
    public ResponseEntity<ApiResponse<Void>> confirmBooking(
            @AuthenticationPrincipal CustomUserDetails principal,
            @PathVariable Long id) {
        if (hasAdminRole(principal)) {
            bookingService.confirmBooking(id);
        } else {
            bookingService.confirmBooking(id, currentUserId(principal));
        }
        return ResponseEntity.ok(ApiResponse.success(null, "Xác nhận đơn thành công"));
    }

    // Hủy đơn đặt vé — giải phóng ghế
    @Operation(summary = "Hủy đơn đặt vé")
    @PutMapping("/{id}/cancel")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<Void>> cancelBooking(
            @AuthenticationPrincipal CustomUserDetails principal,
            @PathVariable Long id) {
        bookingService.cancelBooking(id, currentUserId(principal));
        return ResponseEntity.ok(ApiResponse.success(null, "Hủy đơn thành công"));
    }

    @Operation(summary = "Tu dong het han don dat ve cua user")
    @PutMapping("/{id}/expire")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<Void>> expireBooking(
            @AuthenticationPrincipal CustomUserDetails principal,
            @PathVariable Long id) {
        bookingService.expireBooking(id, currentUserId(principal));
        return ResponseEntity.ok(ApiResponse.success(null, "Don dat ve da het han"));
    }

    @Operation(summary = "Gửi yêu cầu hoàn tiền cho đơn vé đã thanh toán (chờ Admin duyệt)")
    @PostMapping("/{id}/refund-request")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<RefundRequestResponse>> submitRefundRequest(
            @AuthenticationPrincipal CustomUserDetails principal,
            @PathVariable Long id,
            @Valid @RequestBody RefundSubmitRequest request) {
        if (refundService == null) {
            throw new BusinessException("Dịch vụ hoàn tiền chưa sẵn sàng");
        }
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(
                refundService.submitRefundRequest(id, currentUserId(principal), request.reason()),
                "Đã gửi yêu cầu hoàn tiền, vui lòng chờ Admin xét duyệt"
        ));
    }

    @Operation(summary = "Xem trạng thái yêu cầu hoàn tiền mới nhất của đơn đặt vé")
    @GetMapping("/{id}/refund-request")
    @PreAuthorize("hasRole('USER') or hasRole('ADMIN')")
    public ResponseEntity<ApiResponse<RefundRequestResponse>> getRefundRequestStatus(
            @AuthenticationPrincipal CustomUserDetails principal,
            @PathVariable Long id) {
        if (refundService == null) {
            return ResponseEntity.ok(ApiResponse.success(null, "Success"));
        }
        RefundRequestResponse resp = refundService.getLatestRefundRequestForBooking(
                id, currentUserId(principal), hasAdminRole(principal));
        return ResponseEntity.ok(ApiResponse.success(resp, "Success"));
    }

    private Long currentUserId(CustomUserDetails principal) {
        return principal.getUser().getId();
    }

    private boolean hasAdminRole(CustomUserDetails principal) {
        return principal.getAuthorities().stream()
                .anyMatch(authority -> "ROLE_ADMIN".equals(authority.getAuthority()));
    }
}
