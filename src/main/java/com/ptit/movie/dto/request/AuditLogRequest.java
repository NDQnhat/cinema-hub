package com.ptit.movie.dto.request;

public record AuditLogRequest(
        Long userId,
        String action,
        String entityName,
        Long entityId,
        String oldData,
        String newData,
        String ipAddress
) {
}

