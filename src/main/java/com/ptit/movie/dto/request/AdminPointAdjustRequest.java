package com.ptit.movie.dto.request;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Size;

public record AdminPointAdjustRequest(
        @NotNull(message = "Số điểm điều chỉnh không được để trống")
        Integer delta,
        @NotBlank(message = "Vui lòng nhập lý do điều chỉnh")
        @Size(max = 255, message = "Lý do tối đa 255 ký tự")
        String reason
) {
}
