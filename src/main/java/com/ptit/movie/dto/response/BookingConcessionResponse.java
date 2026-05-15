package com.ptit.movie.dto.response;

import java.math.BigDecimal;

public record BookingConcessionResponse(
        Long id,
        Long bookingId,
        Long concessionId,
        Integer quantity,
        BigDecimal unitPrice
) {
}

