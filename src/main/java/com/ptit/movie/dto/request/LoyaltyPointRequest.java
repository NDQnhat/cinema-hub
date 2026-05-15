package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.LoyaltyTier;

public record LoyaltyPointRequest(
        Long userId,
        Integer currentPoints,
        Integer totalEarned,
        LoyaltyTier tier
) {
}

