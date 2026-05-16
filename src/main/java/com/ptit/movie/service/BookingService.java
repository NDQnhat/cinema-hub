package com.ptit.movie.service;

public interface BookingService {
    Object createBooking(Long userId, Long showtimeId, java.util.List<Long> seatIds);
    void confirmBooking(Long bookingId);
    void cancelBooking(Long bookingId, Long userId);
    void cancelExpiredBookings();
}
