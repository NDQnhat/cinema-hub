package com.ptit.movie.service;

import com.ptit.movie.dto.request.PaymentRequest;
import com.ptit.movie.dto.response.CreateSePayQrResponse;
import com.ptit.movie.dto.response.PaymentResponse;

import java.util.List;

public interface PaymentService {
    String initiatePayment(Long bookingId);
    void handleWebhook(java.util.Map<String, String> payload);
    CreateSePayQrResponse createSePayQrPayment(Long bookingId);
    String checkSePayPaymentStatus(String orderCode);
    List<PaymentResponse> getAllPayments();
    PaymentResponse getPaymentById(Long id);
    List<PaymentResponse> getPaymentsByBookingId(Long bookingId);
    PaymentResponse createPayment(PaymentRequest request);
    PaymentResponse updatePayment(Long id, PaymentRequest request);
    void deletePayment(Long id);
}
