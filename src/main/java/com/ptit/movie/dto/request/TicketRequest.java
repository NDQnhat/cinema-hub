package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.TicketStatus;
import java.time.LocalDateTime;

public record TicketRequest(
        Long bookingDetailId,
        String ticketCode,
        String qrToken,
        TicketStatus status,
        Boolean checkedIn,
        LocalDateTime checkedInAt
) {
}

