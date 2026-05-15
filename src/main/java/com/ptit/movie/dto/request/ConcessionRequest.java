package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.ConcessionCategory;
import java.math.BigDecimal;

public record ConcessionRequest(
        String name,
        String description,
        BigDecimal price,
        String imageUrl,
        ConcessionCategory category,
        Boolean isActive
) {
}

