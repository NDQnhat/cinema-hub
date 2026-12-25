package com.ptit.movie.dto.request;

import jakarta.validation.constraints.Size;

public record RefundReviewRequest(
        @Size(max = 1000, message = "Ghi chú tối đa 1000 ký tự")
        String adminNote
) {
}
