package com.ptit.movie.dto.response;

import java.time.LocalDateTime;
import java.util.List;

public record SoftDeletePreviewResponse(
        String targetType,
        Long targetId,
        String targetName,
        long roomCount,
        long seatCount,
        List<ShowtimeDeleteConstraint> showtimes,
        List<TicketDeleteConstraint> tickets
) {
    public boolean blocked() {
        return !showtimes.isEmpty() || !tickets.isEmpty();
    }

    public record ShowtimeDeleteConstraint(
            Long showtimeId,
            Long roomId,
            String roomName,
            String movieTitle,
            LocalDateTime startTime,
            String status
    ) {
    }

    public record TicketDeleteConstraint(
            Long ticketId,
            String ticketCode,
            Long showtimeId,
            Long roomId,
            String roomName,
            String movieTitle,
            LocalDateTime startTime,
            String status
    ) {
    }
}
