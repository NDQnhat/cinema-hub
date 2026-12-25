package com.ptit.movie.dto.response;

import java.time.LocalDateTime;

public record PromotionUsageResponse(
        Long id,
        Long promotionId,
        Long userId,
        Long bookingId,
        LocalDateTime usedAt
) {
}

