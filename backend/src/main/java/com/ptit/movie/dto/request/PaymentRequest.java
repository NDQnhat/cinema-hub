package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.PaymentProvider;
import com.ptit.movie.entity.enums.PaymentStatus;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Positive;
import java.math.BigDecimal;
import java.time.LocalDateTime;

public record PaymentRequest(
        @NotNull(message = "bookingId is required")
        Long bookingId,
        PaymentProvider provider,

        @NotBlank(message = "transactionCode is required")
        String transactionCode,

        @Positive(message = "amount must be positive")
        BigDecimal amount,
        PaymentStatus status,
        LocalDateTime paidAt,
        String rawResponse
) {
}

