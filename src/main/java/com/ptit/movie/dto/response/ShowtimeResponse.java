package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.ShowtimeStatus;
import java.math.BigDecimal;
import java.time.LocalDateTime;

public record ShowtimeResponse(
        Long id,
        Long movieId,
        Long roomId,
        Long screenId,
        String roomName,
        Long cinemaId,
        String cinemaName,
        String cinemaAddress,
        LocalDateTime startTime,
        LocalDateTime endTime,
        BigDecimal basePrice,
        ShowtimeStatus status,
        LocalDateTime createdAt,
        String movieTitle
) {
    // Backward-compatible 13-argument constructor
    public ShowtimeResponse(
            Long id,
            Long movieId,
            Long roomId,
            Long screenId,
            String roomName,
            Long cinemaId,
            String cinemaName,
            String cinemaAddress,
            LocalDateTime startTime,
            LocalDateTime endTime,
            BigDecimal basePrice,
            ShowtimeStatus status,
            LocalDateTime createdAt
    ) {
        this(id, movieId, roomId, screenId, roomName, cinemaId, cinemaName, cinemaAddress,
                startTime, endTime, basePrice, status, createdAt, null);
    }
}
