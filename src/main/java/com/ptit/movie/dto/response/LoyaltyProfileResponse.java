package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.LoyaltyTier;
import java.math.BigDecimal;
import java.time.LocalDateTime;

public record LoyaltyProfileResponse(
        Long userId,
        Integer currentPoints,
        Integer totalEarned,
        BigDecimal totalSpend,
        Integer totalTickets,
        LoyaltyTier tier,
        BigDecimal tierMultiplier,
        LoyaltyTier nextTier,
        Integer nextTierProgressPercent,
        Integer pointsToNextTier,
        BigDecimal spendToNextTier,
        Integer ticketsToNextTier,
        LocalDateTime updatedAt,
        LoyaltyConfigResponse config
) {
}
