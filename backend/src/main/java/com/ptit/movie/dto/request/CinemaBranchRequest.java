package com.ptit.movie.dto.request;

import java.math.BigDecimal;

public record CinemaBranchRequest(
        Long cinemaId,
        String name,
        String slug,
        String address,
        String city,
        String district,
        BigDecimal latitude,
        BigDecimal longitude,
        String phone,
        Boolean isActive
) {
}

