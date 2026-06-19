package com.ptit.movie.service;

import com.ptit.movie.dto.request.MovieCreateRequest;
import com.ptit.movie.dto.request.MovieUpdateRequest;
import com.ptit.movie.dto.response.MovieResponseDTO;
import com.ptit.movie.dto.response.PagedResponse;
import com.ptit.movie.entity.enums.MovieStatus;
import com.ptit.movie.entity.enums.MovieType;
import org.springframework.data.domain.Pageable;

public interface MovieService {
    PagedResponse<MovieResponseDTO> getMovies(MovieStatus status, Pageable pageable);
    MovieResponseDTO getMovieById(Long id);
    PagedResponse<MovieResponseDTO> getComingSoonMovies(Pageable pageable);

    PagedResponse<MovieResponseDTO> getMoviesSortedByDuration(String order, Pageable pageable);
    PagedResponse<MovieResponseDTO> getMoviesByType(MovieType type, Pageable pageable);

    MovieResponseDTO createMovie(MovieCreateRequest request);
    MovieResponseDTO updateMovie(Long id, MovieUpdateRequest request);
    void deleteMovie(Long id);

    PagedResponse<MovieResponseDTO> searchMovies(String keyword, Integer genreId, MovieType type, String country, Integer year, Pageable pageable);
}
