package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.PaymentRequest;
import com.ptit.movie.dto.request.RefundReviewRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.PaymentResponse;
import com.ptit.movie.security.config.CustomUserDetails;
import com.ptit.movie.service.PaymentService;
import com.ptit.movie.service.RefundService;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@PreAuthorize("hasRole('ADMIN')")
@RequiredArgsConstructor
@Tag(name = "Payment", description = "Quản lý thanh toán")
public class AdminPaymentController extends BaseAdminController {

    private final PaymentService paymentService;

    @Autowired(required = false)
    private RefundService refundService;

    @GetMapping("/payments")
    public ResponseEntity<ApiResponse<List<PaymentResponse>>> getAllPayments() {
        return ResponseEntity.ok(ApiResponse.success(paymentService.getAllPayments(), "Success"));
    }

    @GetMapping("/payments/{id}")
    public ResponseEntity<ApiResponse<PaymentResponse>> getPaymentById(@PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(paymentService.getPaymentById(id), "Success"));
    }

    @GetMapping("/payments/booking/{bookingId}")
    public ResponseEntity<ApiResponse<List<PaymentResponse>>> getPaymentsByBooking(@PathVariable Long bookingId) {
        return ResponseEntity.ok(ApiResponse.success(paymentService.getPaymentsByBookingId(bookingId), "Success"));
    }

    @PostMapping("/payments")
    public ResponseEntity<ApiResponse<PaymentResponse>> createPayment(@Valid @RequestBody PaymentRequest request) {
        PaymentResponse response = paymentService.createPayment(request);
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(response, "Created successfully"));
    }

    @PutMapping("/payments/{id}")
    public ResponseEntity<ApiResponse<PaymentResponse>> updatePayment(
            @PathVariable Long id,
            @Valid @RequestBody PaymentRequest request) {
        PaymentResponse response = paymentService.updatePayment(id, request);
        return ResponseEntity.ok(ApiResponse.success(response, "Updated successfully"));
    }

    @PostMapping("/payments/{id}/refund")
    public ResponseEntity<ApiResponse<PaymentResponse>> refundPayment(
            @AuthenticationPrincipal CustomUserDetails principal,
            @PathVariable Long id,
            @RequestBody(required = false) RefundReviewRequest request) {
        String reason = request != null ? request.adminNote() : null;
        if (refundService != null && principal != null && principal.getUser() != null) {
            return ResponseEntity.ok(ApiResponse.success(
                    refundService.refundDirectPaymentByAdmin(id, principal.getUser().getId(), reason),
                    "Refunded successfully"
            ));
        }
        PaymentResponse response = paymentService.refundPayment(id);
        return ResponseEntity.ok(ApiResponse.success(response, "Refunded successfully"));
    }

    @DeleteMapping("/payments/{id}")
    public ResponseEntity<ApiResponse<Void>> deletePayment(@PathVariable Long id) {
        paymentService.deletePayment(id);
        return ResponseEntity.ok(ApiResponse.success(null, "Deleted successfully"));
    }
}
