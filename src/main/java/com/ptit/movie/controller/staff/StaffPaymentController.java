package com.ptit.movie.controller.staff;

import com.ptit.movie.dto.request.PaymentRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.PaymentResponse;
import com.ptit.movie.service.PaymentService;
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
@RequestMapping("/staff/payments")
@PreAuthorize("hasRole('STAFF') or hasRole('ADMIN')")
@RequiredArgsConstructor
@Tag(name = "Staff Payments", description = "Quản lý thanh toán dành cho nhân viên")
public class StaffPaymentController {

    private final PaymentService paymentService;

    @Operation(summary = "Lấy danh sách tất cả các giao dịch thanh toán")
    @GetMapping
    public ResponseEntity<ApiResponse<List<PaymentResponse>>> getAllPayments() {
        // TODO: Filter by assigned cinema when a staff-cinema assignment model is added.
        return ResponseEntity.ok(ApiResponse.success(paymentService.getAllPayments(), "Success"));
    }

    @Operation(summary = "Lấy chi tiết giao dịch thanh toán theo ID")
    @GetMapping("/{id}")
    public ResponseEntity<ApiResponse<PaymentResponse>> getPaymentById(@PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(paymentService.getPaymentById(id), "Success"));
    }

    @Operation(summary = "Lấy danh sách giao dịch thanh toán theo mã đặt vé")
    @GetMapping("/booking/{bookingId}")
    public ResponseEntity<ApiResponse<List<PaymentResponse>>> getPaymentsByBooking(@PathVariable Long bookingId) {
        return ResponseEntity.ok(ApiResponse.success(paymentService.getPaymentsByBookingId(bookingId), "Success"));
    }

    @Operation(summary = "Ghi nhận thanh toán tại quầy (Tiền mặt/Thẻ)")
    @PostMapping
    public ResponseEntity<ApiResponse<PaymentResponse>> createPayment(@Valid @RequestBody PaymentRequest request) {
        PaymentResponse response = paymentService.createPayment(request);
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(response, "Created successfully"));
    }

    @Operation(summary = "Cập nhật trạng thái giao dịch thanh toán")
    @PutMapping("/{id}")
    public ResponseEntity<ApiResponse<PaymentResponse>> updatePayment(
            @PathVariable Long id,
            @RequestBody PaymentRequest request) {
        PaymentResponse response = paymentService.updatePayment(id, request);
        return ResponseEntity.ok(ApiResponse.success(response, "Updated successfully"));
    }

    @Operation(summary = "Hoàn tiền giao dịch thanh toán")
    @PostMapping("/{id}/refund")
    public ResponseEntity<ApiResponse<PaymentResponse>> refundPayment(@PathVariable Long id) {
        PaymentResponse response = paymentService.refundPayment(id);
        return ResponseEntity.ok(ApiResponse.success(response, "Refunded successfully"));
    }
}
