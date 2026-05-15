package com.ptit.movie.dto.response;

import java.time.LocalDateTime;

public record AuditLogResponse(
        Long id,
        Long userId,
        String action,
        String entityName,
        Long entityId,
        String oldData,
        String newData,
        String ipAddress,
        LocalDateTime createdAt
) {
}

