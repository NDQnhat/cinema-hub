package com.ptit.movie.service;

import com.ptit.movie.dto.request.ShowtimeCreateRequest;

import java.time.LocalDate;
import java.util.List;

public interface ShowtimeService {
    List<Object> getShowtimesByMovieAndDate(Long movieId, LocalDate date);
    List<Object> getShowtimesByCinemaAndDate(Long cinemaId, LocalDate date);
    Object createShowtime(ShowtimeCreateRequest request);
}
