package com.ptit.movie.dto.response;

import java.math.BigDecimal;
import java.time.LocalDateTime;

public record CinemaBranchResponse(
        Long id,
        Long cinemaId,
        String name,
        String slug,
        String address,
        String city,
        String district,
        BigDecimal latitude,
        BigDecimal longitude,
        String phone,
        Boolean isActive,
        LocalDateTime createdAt
) {
}

