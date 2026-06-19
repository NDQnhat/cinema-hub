package com.ptit.movie.dto.response;

import java.math.BigDecimal;

public record SePayTransaction(
        Long id,
        String transaction_content,
        BigDecimal amount,
        String transaction_date,
        String status
) {
}
