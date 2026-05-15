package com.ptit.movie.dto.request;

public record RolePermissionRequest(
        Integer roleId,
        Integer permissionId
) {
}

