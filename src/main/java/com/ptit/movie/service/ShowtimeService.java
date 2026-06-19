package com.ptit.movie.service;

import com.ptit.movie.dto.request.ShowtimeCreateRequest;
import com.ptit.movie.dto.request.ShowtimeRequest;
import com.ptit.movie.dto.response.ShowtimeResponse;

import java.time.LocalDate;
import java.util.List;

public interface ShowtimeService {
    List<Object> getShowtimesByMovieAndDate(Long movieId, LocalDate date);
    List<Object> getShowtimesByCinemaAndDate(Long cinemaId, LocalDate date);
    List<LocalDate> getShowtimeDatesByMovie(Long movieId);
    ShowtimeResponse createShowtime(ShowtimeCreateRequest request);
    List<ShowtimeResponse> getAllShowtimes();
    ShowtimeResponse getShowtimeById(Long id);
    ShowtimeResponse updateShowtime(Long id, ShowtimeRequest request);
    void deleteShowtime(Long id);
}
