package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.BookingStatus;
import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.List;

public record BookingResponse(
        Long id,
        String bookingCode,
        Long userId,
        Long showtimeId,
        BigDecimal subtotalTicket,
        BigDecimal subtotalFood,
        BigDecimal discountAmount,
        BigDecimal finalAmount,
        BookingStatus status,
        LocalDateTime expiresAt,
        LocalDateTime createdAt,
        String movieTitle,
        String moviePoster,
        String seatCodes,
        Integer totalSeats,
        String userFullName,
        String userEmail,
        Long cinemaId,
        String cinemaName,
        Long roomId,
        String roomName,
        LocalDateTime showtimeStartTime,
        Boolean refundable,
        LocalDateTime refundDeadline,
        List<TicketResponse> tickets
) {
}

