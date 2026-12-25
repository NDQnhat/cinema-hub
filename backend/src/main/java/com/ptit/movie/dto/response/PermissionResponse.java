package com.ptit.movie.dto.response;

public record PermissionResponse(
        Integer id,
        String name,
        String slug,
        String description
) {
}

