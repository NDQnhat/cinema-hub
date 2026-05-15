package com.ptit.movie.dto.response;

public record RoleResponse(
        Integer id,
        String name,
        String slug,
        String description
) {
}

