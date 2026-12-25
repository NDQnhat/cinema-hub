package com.ptit.movie.dto.request;

import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotNull;

public record LoyaltyRedeemRequest(
        @NotNull(message = "Số điểm cần quy đổi không được để trống")
        @Min(value = 1, message = "Số điểm quy đổi phải lớn hơn 0")
        Integer points
) {
}
