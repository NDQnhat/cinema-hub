package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.CinemaRequest;
import com.ptit.movie.dto.response.CinemaResponse;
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
import com.ptit.movie.service.CinemaService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.List;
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
    private final BookingRepository bookingRepository;

    // Lấy danh sách tất cả rạp đang hoạt động
    @Override
    public List<CinemaResponse> getAllCinemas() {
        return cinemaRepository.findAll().stream()
                .map(this::mapToResponse)
                .collect(Collectors.toList());
    }

    // Lấy chi tiết rạp theo ID
    @Override
    public CinemaResponse getCinemaById(Long id) {
        Cinema cinema = cinemaRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Cinema not found: " + id));
        return mapToResponse(cinema);
    }

    // Tìm rạp theo thành phố
    @Override
    public List<CinemaResponse> getCinemasByCity(String city) {
        return cinemaRepository.findByCityIgnoreCaseAndIsActiveTrue(city).stream()
                .map(this::mapToResponse)
                .collect(Collectors.toList());
    }

    // Tìm rạp gần nhất
    @Override
    public List<CinemaResponse> getNearbyCinemas(Double latitude, Double longitude, Double radiusKm) {
        List<Object[]> rows = cinemaRepository.findNearbyCinemas(latitude, longitude);
        return rows.stream()
                .filter(row -> {
                    Double distance = (Double) row[1];
                    return radiusKm == null || distance <= radiusKm;
                })
                .map(row -> (Cinema) row[0])
                .map(this::mapToResponse)
                .collect(Collectors.toList());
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
        Cinema cinema = cinemaRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Cinema not found: " + id));
        applyRequest(cinema, request);
        return mapToResponse(cinemaRepository.save(cinema));
    }

    @Override
    @Transactional
    public void deleteCinema(Long id) {
        Cinema cinema = cinemaRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Cinema not found: " + id));
        if (showtimeRepository.existsByRoomCinemaIdAndStatusIn(id, List.of(ShowtimeStatus.SCHEDULED, ShowtimeStatus.ONGOING))) {
            throw new BusinessException("Cannot delete cinema with active showtimes. Cancel them first.");
        }
        for (Room room : roomRepository.findByCinemaId(id)) {
            for (var showtime : showtimeRepository.findByRoomId(room.getId())) {
                if (bookingRepository.existsByShowtimeId(showtime.getId())) {
                    throw new BusinessException("Cannot delete cinema with showtimes that already have bookings.");
                }
                showtimeSeatRepository.deleteByShowtimeId(showtime.getId());
                showtimeRepository.delete(showtime);
            }
        }
        showtimeSeatRepository.deleteBySeatRoomCinemaId(id);
        seatRepository.deleteByRoomCinemaId(id);
        roomRepository.deleteByCinemaId(id);
        cinemaRepository.delete(cinema);
    }

    private CinemaResponse mapToResponse(Cinema cinema) {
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
                cinema.getRooms() != null ? cinema.getRooms().size() : 0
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
