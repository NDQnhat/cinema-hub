package com.ptit.movie.controller.staff;

import com.ptit.movie.dto.request.BookingRequest;
import com.ptit.movie.dto.request.BookingStatusUpdateRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.BookingResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.service.BookingService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/staff/bookings")
@PreAuthorize("hasRole('STAFF') or hasRole('ADMIN')")
@RequiredArgsConstructor
@Tag(name = "Staff Bookings", description = "Quản lý đặt vé dành cho nhân viên")
public class StaffBookingController {

    private final BookingService bookingService;

    @Operation(summary = "Lấy danh sách tất cả đơn đặt vé")
    @GetMapping
    public ResponseEntity<ApiResponse<List<BookingResponse>>> getAllBookings() {
        return ResponseEntity.ok(ApiResponse.success(bookingService.getAllBookings(), "Success"));
    }

    @Operation(summary = "Lấy chi tiết đơn đặt vé theo ID")
    @GetMapping("/{id}")
    public ResponseEntity<ApiResponse<BookingResponse>> getBookingById(@PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(bookingService.getBookingById(id), "Success"));
    }

    @Operation(summary = "Tạo đơn đặt vé cho khách hàng tại quầy")
    @PostMapping
    public ResponseEntity<ApiResponse<BookingResponse>> createBooking(@Valid @RequestBody BookingRequest request) {
        if (request.userId() == null) {
            throw new BusinessException("userId is required");
        }
        Booking booking = (Booking) bookingService.createBooking(request.userId(), request.showtimeId(), request.seatIds());
        BookingResponse response = bookingService.getBookingById(booking.getId());
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(response, "Created successfully"));
    }

    @Operation(summary = "Cập nhật trạng thái đơn đặt vé (Xác nhận/Hủy)")
    @PutMapping("/{id}")
    public ResponseEntity<ApiResponse<Void>> updateBookingStatus(
            @PathVariable Long id,
            @Valid @RequestBody BookingStatusUpdateRequest request) {
        bookingService.updateBookingStatus(id, request.status());
        return ResponseEntity.ok(ApiResponse.success(null, "Updated successfully"));
    }
}
