package com.ptit.movie.dto.request;

import java.time.LocalDateTime;

public record PromotionUsageRequest(
        Long promotionId,
        Long userId,
        Long bookingId,
        LocalDateTime usedAt
) {
}

