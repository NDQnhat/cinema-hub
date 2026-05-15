package com.ptit.movie.dto.response;

public record SeatResponse(
        Long id,
        Long hallId,
        String seatRow,
        Integer seatNumber,
        String seatCode,
        Long seatTypeId,
        Boolean isActive
) {
}

