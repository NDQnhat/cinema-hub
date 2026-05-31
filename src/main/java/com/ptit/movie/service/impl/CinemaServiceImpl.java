package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.CinemaRequest;
import com.ptit.movie.dto.response.CinemaResponse;
import com.ptit.movie.entity.Cinema;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.CinemaRepository;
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

    // Lấy danh sách tất cả rạp đang hoạt động
    @Override
    public List<CinemaResponse> getAllCinemas() {
        return cinemaRepository.findByIsActiveTrue().stream()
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
        }
    }
}
