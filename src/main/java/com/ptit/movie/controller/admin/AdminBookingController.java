package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.BookingRequest;
import com.ptit.movie.dto.request.BookingStatusUpdateRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.BookingResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.service.BookingService;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@PreAuthorize("hasRole('ADMIN')")
@RequiredArgsConstructor
@Tag(name = "Booking", description = "Quản lý đặt vé")
public class AdminBookingController extends BaseAdminController {

    private final BookingService bookingService;

    @GetMapping("/bookings")
    public ResponseEntity<ApiResponse<List<BookingResponse>>> getAllBookings() {
        return ResponseEntity.ok(ApiResponse.success(bookingService.getAllBookings(), "Success"));
    }

    @GetMapping("/bookings/{id}")
    public ResponseEntity<ApiResponse<BookingResponse>> getBookingById(@PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(bookingService.getBookingById(id), "Success"));
    }

    @GetMapping("/bookings/user/{userId}")
    public ResponseEntity<ApiResponse<List<BookingResponse>>> getBookingsByUser(@PathVariable Long userId) {
        return ResponseEntity.ok(ApiResponse.success(bookingService.getBookingsByUserId(userId), "Success"));
    }

    @PostMapping("/bookings")
    public ResponseEntity<ApiResponse<BookingResponse>> createBooking(@Valid @RequestBody BookingRequest request) {
        if (request.userId() == null) {
            throw new BusinessException("userId is required");
        }
        Booking booking = (Booking) bookingService.createBooking(request.userId(), request.showtimeId(), request.seatIds());
        BookingResponse response = bookingService.getBookingById(booking.getId());
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(response, "Created successfully"));
    }

    @PutMapping("/bookings/{id}")
    public ResponseEntity<ApiResponse<Void>> updateBookingStatus(
            @PathVariable Long id,
            @Valid @RequestBody BookingStatusUpdateRequest request) {
        bookingService.updateBookingStatus(id, request.status());
        return ResponseEntity.ok(ApiResponse.success(null, "Updated successfully"));
    }

    @DeleteMapping("/bookings/{id}")
    public ResponseEntity<ApiResponse<Void>> deleteBooking(@PathVariable Long id) {
        bookingService.deleteBookingByAdmin(id);
        return ResponseEntity.ok(ApiResponse.success(null, "Deleted successfully"));
    }
}

