package com.ptit.movie.event;

import com.ptit.movie.entity.enums.ShowtimeSeatStatus;

/**
 * Domain event cho trạng thái ghế realtime.
 * Được publish qua SSE khi trạng thái ghế thay đổi.
 *
 * @param showtimeId ID suất chiếu
 * @param seatId     ID ghế (ShowtimeSeat.id)
 * @param status     Trạng thái mới của ghế
 */
public record SeatStatusEvent(Long showtimeId, Long seatId, ShowtimeSeatStatus status) {}
