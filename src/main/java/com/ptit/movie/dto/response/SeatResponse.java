package com.ptit.movie.dto.response;

public record SeatResponse(
        Long id,
        Long roomId,
        String row,
        Integer seatNumber,
        String seatType,
        Boolean isActive
) {
}
