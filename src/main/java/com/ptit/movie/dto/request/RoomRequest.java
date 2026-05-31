package com.ptit.movie.dto.request;

public record RoomRequest(
        Long cinemaId,
        String name,
        String roomType,
        Integer capacity,
        Boolean isActive
) {
}

