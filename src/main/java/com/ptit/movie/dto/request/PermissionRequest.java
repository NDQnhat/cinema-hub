package com.ptit.movie.dto.request;

public record PermissionRequest(
        String name,
        String slug,
        String description
) {
}

