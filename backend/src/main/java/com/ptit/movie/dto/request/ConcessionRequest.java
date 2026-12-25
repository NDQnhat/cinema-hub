package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.ConcessionCategory;
import jakarta.validation.constraints.DecimalMin;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Size;
import java.math.BigDecimal;

public record ConcessionRequest(
        @NotBlank(message = "Tên combo không được để trống")
        @Size(max = 200, message = "Tên combo tối đa 200 ký tự")
        String name,
        String description,
        @NotNull(message = "Giá combo không được để trống")
        @DecimalMin(value = "0", inclusive = true, message = "Giá combo không được âm")
        BigDecimal price,
        @Size(max = 500, message = "URL hình ảnh tối đa 500 ký tự")
        String imageUrl,
        @NotNull(message = "Danh mục combo không được để trống")
        ConcessionCategory category,
        Boolean isActive,
        @Min(value = 0, message = "Số lượng tồn kho không được âm")
        Integer stock
) {
    /**
     * Backward-compatible 6-arg constructor.
     */
    public ConcessionRequest(
            String name,
            String description,
            BigDecimal price,
            String imageUrl,
            ConcessionCategory category,
            Boolean isActive
    ) {
        this(name, description, price, imageUrl, category, isActive, 0);
    }
}
