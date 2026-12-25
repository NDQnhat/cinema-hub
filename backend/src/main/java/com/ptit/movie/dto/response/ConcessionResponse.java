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
        Boolean isActive,
        Integer stock
) {
    /**
     * Backward-compatible 7-arg constructor.
     */
    public ConcessionResponse(
            Long id,
            String name,
            String description,
            BigDecimal price,
            String imageUrl,
            ConcessionCategory category,
            Boolean isActive
    ) {
        this(id, name, description, price, imageUrl, category, isActive, 0);
    }
}
