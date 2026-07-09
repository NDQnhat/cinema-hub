package com.ptit.movie.controller.client;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.CreateSePayQrResponse;
import com.ptit.movie.security.config.CustomUserDetails;
import com.ptit.movie.service.PaymentService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.constraints.NotNull;
import java.util.Map;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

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
    public ResponseEntity<ApiResponse<String>> initiatePayment(
            @RequestParam @NotNull Long bookingId,
            @RequestParam(required = false) String returnUrl,
            @RequestParam(required = false) String cancelUrl,
            @AuthenticationPrincipal CustomUserDetails userDetails) {
        String paymentUrl = paymentService.initiatePayment(bookingId, userDetails.getUser().getId(), returnUrl, cancelUrl);
        return ResponseEntity.ok(ApiResponse.success(paymentUrl, "URL thanh toán"));
    }

    @Operation(summary = "Create SePay payment QR")
    @PostMapping("/sepay/create")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<CreateSePayQrResponse>> createSePayQrPayment(
            @RequestParam @NotNull Long bookingId,
            @AuthenticationPrincipal CustomUserDetails userDetails) {
        CreateSePayQrResponse response = paymentService.createSePayQrPayment(bookingId, userDetails.getUser().getId());
        return ResponseEntity.ok(ApiResponse.success(response, "SePay QR created"));
    }

    @Operation(summary = "Create payOS/Napas payment link")
    @PostMapping("/payos/create")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<String>> createPayOsPayment(
            @RequestParam @NotNull Long bookingId,
            @RequestParam(required = false) String returnUrl,
            @RequestParam(required = false) String cancelUrl,
            @AuthenticationPrincipal CustomUserDetails userDetails) {
        String paymentUrl = paymentService.initiatePayment(
                bookingId,
                userDetails.getUser().getId(),
                returnUrl,
                cancelUrl
        );
        return ResponseEntity.ok(ApiResponse.success(paymentUrl, "payOS payment link created"));
    }

    @Operation(summary = "Check SePay payment status")
    @GetMapping("/sepay/check-status/{orderCode}")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<String>> checkSePayPaymentStatus(
            @PathVariable String orderCode,
            @AuthenticationPrincipal CustomUserDetails userDetails) {
        String status = paymentService.checkSePayPaymentStatus(orderCode, userDetails.getUser().getId());
        return ResponseEntity.ok(ApiResponse.success(status, "SePay payment status"));
    }

    @Operation(summary = "Check payOS/Napas payment status")
    @GetMapping("/payos/check-status/{orderCode}")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<String>> checkPayOsPaymentStatus(
            @PathVariable Long orderCode,
            @AuthenticationPrincipal CustomUserDetails userDetails) {
        String status = paymentService.checkPayOsPaymentStatus(orderCode, userDetails.getUser().getId());
        return ResponseEntity.ok(ApiResponse.success(status, "payOS payment status"));
    }

    @Operation(summary = "Mock payment success for dev testing")
    @PostMapping("/mock-success/{bookingId}")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<Void>> mockPaymentSuccess(
            @PathVariable Long bookingId,
            @AuthenticationPrincipal CustomUserDetails userDetails) {
        paymentService.mockPaymentSuccess(bookingId, userDetails.getUser().getId());
        return ResponseEntity.ok(ApiResponse.success(null, "Payment marked as SUCCESS"));
    }

    // Legacy webhook callback.
    @Operation(summary = "Webhook nhận kết quả thanh toán legacy")
    @PostMapping("/webhook")
    public ResponseEntity<ApiResponse<Void>> handleWebhook(@RequestBody Map<String, String> payload) {
        paymentService.handleWebhook(payload);
        return ResponseEntity.ok(ApiResponse.success(null, "Webhook processed"));
    }

    @Operation(summary = "Webhook nhận kết quả thanh toán từ payOS")
    @PostMapping("/payos/webhook")
    public ResponseEntity<ApiResponse<Void>> handlePayOsWebhook(@RequestBody Map<String, Object> payload) {
        paymentService.handlePayOsWebhook(payload);
        return ResponseEntity.ok(ApiResponse.success(null, "payOS webhook processed"));
    }
}
