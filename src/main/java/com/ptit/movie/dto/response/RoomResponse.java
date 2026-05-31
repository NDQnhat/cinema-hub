package com.ptit.movie.dto.response;

public record RoomResponse(
        Long id,
        Long cinemaId,
        String name,
        String roomType,
        Integer capacity,
        Boolean isActive
) {
}

