package com.ptit.movie.service;

import com.ptit.movie.dto.request.CinemaRequest;
import com.ptit.movie.dto.response.CinemaResponse;

import java.util.List;

public interface CinemaService {
    List<CinemaResponse> getAllCinemas();
    CinemaResponse getCinemaById(Long id);
    List<CinemaResponse> getCinemasByCity(String city);
    CinemaResponse createCinema(CinemaRequest request);
    CinemaResponse updateCinema(Long id, CinemaRequest request);
    void deleteCinema(Long id);
    List<CinemaResponse> getNearbyCinemas(Double latitude, Double longitude, Double radiusKm);
}
