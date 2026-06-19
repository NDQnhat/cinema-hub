package com.ptit.movie.service.impl;

import java.time.LocalDateTime;
import java.util.List;

import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import com.ptit.movie.dto.request.SeatRequest;
import com.ptit.movie.dto.response.SeatResponse;
import com.ptit.movie.entity.Room;
import com.ptit.movie.entity.Seat;
import com.ptit.movie.entity.SeatType;
import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.RoomRepository;
import com.ptit.movie.repository.SeatRepository;
import com.ptit.movie.repository.SeatTypeRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.service.SeatService;

import lombok.RequiredArgsConstructor;

@Service
@RequiredArgsConstructor
public class SeatServiceImpl implements SeatService {

    private final ShowtimeSeatRepository showtimeSeatRepository;
    private final SeatRepository seatRepository;
    private final RoomRepository roomRepository;
    private final SeatTypeRepository seatTypeRepository;

    // Giữ ghế tạm thời (5 phút) — Pessimistic Lock chống race condition
    @Override
    @Transactional
    public void holdSeats(Long showtimeId, List<Long> seatIds, Long userId) {
        List<ShowtimeSeat> seats = showtimeSeatRepository.findWithLockByShowtimeIdAndSeatIdIn(showtimeId, seatIds);

        if (seats.size() != seatIds.size()) {
            throw new BusinessException("Some seats not found for this showtime");
        }

        for (ShowtimeSeat seat : seats) {
            if (seat.getStatus() != ShowtimeSeatStatus.AVAILABLE) {
                throw new BusinessException("Seat " + seat.getSeat().getId() + " is not available.");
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
        validateRoomCapacity(seat, originalRoomId);
        return mapToResponse(seatRepository.save(seat));
    }

    @Override
    @Transactional
    public void deleteSeat(Long id) {
        Seat seat = seatRepository.findByIdAndIsDeletedFalse(id)
                .orElseThrow(() -> new ResourceNotFoundException("Seat not found: " + id));
        seatRepository.softDeleteById(id, LocalDateTime.now());
    }

    private void applyRequest(Seat seat, SeatRequest request) {
        if (request.roomId() != null) {
            Room room = roomRepository.findByIdAndIsDeletedFalse(request.roomId())
                    .orElseThrow(() -> new ResourceNotFoundException("Room not found: " + request.roomId()));
            seat.setRoom(room);
        }
        if (request.row() != null) {
            seat.setRow(request.row());
        }
        if (request.seatNumber() != null) {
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
                seat.getSeatType() != null ? normalizeSeatTypeForClient(seat.getSeatType().getName()) : null,
                seat.getIsActive()
        );
    }

    private String normalizeSeatTypeName(String seatType) {
        return "NORMAL".equalsIgnoreCase(seatType) ? "STANDARD" : seatType;
    }

    private String normalizeSeatTypeForClient(String seatType) {
        return "STANDARD".equalsIgnoreCase(seatType) ? "NORMAL" : seatType;
    }
}
