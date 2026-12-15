package com.ptit.movie.dto.response;

import java.math.BigDecimal;
import java.time.LocalDateTime;

public record LoyaltyConfigResponse(
        Long id,
        BigDecimal vndPerPoint,
        BigDecimal pointRedeemValueVnd,
        Integer maxRedeemPercent,
        Integer silverMinPoints,
        BigDecimal silverMinSpend,
        Integer silverMinTickets,
        BigDecimal silverMultiplier,
        Integer goldMinPoints,
        BigDecimal goldMinSpend,
        Integer goldMinTickets,
        BigDecimal goldMultiplier,
        Integer platinumMinPoints,
        BigDecimal platinumMinSpend,
        Integer platinumMinTickets,
        BigDecimal platinumMultiplier,
        LocalDateTime updatedAt
) {
}
