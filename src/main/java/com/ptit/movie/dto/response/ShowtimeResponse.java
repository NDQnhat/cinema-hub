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
        LocalDateTime createdAt
) {
}
