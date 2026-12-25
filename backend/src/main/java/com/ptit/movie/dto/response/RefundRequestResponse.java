package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.RefundRequestStatus;
import java.math.BigDecimal;
import java.time.LocalDateTime;

public record RefundRequestResponse(
        Long id,
        Long bookingId,
        String bookingCode,
        String movieTitle,
        LocalDateTime showtimeStartTime,
        Long userId,
        String userFullName,
        String userEmail,
        Long paymentId,
        BigDecimal amount,
        String reason,
        RefundRequestStatus status,
        String adminNote,
        Long reviewedById,
        String reviewedByName,
        LocalDateTime reviewedAt,
        LocalDateTime createdAt
) {
}
