package com.ptit.movie.dto.response;

import java.math.BigDecimal;

public record SeatTypeResponse(
        Long id,
        String name,
        BigDecimal extraPrice
) {
}

