package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.PaymentProvider;
import com.ptit.movie.entity.enums.PaymentStatus;
import java.math.BigDecimal;
import java.time.LocalDateTime;

public record PaymentResponse(
        Long id,
        Long bookingId,
        String bookingCode,
        String userFullName,
        String userEmail,
        PaymentProvider provider,
        String transactionCode,
        BigDecimal amount,
        PaymentStatus status,
        LocalDateTime paidAt,
        String rawResponse,
        LocalDateTime createdAt
) {
}

