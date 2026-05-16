package com.ptit.movie.service.impl;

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
}
