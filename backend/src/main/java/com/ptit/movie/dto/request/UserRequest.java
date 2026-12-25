package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.Gender;
import java.time.LocalDate;

public record UserRequest(
        String email,
        String phone,
        String password,
        String fullName,
        String avatarUrl,
        LocalDate dateOfBirth,
        Gender gender,
        Integer roleId,
        Boolean isActive
) {
}

