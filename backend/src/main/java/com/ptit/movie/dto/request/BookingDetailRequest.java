package com.ptit.movie.dto.request;

import java.math.BigDecimal;

public record BookingDetailRequest(
        Long bookingId,
        Long showtimeSeatId,
        BigDecimal ticketPrice
) {
}

