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
        Long movieId,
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
        List<TicketResponse> tickets,
        List<BookingComboItemResponse> combos,
        Integer pointsUsed,
        BigDecimal pointsDiscount
) {
    // Backward-compatible 27-argument constructor
    public BookingResponse(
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
            Long movieId,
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
            List<TicketResponse> tickets,
            List<BookingComboItemResponse> combos
    ) {
        this(
                id, bookingCode, userId, showtimeId,
                subtotalTicket, subtotalFood, discountAmount, finalAmount,
                status, expiresAt, createdAt,
                movieId, movieTitle, moviePoster, seatCodes, totalSeats,
                userFullName, userEmail, cinemaId, cinemaName, roomId, roomName,
                showtimeStartTime, refundable, refundDeadline, tickets, combos,
                0, BigDecimal.ZERO
        );
    }

    // Backward-compatible 26-argument constructor
    public BookingResponse(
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
            Long movieId,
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
        this(
                id, bookingCode, userId, showtimeId,
                subtotalTicket, subtotalFood, discountAmount, finalAmount,
                status, expiresAt, createdAt,
                movieId, movieTitle, moviePoster, seatCodes, totalSeats,
                userFullName, userEmail, cinemaId, cinemaName, roomId, roomName,
                showtimeStartTime, refundable, refundDeadline, tickets, List.of()
        );
    }

    // Backward-compatible 25-argument constructor for existing tests/callers
    public BookingResponse(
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
        this(
                id, bookingCode, userId, showtimeId,
                subtotalTicket, subtotalFood, discountAmount, finalAmount,
                status, expiresAt, createdAt,
                null, movieTitle, moviePoster, seatCodes, totalSeats,
                userFullName, userEmail, cinemaId, cinemaName, roomId, roomName,
                showtimeStartTime, refundable, refundDeadline, tickets, List.of()
        );
    }
}
