package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.CinemaRequest;
import com.ptit.movie.dto.response.CinemaResponse;
import com.ptit.movie.dto.response.SoftDeletePreviewResponse;
import com.ptit.movie.entity.Cinema;
import com.ptit.movie.entity.Room;
import com.ptit.movie.entity.enums.TicketStatus;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.exception.SoftDeleteBlockedException;
import com.ptit.movie.repository.CinemaRepository;
import com.ptit.movie.repository.RoomRepository;
import com.ptit.movie.repository.SeatRepository;
import com.ptit.movie.repository.ShowtimeRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.repository.TicketRepository;
import com.ptit.movie.service.CinemaService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;
import java.util.List;
import java.util.Map;
import java.util.stream.Collectors;

@Service
@RequiredArgsConstructor
@Transactional(readOnly = true)
public class CinemaServiceImpl implements CinemaService {

    private final CinemaRepository cinemaRepository;
    private final RoomRepository roomRepository;
    private final ShowtimeRepository showtimeRepository;
    private final ShowtimeSeatRepository showtimeSeatRepository;
    private final SeatRepository seatRepository;
    private final TicketRepository ticketRepository;

    // Lấy danh sách tất cả rạp đang hoạt động
    @Override
    public List<CinemaResponse> getAllCinemas() {
        return mapCinemaList(cinemaRepository.findByIsDeletedFalse());
    }

    // Lấy chi tiết rạp theo ID
    @Override
    public CinemaResponse getCinemaById(Long id) {
        Cinema cinema = cinemaRepository.findByIdAndIsDeletedFalse(id)
                .orElseThrow(() -> new ResourceNotFoundException("Cinema not found: " + id));
        return mapToResponse(cinema);
    }

    // Tìm rạp theo thành phố
    @Override
    public List<CinemaResponse> getCinemasByCity(String city) {
        return mapCinemaList(cinemaRepository.findByCityIgnoreCaseAndIsActiveTrueAndIsDeletedFalse(city));
    }

    // Tìm rạp gần nhất
    @Override
    public List<CinemaResponse> getNearbyCinemas(Double latitude, Double longitude, Double radiusKm) {
        List<Object[]> rows = cinemaRepository.findNearbyCinemas(latitude, longitude);
        List<Cinema> filtered = rows.stream()
                .filter(row -> {
                    Double distance = (Double) row[1];
                    return radiusKm == null || distance <= radiusKm;
                })
                .map(row -> (Cinema) row[0])
                .toList();
        return mapCinemaList(filtered);
    }

    @Override
    @Transactional
    public CinemaResponse createCinema(CinemaRequest request) {
        Cinema cinema = new Cinema();
        applyRequest(cinema, request);
        return mapToResponse(cinemaRepository.save(cinema));
    }

    @Override
    @Transactional
    public CinemaResponse updateCinema(Long id, CinemaRequest request) {
        Cinema cinema = cinemaRepository.findByIdAndIsDeletedFalse(id)
                .orElseThrow(() -> new ResourceNotFoundException("Cinema not found: " + id));
        applyRequest(cinema, request);
        return mapToResponse(cinemaRepository.save(cinema));
    }

    @Override
    @Transactional(readOnly = true)
    public SoftDeletePreviewResponse previewDeleteCinema(Long id) {
        Cinema cinema = cinemaRepository.findByIdAndIsDeletedFalse(id)
                .orElseThrow(() -> new ResourceNotFoundException("Cinema not found: " + id));
        return buildDeletePreview(cinema);
    }

    @Override
    @Transactional
    public void deleteCinema(Long id) {
        Cinema cinema = cinemaRepository.findByIdAndIsDeletedFalse(id)
                .orElseThrow(() -> new ResourceNotFoundException("Cinema not found: " + id));
        SoftDeletePreviewResponse preview = buildDeletePreview(cinema);
        if (preview.blocked()) {
            throw new SoftDeleteBlockedException("Cannot delete cinema because it still has active showtimes or sold tickets.", preview);
        }

        LocalDateTime deletedAt = LocalDateTime.now();
        seatRepository.softDeleteByRoomCinemaId(id, deletedAt);
        roomRepository.softDeleteByCinemaId(id, deletedAt);
        cinemaRepository.softDeleteById(id, deletedAt);
    }

    private List<CinemaResponse> mapCinemaList(List<Cinema> cinemas) {
        if (cinemas.isEmpty()) {
            return List.of();
        }
        Map<Long, Integer> roomCounts = roomRepository.countActiveRoomsGroupedByCinema().stream()
                .collect(Collectors.toMap(
                        row -> ((Number) row[0]).longValue(),
                        row -> ((Number) row[1]).intValue(),
                        Integer::sum));
        return cinemas.stream()
                .map(cinema -> mapToResponse(cinema, roomCounts.getOrDefault(cinema.getId(), 0)))
                .toList();
    }

    private CinemaResponse mapToResponse(Cinema cinema) {
        return mapToResponse(
                cinema,
                Math.toIntExact(roomRepository.countByCinemaIdAndIsDeletedFalse(cinema.getId())));
    }

    private CinemaResponse mapToResponse(Cinema cinema, int totalRooms) {
        return new CinemaResponse(
                cinema.getId(),
                cinema.getName(),
                cinema.getAddress(),
                cinema.getCity(),
                cinema.getPhone(),
                cinema.getParkingInfo(),
                cinema.getLatitude(),
                cinema.getLongitude(),
                cinema.getIsActive(),
                totalRooms
        );
    }

    private SoftDeletePreviewResponse buildDeletePreview(Cinema cinema) {
        var ticketStatuses = List.of(TicketStatus.VALID, TicketStatus.USED, TicketStatus.EXPIRED);
        var showtimes = showtimeRepository
                .findDeleteBlockingShowtimesByCinemaId(cinema.getId(), LocalDateTime.now())
                .stream()
                .map(showtime -> new SoftDeletePreviewResponse.ShowtimeDeleteConstraint(
                        showtime.getId(),
                        showtime.getRoom().getId(),
                        showtime.getRoom().getName(),
                        showtime.getMovie().getTitle(),
                        showtime.getStartTime(),
                        showtime.getStatus().name()
                ))
                .toList();
        var tickets = ticketRepository
                .findDeleteBlockingTicketsByCinemaId(cinema.getId(), ticketStatuses)
                .stream()
                .map(ticket -> {
                    var showtime = ticket.getBookingDetail().getShowtimeSeat().getShowtime();
                    var room = showtime.getRoom();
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
                "CINEMA",
                cinema.getId(),
                cinema.getName(),
                roomRepository.countByCinemaIdAndIsDeletedFalse(cinema.getId()),
                seatRepository.countByRoomCinemaIdAndIsDeletedFalse(cinema.getId()),
                showtimes,
                tickets
        );
    }

    private void applyRequest(Cinema cinema, CinemaRequest request) {
        if (request.name() != null) {
            cinema.setName(request.name());
        }
        if (request.address() != null) {
            cinema.setAddress(request.address());
        }
        if (request.city() != null) {
            cinema.setCity(request.city());
        }
        if (request.phone() != null) {
            cinema.setPhone(request.phone());
        }
        if (request.parkingInfo() != null) {
            cinema.setParkingInfo(request.parkingInfo());
        }
        if (request.latitude() != null) {
            cinema.setLatitude(request.latitude());
        }
        if (request.longitude() != null) {
            cinema.setLongitude(request.longitude());
        }
        if (request.isActive() != null) {
            cinema.setIsActive(request.isActive());
        } else if (cinema.getIsActive() == null) {
            cinema.setIsActive(true);
        }
    }
}
