package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.DiscountType;
import java.math.BigDecimal;
import java.time.LocalDateTime;

public record PromotionRequest(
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
        Boolean isActive
) {
}

