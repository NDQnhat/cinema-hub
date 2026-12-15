package com.ptit.movie.service;

import com.ptit.movie.dto.response.BookingResponse;
import com.ptit.movie.entity.enums.BookingStatus;

import java.util.List;

public interface BookingService {
    BookingResponse createBooking(Long userId, Long showtimeId, java.util.List<Long> seatIds);
    void confirmBooking(Long bookingId);
    void confirmBooking(Long bookingId, Long userId);
    void cancelBooking(Long bookingId, Long userId);
    void expireBooking(Long bookingId, Long userId);
    void cancelPaidBooking(Long bookingId, Long userId);
    void cancelExpiredBookings();
    void updateBookingStatus(Long bookingId, BookingStatus status);
    void deleteBookingByAdmin(Long bookingId);
    List<BookingResponse> getAllBookings();
    BookingResponse getBookingById(Long bookingId);
    List<BookingResponse> getBookingsByUserId(Long userId);
}
