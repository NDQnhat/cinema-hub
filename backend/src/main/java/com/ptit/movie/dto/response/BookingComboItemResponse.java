package com.ptit.movie.dto.response;

import java.math.BigDecimal;

public record BookingComboItemResponse(
        Long comboId,
        String comboName,
        Integer quantity,
        BigDecimal price
) {
}
