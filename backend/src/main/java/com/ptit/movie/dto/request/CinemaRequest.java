package com.ptit.movie.dto.request;

import java.math.BigDecimal;

public record CinemaRequest(
        String name,
        String address,
        String city,
        String phone,
        String parkingInfo,
        BigDecimal latitude,
        BigDecimal longitude,
        Boolean isActive
) {
}
