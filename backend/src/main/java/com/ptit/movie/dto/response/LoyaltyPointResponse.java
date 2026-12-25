package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.LoyaltyTier;
import java.time.LocalDateTime;

public record LoyaltyPointResponse(
        Long userId,
        Integer currentPoints,
        Integer totalEarned,
        LoyaltyTier tier,
        LocalDateTime updatedAt
) {
}

