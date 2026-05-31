package com.ptit.movie.service;

import com.ptit.movie.dto.request.SeatRequest;
import com.ptit.movie.dto.response.SeatResponse;

import java.util.List;

public interface SeatService {
    void holdSeats(Long showtimeId, List<Long> seatIds, Long userId);
    void releaseExpiredHeldSeats();
    List<SeatResponse> getAllSeats();
    SeatResponse getSeatById(Long id);
    List<SeatResponse> getSeatsByRoomId(Long roomId);
    SeatResponse createSeat(SeatRequest request);
    SeatResponse updateSeat(Long id, SeatRequest request);
    void deleteSeat(Long id);
}
