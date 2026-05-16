package com.ptit.movie.service;

public interface PaymentService {
    String initiatePayment(Long bookingId);
    void handleWebhook(java.util.Map<String, String> payload);
}
