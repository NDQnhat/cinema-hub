package com.ptit.movie.dto.response;

import java.math.BigDecimal;

public record CinemaResponse(
        Long id,
        String name,
        String address,
        String city,
        String phone,
        String parkingInfo,
        BigDecimal latitude,
        BigDecimal longitude,
        Boolean isActive,
        Integer roomCount
) {
}
