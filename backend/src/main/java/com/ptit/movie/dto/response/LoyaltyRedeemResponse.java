package com.ptit.movie.dto.response;

import java.math.BigDecimal;

public record LoyaltyRedeemResponse(
        Long bookingId,
        Integer pointsUsed,
        BigDecimal pointsDiscount,
        BigDecimal finalAmount,
        Integer remainingPoints
) {
}
