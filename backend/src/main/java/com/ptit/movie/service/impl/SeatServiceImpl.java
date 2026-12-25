package com.ptit.movie.service.impl;

import java.time.LocalDateTime;
import java.util.List;

import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import net.javacrumbs.shedlock.spring.annotation.SchedulerLock;

import com.ptit.movie.dto.request.SeatRequest;
import com.ptit.movie.dto.response.SeatResponse;
import com.ptit.movie.entity.Room;
import com.ptit.movie.entity.Seat;
import com.ptit.movie.entity.SeatType;
import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ConflictException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.RoomRepository;
import com.ptit.movie.repository.SeatRepository;
import com.ptit.movie.repository.SeatTypeRepository;
import com.ptit.movie.repository.ShowtimeRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.service.SeatService;
import com.ptit.movie.service.SeatSelectionRuleValidator;
import com.ptit.movie.service.SeatEventPublisher;

import lombok.RequiredArgsConstructor;

@Service
@RequiredArgsConstructor
public class SeatServiceImpl implements SeatService {

    private final ShowtimeSeatRepository showtimeSeatRepository;
    private final SeatRepository seatRepository;
    private final RoomRepository roomRepository;
    private final SeatTypeRepository seatTypeRepository;
    private final SeatEventPublisher seatEventPublisher;
    private final ShowtimeRepository showtimeRepository;

    @Autowired(required = false)
    private SeatSelectionRuleValidator seatSelectionRuleValidator;

    // Giữ ghế tạm thời — Pessimistic Lock (ORDER BY id ASC) chống race condition & deadlock
    @Override
    @Transactional
    public void holdSeats(Long showtimeId, List<Long> seatIds, Long userId) {
        LocalDateTime now = LocalDateTime.now();
        var showtime = showtimeRepository.findById(showtimeId)
                .orElseThrow(() -> new ResourceNotFoundException("Showtime not found: " + showtimeId));
        if (showtime.getStatus() != com.ptit.movie.entity.enums.ShowtimeStatus.SCHEDULED) {
            throw new BusinessException("Cannot hold seats for this showtime status: " + showtime.getStatus());
        }
        if (showtime.getStartTime() == null || showtime.getStartTime().isBefore(now)) {
            throw new BusinessException("Cannot hold seats for a past or ongoing showtime");
        }
        List<ShowtimeSeat> seats = showtimeSeatRepository.findWithLockByShowtimeIdAndSeatIdIn(showtimeId, seatIds);

        if (seats.size() != seatIds.size()) {
            throw new BusinessException("Some seats not found for this showtime");
        }

        for (ShowtimeSeat seat : seats) {
            boolean isExpiredHold = seat.getStatus() == ShowtimeSeatStatus.HELD
                    && seat.getHeldUntil() != null
                    && !seat.getHeldUntil().isAfter(now);
            if (seat.getStatus() != ShowtimeSeatStatus.AVAILABLE && !isExpiredHold) {
                throw new BusinessException("Seat " + seat.getSeat().getId() + " is not available.");
            }
        }

        if (seatSelectionRuleValidator != null) {
            List<ShowtimeSeat> allShowtimeSeats = showtimeSeatRepository.findByShowtimeIdWithSeatDetails(showtimeId);
            seatSelectionRuleValidator.validateNoSingleSeatGap(allShowtimeSeats, seatIds, now);
        }

        for (ShowtimeSeat seat : seats) {
            seat.setStatus(ShowtimeSeatStatus.HELD);
            seat.setHeldBy(userId);
            seat.setHeldUntil(now.plusMinutes(10));
        }

        showtimeSeatRepository.saveAll(seats);

        // Push event HELD với Seat.id (đồng nhất với ShowtimeSeatResponse.seat_id)
        seats.forEach(seat -> {
            Long seatEntityId = seat.getSeat() != null ? seat.getSeat().getId() : seat.getId();
            seatEventPublisher.publish(showtimeId, seatEntityId, ShowtimeSeatStatus.HELD);
        });
    }

    // [BACKGROUND JOB] Giải phóng ghế đã hết thời gian giữ
    @Override
    @Transactional
    @Scheduled(fixedDelay = 60000)
    @SchedulerLock(name = "releaseExpiredHeldSeats", lockAtMostFor = "50s", lockAtLeastFor = "10s")
    public void releaseExpiredHeldSeats() {
        List<ShowtimeSeat> expiredSeats = showtimeSeatRepository.findByStatusAndHeldUntilBefore(ShowtimeSeatStatus.HELD, LocalDateTime.now());
        if (expiredSeats.isEmpty()) {
            return;
        }
        for (ShowtimeSeat seat : expiredSeats) {
            seat.setStatus(ShowtimeSeatStatus.AVAILABLE);
            seat.setHeldBy(null);
            seat.setHeldUntil(null);
        }
        showtimeSeatRepository.saveAll(expiredSeats);

        expiredSeats.forEach(seat -> {
            if (seat.getShowtime() != null) {
                Long seatEntityId = seat.getSeat() != null ? seat.getSeat().getId() : seat.getId();
                seatEventPublisher.publish(seat.getShowtime().getId(), seatEntityId, ShowtimeSeatStatus.AVAILABLE);
            }
        });
    }

    @Override
    @Transactional(readOnly = true)
    public List<SeatResponse> getAllSeats() {
        return seatRepository.findAll().stream()
                .filter(seat -> !Boolean.TRUE.equals(seat.getIsDeleted()))
                .map(this::mapToResponse)
                .toList();
    }

    @Override
    @Transactional(readOnly = true)
    public SeatResponse getSeatById(Long id) {
        Seat seat = seatRepository.findByIdAndIsDeletedFalse(id)
                .orElseThrow(() -> new ResourceNotFoundException("Seat not found: " + id));
        return mapToResponse(seat);
    }

    @Override
    @Transactional(readOnly = true)
    public List<SeatResponse> getSeatsByRoomId(Long roomId) {
        return seatRepository.findByRoomIdAndIsDeletedFalseOrderByRowAscSeatNumberAsc(roomId).stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional
    public SeatResponse createSeat(SeatRequest request) {
        Seat seat = new Seat();
        applyRequest(seat, request);
        validateSeatUniqueness(seat, null);
        validateRoomCapacity(seat, null);
        return mapToResponse(seatRepository.save(seat));
    }

    @Override
    @Transactional
    public SeatResponse updateSeat(Long id, SeatRequest request) {
        Seat seat = seatRepository.findByIdAndIsDeletedFalse(id)
                .orElseThrow(() -> new ResourceNotFoundException("Seat not found: " + id));
        Long originalRoomId = seat.getRoom() != null ? seat.getRoom().getId() : null;
        applyRequest(seat, request);
        validateSeatUniqueness(seat, id);
        validateRoomCapacity(seat, originalRoomId);
        return mapToResponse(seatRepository.save(seat));
    }

    @Override
    @Transactional
    public void deleteSeat(Long id) {
        seatRepository.findByIdAndIsDeletedFalse(id)
                .orElseThrow(() -> new ResourceNotFoundException("Seat not found: " + id));
        boolean hasActiveBookingSeats = showtimeSeatRepository.existsBySeatIdAndStatusIn(
                id, List.of(ShowtimeSeatStatus.HELD, ShowtimeSeatStatus.BOOKED));
        if (hasActiveBookingSeats) {
            throw new BusinessException("Cannot delete seat because it is currently held or booked in a showtime");
        }
        seatRepository.softDeleteById(id, LocalDateTime.now());
    }

    private void applyRequest(Seat seat, SeatRequest request) {
        if (request.roomId() != null) {
            Room room = roomRepository.findByIdAndIsDeletedFalse(request.roomId())
                    .orElseThrow(() -> new ResourceNotFoundException("Room not found: " + request.roomId()));
            seat.setRoom(room);
        }
        if (request.row() != null) {
            seat.setRow(request.row().trim().toUpperCase());
        }
        if (request.seatNumber() != null) {
            if (request.seatNumber() <= 0) {
                throw new BusinessException("seatNumber must be greater than 0");
            }
            seat.setSeatNumber(request.seatNumber());
        }
        if (request.seatType() != null) {
            String seatTypeName = normalizeSeatTypeName(request.seatType());
            SeatType st = seatTypeRepository.findByName(seatTypeName)
                    .orElseThrow(() -> new ResourceNotFoundException("Seat type not found: " + request.seatType()));
            seat.setSeatType(st);
        }
        if (request.isActive() != null) {
            seat.setIsActive(request.isActive());
        } else if (seat.getIsActive() == null) {
            seat.setIsActive(true);
        }
    }

    private void validateSeatUniqueness(Seat seat, Long currentSeatId) {
        if (seat.getRoom() == null || seat.getRow() == null || seat.getSeatNumber() == null) {
            return;
        }
        boolean exists = currentSeatId == null
                ? seatRepository.existsByRoomIdAndRowIgnoreCaseAndSeatNumberAndIsDeletedFalse(
                        seat.getRoom().getId(), seat.getRow(), seat.getSeatNumber())
                : seatRepository.existsByRoomIdAndRowIgnoreCaseAndSeatNumberAndIsDeletedFalseAndIdNot(
                        seat.getRoom().getId(), seat.getRow(), seat.getSeatNumber(), currentSeatId);
        if (exists) {
            throw new ConflictException("Seat " + seat.getRow() + seat.getSeatNumber() + " already exists in this room");
        }
    }

    private void validateRoomCapacity(Seat seat, Long originalRoomId) {
        Room room = seat.getRoom();
        if (room == null || room.getCapacity() == null) {
            return;
        }

        long currentSeatCount = seatRepository.countByRoomIdAndIsDeletedFalse(room.getId());
        boolean existingSeatInSameRoom = seat.getId() != null && room.getId().equals(originalRoomId);
        long targetSeatCount = existingSeatInSameRoom ? currentSeatCount : currentSeatCount + 1;

        if (targetSeatCount > room.getCapacity()) {
            throw new BusinessException("Cannot create seat because room capacity is " + room.getCapacity()
                    + " and the room already has " + currentSeatCount + " seats");
        }
    }

    private SeatResponse mapToResponse(Seat seat) {
        return new SeatResponse(
                seat.getId(),
                seat.getRoom() != null ? seat.getRoom().getId() : null,
                seat.getRow(),
                seat.getSeatNumber(),
                seat.getSeatType() != null ? seat.getSeatType().getName() : null,
                seat.getIsActive()
        );
    }

    private String normalizeSeatTypeName(String seatType) {
        return "NORMAL".equalsIgnoreCase(seatType) ? "STANDARD" : seatType;
    }
}
