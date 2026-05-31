package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.BookingStatus;

public record BookingStatusUpdateRequest(
        BookingStatus status
) {
}

