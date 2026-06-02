package com.ptit.movie.dto.request;

public record SeatRequest(
        Long roomId,
        String row,
        Integer seatNumber,
        String seatType,
        Boolean isActive
) {
}
