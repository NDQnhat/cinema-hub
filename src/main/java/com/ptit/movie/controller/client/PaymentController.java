package com.ptit.movie.controller.client;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.service.PaymentService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.constraints.NotNull;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

import java.util.Map;

@RestController
@RequestMapping("/payments")
@RequiredArgsConstructor
@Tag(name = "Payment", description = "Quản lý thanh toán")
public class PaymentController {

    private final PaymentService paymentService;

    // Khởi tạo thanh toán — trả về URL redirect đến cổng thanh toán
    @Operation(summary = "Khởi tạo thanh toán cho đơn đặt vé")
    @PostMapping("/initiate")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<String>> initiatePayment(@RequestParam @NotNull Long bookingId) {
        String paymentUrl = paymentService.initiatePayment(bookingId);
        return ResponseEntity.ok(ApiResponse.success(paymentUrl, "URL thanh toán"));
    }

    // Webhook callback từ cổng thanh toán (VNPay)
    @Operation(summary = "Webhook nhận kết quả thanh toán từ VNPay")
    @PostMapping("/webhook")
    public ResponseEntity<ApiResponse<Void>> handleWebhook(@RequestBody Map<String, String> payload) {
        paymentService.handleWebhook(payload);
        return ResponseEntity.ok(ApiResponse.success(null, "Webhook processed"));
    }
}
