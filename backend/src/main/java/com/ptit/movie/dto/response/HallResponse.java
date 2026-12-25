package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.HallStatus;
import com.ptit.movie.entity.enums.HallType;

public record HallResponse(
        Long id,
        Long branchId,
        String name,
        HallType hallType,
        Integer totalSeats,
        HallStatus status
) {
}

