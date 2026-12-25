package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.Gender;
import java.time.LocalDate;
import java.time.LocalDateTime;

public record UserResponse(
        Long id,
        String email,
        String phone,
        String fullName,
        String avatarUrl,
        LocalDate dateOfBirth,
        Gender gender,
        Integer roleId,
        Boolean isActive,
        LocalDateTime emailVerifiedAt,
        LocalDateTime lastLoginAt,
        LocalDateTime createdAt,
        LocalDateTime updatedAt,
        String role
) {
    /**
     * Backward-compatible 13-arg constructor.
     */
    public UserResponse(
            Long id,
            String email,
            String phone,
            String fullName,
            String avatarUrl,
            LocalDate dateOfBirth,
            Gender gender,
            Integer roleId,
            Boolean isActive,
            LocalDateTime emailVerifiedAt,
            LocalDateTime lastLoginAt,
            LocalDateTime createdAt,
            LocalDateTime updatedAt
    ) {
        this(id, email, phone, fullName, avatarUrl, dateOfBirth, gender, roleId, isActive,
                emailVerifiedAt, lastLoginAt, createdAt, updatedAt, null);
    }
}
