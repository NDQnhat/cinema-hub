package com.ptit.movie.controller.staff;

import com.ptit.movie.dto.request.BookingRequest;
import com.ptit.movie.dto.request.BookingStatusUpdateRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.BookingResponse;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.service.BookingService;
import com.ptit.movie.service.ComboService;
import com.ptit.movie.service.UserService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotNull;
import lombok.RequiredArgsConstructor;
import org.springframework.beans.factory.annotation.Autowired;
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

    @Autowired(required = false)
    private UserService userService;

    @Autowired(required = false)
    private ComboService comboService;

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

    @Operation(summary = "Tạo đơn đặt vé tại quầy (chọn khách hàng hoặc khách vãng lai)")
    @PostMapping
    public ResponseEntity<ApiResponse<BookingResponse>> createBooking(@Valid @RequestBody BookingRequest request) {
        Long effectiveUserId = request.userId();
        if (effectiveUserId == null && userService != null) {
            effectiveUserId = userService.getOrCreateWalkInCustomer().id();
        }
        BookingResponse response = bookingService.createBooking(effectiveUserId, request.showtimeId(), request.seatIds());
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(response, "Created successfully"));
    }

    @Operation(summary = "Thêm combo bắp nước vào đơn đặt vé tại quầy")
    @PostMapping("/{id}/combos")
    public ResponseEntity<ApiResponse<BookingResponse>> addComboToBooking(
            @PathVariable Long id,
            @RequestParam @NotNull Long concessionId,
            @RequestParam @NotNull @Min(1) Integer quantity) {
        if (comboService != null) {
            comboService.addComboToBooking(id, concessionId, quantity);
        }
        return ResponseEntity.ok(ApiResponse.success(bookingService.getBookingById(id), "Thêm combo vào đơn vé thành công"));
    }

    @Operation(summary = "Cập nhật trạng thái đơn đặt vé (Xác nhận/Hủy)")
    @PutMapping("/{id}")
    public ResponseEntity<ApiResponse<Void>> updateBookingStatus(
            @PathVariable Long id,
            @Valid @RequestBody BookingStatusUpdateRequest request) {
        if (request.status() == BookingStatus.REFUNDED) {
            throw new ForbiddenException("Chỉ ADMIN mới có quyền hoàn tiền đơn đặt vé");
        }
        bookingService.updateBookingStatus(id, request.status());
        return ResponseEntity.ok(ApiResponse.success(null, "Updated successfully"));
    }
}
