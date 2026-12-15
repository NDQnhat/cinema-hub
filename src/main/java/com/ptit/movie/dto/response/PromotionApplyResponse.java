package com.ptit.movie.dto.response;

import java.math.BigDecimal;

public record PromotionApplyResponse(
        BigDecimal discountAmount,
        BigDecimal finalAmount,
        String message
) {
}
