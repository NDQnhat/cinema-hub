package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.ScanAction;
import java.time.LocalDateTime;

public record TicketScanResponse(
        Long id,
        Long ticketId,
        Long staffId,
        ScanAction action,
        String gate,
        String note,
        LocalDateTime createdAt
) {
}

