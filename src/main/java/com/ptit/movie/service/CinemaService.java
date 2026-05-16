package com.ptit.movie.service;

import com.ptit.movie.dto.response.CinemaResponse;

import java.util.List;

public interface CinemaService {
    List<CinemaResponse> getAllCinemas();
    CinemaResponse getCinemaById(Long id);
    List<CinemaResponse> getCinemasByCity(String city);
}
