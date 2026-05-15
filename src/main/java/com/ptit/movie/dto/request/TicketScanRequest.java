package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.ScanAction;

public record TicketScanRequest(
        Long ticketId,
        Long staffId,
        ScanAction action,
        String gate,
        String note
) {
}

