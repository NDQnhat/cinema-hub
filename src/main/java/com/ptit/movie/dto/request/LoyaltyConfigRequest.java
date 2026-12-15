package com.ptit.movie.dto.request;

import jakarta.validation.constraints.DecimalMin;
import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotNull;

import java.math.BigDecimal;

public record LoyaltyConfigRequest(
        @NotNull @DecimalMin("100") BigDecimal vndPerPoint,
        @NotNull @DecimalMin("100") BigDecimal pointRedeemValueVnd,
        @NotNull @Min(1) @Max(100) Integer maxRedeemPercent,
        @NotNull @Min(1) Integer silverMinPoints,
        @NotNull @DecimalMin("0") BigDecimal silverMinSpend,
        @NotNull @Min(1) Integer silverMinTickets,
        @NotNull @DecimalMin("1.0") BigDecimal silverMultiplier,
        @NotNull @Min(1) Integer goldMinPoints,
        @NotNull @DecimalMin("0") BigDecimal goldMinSpend,
        @NotNull @Min(1) Integer goldMinTickets,
        @NotNull @DecimalMin("1.0") BigDecimal goldMultiplier,
        @NotNull @Min(1) Integer platinumMinPoints,
        @NotNull @DecimalMin("0") BigDecimal platinumMinSpend,
        @NotNull @Min(1) Integer platinumMinTickets,
        @NotNull @DecimalMin("1.0") BigDecimal platinumMultiplier
) {
}
