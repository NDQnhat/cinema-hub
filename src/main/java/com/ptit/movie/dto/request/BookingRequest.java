package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.BookingStatus;
import java.math.BigDecimal;
import java.time.LocalDateTime;

public record BookingRequest(
        String bookingCode,
        Long userId,
        Long showtimeId,
        BigDecimal subtotalTicket,
        BigDecimal subtotalFood,
        BigDecimal discountAmount,
        BigDecimal finalAmount,
        BookingStatus status,
        LocalDateTime expiresAt
) {
}

