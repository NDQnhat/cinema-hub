package com.ptit.movie.service.impl;

import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.service.SeatService;
import lombok.RequiredArgsConstructor;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;
import java.util.List;

@Service
@RequiredArgsConstructor
public class SeatServiceImpl implements SeatService {

    private final ShowtimeSeatRepository showtimeSeatRepository;

    // Giữ ghế tạm thời (5 phút) — Pessimistic Lock chống race condition
    @Override
    @Transactional
    public void holdSeats(Long showtimeId, List<Long> seatIds, Long userId) {
        List<ShowtimeSeat> seats = showtimeSeatRepository.findWithLockByShowtimeIdAndSeatIdIn(showtimeId, seatIds);

        if (seats.size() != seatIds.size()) {
            throw new RuntimeException("Some seats not found");
        }

        for (ShowtimeSeat seat : seats) {
            if (seat.getStatus() != ShowtimeSeatStatus.AVAILABLE) {
                throw new RuntimeException("SeatAlreadyHoldException: Seat " + seat.getSeat().getId() + " is not available.");
            }
            seat.setStatus(ShowtimeSeatStatus.HELD);
            seat.setHeldBy(userId);
            seat.setHeldUntil(LocalDateTime.now().plusMinutes(5));
        }

        showtimeSeatRepository.saveAll(seats);
    }

    // [BACKGROUND JOB] Giải phóng ghế đã hết thời gian giữ (>5 phút)
    @Override
    @Transactional
    @Scheduled(fixedDelay = 60000)
    public void releaseExpiredHeldSeats() {
        List<ShowtimeSeat> expiredSeats = showtimeSeatRepository.findByStatusAndHeldUntilBefore(ShowtimeSeatStatus.HELD, LocalDateTime.now());
        for (ShowtimeSeat seat : expiredSeats) {
            seat.setStatus(ShowtimeSeatStatus.AVAILABLE);
            seat.setHeldBy(null);
            seat.setHeldUntil(null);
        }
        showtimeSeatRepository.saveAll(expiredSeats);
    }
}
