package com.ptit.movie.controller.client;

import com.ptit.movie.dto.request.BookingRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.BookingResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.security.config.CustomUserDetails;
import com.ptit.movie.service.BookingService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/bookings")
@RequiredArgsConstructor
@Tag(name = "Booking", description = "Quản lý đặt vé")
public class BookingController {

    private final BookingService bookingService;

    // Tạo đơn đặt vé mới — chọn suất chiếu + ghế
    @Operation(summary = "Tạo đơn đặt vé")
    @PostMapping
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<BookingResponse>> createBooking(
            @AuthenticationPrincipal CustomUserDetails principal,
            @Valid @RequestBody BookingRequest request) {
        Object result = bookingService.createBooking(currentUserId(principal), request.showtimeId(), request.seatIds());
        Booking booking = (Booking) result;
        BookingResponse response = mapToResponse(booking);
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

    private Long currentUserId(CustomUserDetails principal) {
        return principal.getUser().getId();
    }

    private boolean hasAdminRole(CustomUserDetails principal) {
        return principal.getAuthorities().stream()
                .anyMatch(authority -> "ROLE_ADMIN".equals(authority.getAuthority()));
    }

    private BookingResponse mapToResponse(Booking booking) {
        return new BookingResponse(
                booking.getId(),
                booking.getBookingCode(),
                booking.getUser().getId(),
                booking.getShowtime().getId(),
                booking.getSubtotalTicket(),
                booking.getSubtotalFood(),
                booking.getDiscountAmount(),
                booking.getFinalAmount(),
                booking.getStatus(),
                booking.getExpiresAt(),
                booking.getCreatedAt()
        );
    }
}
