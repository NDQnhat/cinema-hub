package com.ptit.movie.dto.response;

import com.fasterxml.jackson.annotation.JsonAlias;
import com.fasterxml.jackson.annotation.JsonIgnoreProperties;
import java.math.BigDecimal;

@JsonIgnoreProperties(ignoreUnknown = true)
public record SePayTransaction(
        Long id,
        @JsonAlias({
                "transactionContent",
                "transaction_content",
                "content",
                "description",
                "reference",
                "memo"
        })
        String transaction_content,
        @JsonAlias({
                "amount_in",
                "amountIn",
                "transfer_amount",
                "transferAmount",
                "amount",
                "money",
                "value"
        })
        BigDecimal amount,
        @JsonAlias({"transactionDate", "transaction_date", "created_at", "createdAt"})
        String transaction_date,
        String status
) {
}
