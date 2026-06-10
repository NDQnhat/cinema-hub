package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.HallType;
import com.ptit.movie.entity.enums.PriceDayType;
import com.ptit.movie.entity.enums.TimeSlot;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.PositiveOrZero;
import java.math.BigDecimal;

public record PriceConfigRequest(
        @NotNull(message = "dayType is required")
        PriceDayType dayType,
        @NotNull(message = "timeSlot is required")
        TimeSlot timeSlot,
        @NotNull(message = "seatTypeId is required")
        Long seatTypeId,
        @NotNull(message = "hallType is required")
        HallType hallType,
        @NotNull(message = "surchargeAmount is required")
        @PositiveOrZero(message = "surchargeAmount must be greater than or equal to 0")
        BigDecimal surchargeAmount
) {
}

