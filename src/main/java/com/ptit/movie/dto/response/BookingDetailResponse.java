package com.ptit.movie.dto.response;

import java.math.BigDecimal;
import java.time.LocalDateTime;

public record BookingDetailResponse(
        Long id,
        Long bookingId,
        Long showtimeSeatId,
        BigDecimal ticketPrice,
        LocalDateTime createdAt
) {
}

