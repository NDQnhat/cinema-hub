package com.ptit.movie.dto.request;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

public record ChangePasswordRequest(
        @NotBlank(message = "Vui long nhap mat khau hien tai")
        String oldPassword,

        @NotBlank(message = "Vui long nhap mat khau moi")
        @Size(min = 8, message = "Mat khau moi phai co it nhat 8 ky tu")
        String newPassword
) {
}
