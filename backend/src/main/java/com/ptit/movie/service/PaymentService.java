package com.ptit.movie.service;

import com.ptit.movie.dto.request.PaymentRequest;
import com.ptit.movie.dto.response.CreateSePayQrResponse;
import com.ptit.movie.dto.response.PaymentResponse;

import java.util.List;

public interface PaymentService {
    String initiatePayment(Long bookingId);
    String initiatePayment(Long bookingId, Long userId);
    String initiatePayment(Long bookingId, Long userId, String returnUrl, String cancelUrl);
    void handleWebhook(java.util.Map<String, String> payload);
    void handlePayOsWebhook(java.util.Map<String, Object> payload);
    String checkPayOsPaymentStatus(Long orderCode);
    String checkPayOsPaymentStatus(Long orderCode, Long userId);
    CreateSePayQrResponse createSePayQrPayment(Long bookingId);
    CreateSePayQrResponse createSePayQrPayment(Long bookingId, Long userId);
    String checkSePayPaymentStatus(String orderCode);
    String checkSePayPaymentStatus(String orderCode, Long userId);
    List<PaymentResponse> getAllPayments();
    PaymentResponse getPaymentById(Long id);
    List<PaymentResponse> getPaymentsByBookingId(Long bookingId);
    PaymentResponse createPayment(PaymentRequest request);
    PaymentResponse updatePayment(Long id, PaymentRequest request);
    PaymentResponse refundPayment(Long id);
    PaymentResponse refundPayment(Long id, boolean enforceShowtimeWindow, String auditMessage);
    void finalizeSuccessfulBooking(Long bookingId);
    void mockPaymentSuccess(Long bookingId, Long userId);
    void deletePayment(Long id);
}
