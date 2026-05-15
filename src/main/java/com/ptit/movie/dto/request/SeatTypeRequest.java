package com.ptit.movie.dto.request;

import java.math.BigDecimal;

public record SeatTypeRequest(
        String name,
        BigDecimal extraPrice
) {
}

