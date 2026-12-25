package com.ptit.movie.dto.response;

import java.math.BigDecimal;

public record CreateSePayQrResponse(
        String qrUrl,
        String orderCode,
        BigDecimal amount,
        String transferContent
) {
}
