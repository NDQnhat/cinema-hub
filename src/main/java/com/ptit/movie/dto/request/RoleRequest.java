package com.ptit.movie.dto.request;

public record RoleRequest(
        String name,
        String slug,
        String description
) {
}

