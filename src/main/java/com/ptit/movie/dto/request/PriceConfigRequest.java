package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.HallType;
import com.ptit.movie.entity.enums.PriceDayType;
import com.ptit.movie.entity.enums.TimeSlot;
import java.math.BigDecimal;

public record PriceConfigRequest(
        PriceDayType dayType,
        TimeSlot timeSlot,
        Long seatTypeId,
        HallType hallType,
        BigDecimal surchargeAmount
) {
}

