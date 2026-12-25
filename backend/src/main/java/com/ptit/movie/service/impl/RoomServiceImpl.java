package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.RoomRequest;
import com.ptit.movie.dto.response.RoomResponse;
import com.ptit.movie.dto.response.SoftDeletePreviewResponse;
import com.ptit.movie.entity.Cinema;
import com.ptit.movie.entity.Room;
import com.ptit.movie.entity.enums.TicketStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.exception.SoftDeleteBlockedException;
import com.ptit.movie.repository.CinemaRepository;
import com.ptit.movie.repository.RoomRepository;
import com.ptit.movie.repository.SeatRepository;
import com.ptit.movie.repository.ShowtimeRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.repository.TicketRepository;
import com.ptit.movie.service.RoomService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;
import java.util.List;

@Service
@RequiredArgsConstructor
public class RoomServiceImpl implements RoomService {

    private final RoomRepository roomRepository;
    private final CinemaRepository cinemaRepository;
    private final ShowtimeRepository showtimeRepository;
    private final ShowtimeSeatRepository showtimeSeatRepository;
    private final SeatRepository seatRepository;
    private final TicketRepository ticketRepository;

    @Override
    @Transactional(readOnly = true)
    public List<RoomResponse> getAllRooms() {
        return roomRepository.findByIsDeletedFalse().stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional(readOnly = true)
    public RoomResponse getRoomById(Long id) {
        Room room = roomRepository.findByIdAndIsDeletedFalse(id)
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
        Room room = roomRepository.findByIdAndIsDeletedFalse(id)
                .orElseThrow(() -> new ResourceNotFoundException("Room not found: " + id));
        applyRequest(room, request);
        return mapToResponse(roomRepository.save(room));
    }

    @Override
    @Transactional(readOnly = true)
    public SoftDeletePreviewResponse previewDeleteRoom(Long id) {
        Room room = roomRepository.findByIdAndIsDeletedFalse(id)
                .orElseThrow(() -> new ResourceNotFoundException("Room not found: " + id));
        return buildDeletePreview(room);
    }

    @Override
    @Transactional
    public void deleteRoom(Long id) {
        Room room = roomRepository.findByIdAndIsDeletedFalse(id)
                .orElseThrow(() -> new ResourceNotFoundException("Room not found: " + id));
        SoftDeletePreviewResponse preview = buildDeletePreview(room);
        if (preview.blocked()) {
            throw new SoftDeleteBlockedException("Cannot delete room because it still has active showtimes or sold tickets.", preview);
        }

        LocalDateTime deletedAt = LocalDateTime.now();
        seatRepository.softDeleteByRoomId(id, deletedAt);
        roomRepository.softDeleteById(id, deletedAt);
    }

    private void applyRequest(Room room, RoomRequest request) {
        if (request.cinemaId() != null) {
            Cinema cinema = cinemaRepository.findByIdAndIsDeletedFalse(request.cinemaId())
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
            if (request.capacity() <= 0) {
                throw new BusinessException("Room capacity must be greater than 0");
            }
            if (room.getId() != null) {
                long existingSeatCount = seatRepository.countByRoomIdAndIsDeletedFalse(room.getId());
                if (request.capacity() < existingSeatCount) {
                    throw new BusinessException("Room capacity (" + request.capacity()
                            + ") cannot be less than existing seat count (" + existingSeatCount + ")");
                }
            }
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

    private SoftDeletePreviewResponse buildDeletePreview(Room room) {
        var ticketStatuses = List.of(TicketStatus.VALID, TicketStatus.USED, TicketStatus.EXPIRED);
        var showtimes = showtimeRepository
                .findDeleteBlockingShowtimesByRoomId(room.getId(), LocalDateTime.now())
                .stream()
                .map(showtime -> new SoftDeletePreviewResponse.ShowtimeDeleteConstraint(
                        showtime.getId(),
                        room.getId(),
                        room.getName(),
                        showtime.getMovie().getTitle(),
                        showtime.getStartTime(),
                        showtime.getStatus().name()
                ))
                .toList();
        var tickets = ticketRepository
                .findDeleteBlockingTicketsByRoomId(room.getId(), ticketStatuses)
                .stream()
                .map(ticket -> {
                    var showtime = ticket.getBookingDetail().getShowtimeSeat().getShowtime();
                    return new SoftDeletePreviewResponse.TicketDeleteConstraint(
                            ticket.getId(),
                            ticket.getTicketCode(),
                            showtime.getId(),
                            room.getId(),
                            room.getName(),
                            showtime.getMovie().getTitle(),
                            showtime.getStartTime(),
                            ticket.getStatus().name()
                    );
                })
                .toList();
        return new SoftDeletePreviewResponse(
                "ROOM",
                room.getId(),
                room.getName(),
                1,
                seatRepository.countByRoomIdAndIsDeletedFalse(room.getId()),
                showtimes,
                tickets
        );
    }
}

