package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.LoyaltyTier;
import java.math.BigDecimal;
import java.time.LocalDateTime;

public record AdminLoyaltyMemberResponse(
        Long userId,
        String fullName,
        String email,
        Integer currentPoints,
        Integer totalEarned,
        BigDecimal totalSpend,
        Integer totalTickets,
        LoyaltyTier tier,
        LocalDateTime updatedAt
) {
}
