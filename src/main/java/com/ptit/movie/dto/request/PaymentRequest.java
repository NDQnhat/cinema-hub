package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.PaymentProvider;
import com.ptit.movie.entity.enums.PaymentStatus;
import java.math.BigDecimal;
import java.time.LocalDateTime;

public record PaymentRequest(
        Long bookingId,
        PaymentProvider provider,
        String transactionCode,
        BigDecimal amount,
        PaymentStatus status,
        LocalDateTime paidAt,
        String rawResponse
) {
}

