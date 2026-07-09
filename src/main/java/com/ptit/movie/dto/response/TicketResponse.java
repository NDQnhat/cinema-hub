package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.TicketStatus;
import java.time.LocalDateTime;

public record TicketResponse(
        Long id,
        Long bookingDetailId,
        String ticketCode,
        String qrToken,
        String qrUrl,
        TicketStatus status,
        Boolean checkedIn,
        LocalDateTime checkedInAt,
        LocalDateTime createdAt
) {
}

