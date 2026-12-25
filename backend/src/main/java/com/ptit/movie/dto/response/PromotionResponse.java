package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.DiscountType;
import java.math.BigDecimal;
import java.time.LocalDateTime;

public record PromotionResponse(
        Long id,
        String code,
        String description,
        DiscountType discountType,
        BigDecimal discountValue,
        BigDecimal minOrderValue,
        BigDecimal maxDiscount,
        Integer usageLimit,
        Integer usedCount,
        LocalDateTime startTime,
        LocalDateTime endTime,
        Boolean isActive,
        LocalDateTime createdAt
) {
}

