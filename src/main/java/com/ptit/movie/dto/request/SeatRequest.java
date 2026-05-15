package com.ptit.movie.dto.request;

public record SeatRequest(
        Long hallId,
        String seatRow,
        Integer seatNumber,
        String seatCode,
        Long seatTypeId,
        Boolean isActive
) {
}

