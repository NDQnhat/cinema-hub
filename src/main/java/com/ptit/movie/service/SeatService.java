package com.ptit.movie.service;

import java.util.List;

public interface SeatService {
    void holdSeats(Long showtimeId, List<Long> seatIds, Long userId);
    void releaseExpiredHeldSeats();
}
