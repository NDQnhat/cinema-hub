package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.ConcessionCategory;
import java.math.BigDecimal;

public record ConcessionResponse(
        Long id,
        String name,
        String description,
        BigDecimal price,
        String imageUrl,
        ConcessionCategory category,
        Boolean isActive
) {
}

