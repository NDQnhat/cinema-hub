package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.HallStatus;
import com.ptit.movie.entity.enums.HallType;

public record HallRequest(
        Long branchId,
        String name,
        HallType hallType,
        Integer totalSeats,
        HallStatus status
) {
}

