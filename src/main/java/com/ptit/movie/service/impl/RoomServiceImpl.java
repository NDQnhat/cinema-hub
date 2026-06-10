package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.RoomRequest;
import com.ptit.movie.dto.response.RoomResponse;
import com.ptit.movie.entity.Cinema;
import com.ptit.movie.entity.Room;
import com.ptit.movie.entity.enums.ShowtimeStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.CinemaRepository;
import com.ptit.movie.repository.RoomRepository;
import com.ptit.movie.repository.SeatRepository;
import com.ptit.movie.repository.ShowtimeRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.service.RoomService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.List;

@Service
@RequiredArgsConstructor
public class RoomServiceImpl implements RoomService {

    private final RoomRepository roomRepository;
    private final CinemaRepository cinemaRepository;
    private final ShowtimeRepository showtimeRepository;
    private final ShowtimeSeatRepository showtimeSeatRepository;
    private final SeatRepository seatRepository;
    private final BookingRepository bookingRepository;

    @Override
    @Transactional(readOnly = true)
    public List<RoomResponse> getAllRooms() {
        return roomRepository.findAll().stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional(readOnly = true)
    public RoomResponse getRoomById(Long id) {
        Room room = roomRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Room not found: " + id));
        return mapToResponse(room);
    }

    @Override
    @Transactional
    public RoomResponse createRoom(RoomRequest request) {
        Room room = new Room();
        applyRequest(room, request);
        return mapToResponse(roomRepository.save(room));
    }

    @Override
    @Transactional
    public RoomResponse updateRoom(Long id, RoomRequest request) {
        Room room = roomRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Room not found: " + id));
        applyRequest(room, request);
        return mapToResponse(roomRepository.save(room));
    }

    @Override
    @Transactional
    public void deleteRoom(Long id) {
        Room room = roomRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Room not found: " + id));
        if (showtimeRepository.existsByRoomIdAndStatusIn(id, List.of(ShowtimeStatus.SCHEDULED, ShowtimeStatus.ONGOING))) {
            throw new BusinessException("Cannot delete screen with active showtimes. Cancel them first.");
        }
        for (var showtime : showtimeRepository.findByRoomId(id)) {
            if (bookingRepository.existsByShowtimeId(showtime.getId())) {
                throw new BusinessException("Cannot delete screen with showtimes that already have bookings.");
            }
            showtimeSeatRepository.deleteByShowtimeId(showtime.getId());
            showtimeRepository.delete(showtime);
        }
        showtimeSeatRepository.deleteBySeatRoomId(id);
        seatRepository.deleteByRoomId(id);
        roomRepository.delete(room);
    }

    private void applyRequest(Room room, RoomRequest request) {
        if (request.cinemaId() != null) {
            Cinema cinema = cinemaRepository.findById(request.cinemaId())
                    .orElseThrow(() -> new ResourceNotFoundException("Cinema not found: " + request.cinemaId()));
            room.setCinema(cinema);
        }
        if (request.name() != null) {
            room.setName(request.name());
        }
        if (request.roomType() != null) {
            room.setRoomType(request.roomType());
        }
        if (request.capacity() != null) {
            room.setCapacity(request.capacity());
        }
        if (request.isActive() != null) {
            room.setIsActive(request.isActive());
        }
    }

    private RoomResponse mapToResponse(Room room) {
        return new RoomResponse(
                room.getId(),
                room.getCinema() != null ? room.getCinema().getId() : null,
                room.getName(),
                room.getRoomType(),
                room.getCapacity(),
                room.getIsActive()
        );
    }
}

