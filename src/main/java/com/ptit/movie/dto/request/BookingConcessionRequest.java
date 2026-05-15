package com.ptit.movie.dto.request;

import java.math.BigDecimal;

public record BookingConcessionRequest(
        Long bookingId,
        Long concessionId,
        Integer quantity,
        BigDecimal unitPrice
) {
}

