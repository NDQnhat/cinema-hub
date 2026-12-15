package com.ptit.movie.dto.request;

import jakarta.validation.constraints.Min;

public record ConcessionStockUpdateRequest(
        @Min(value = 0, message = "Số lượng tồn kho không được âm")
        Integer stock,
        Integer delta
) {
}
