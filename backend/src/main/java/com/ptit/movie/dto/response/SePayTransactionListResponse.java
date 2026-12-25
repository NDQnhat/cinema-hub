package com.ptit.movie.dto.response;

import com.fasterxml.jackson.annotation.JsonAlias;
import java.util.List;

public record SePayTransactionListResponse(
        Object status,
        Object messages,
        @JsonAlias({"transactions", "data"})
        List<SePayTransaction> transactions
) {
}
