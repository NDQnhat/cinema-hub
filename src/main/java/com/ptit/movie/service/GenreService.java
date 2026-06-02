package com.ptit.movie.service;

import com.ptit.movie.dto.request.GenreRequest;
import com.ptit.movie.dto.response.GenreResponse;

import java.util.List;

public interface GenreService {
    List<GenreResponse> getAllGenres();
    GenreResponse getGenreById(Integer id);
    GenreResponse createGenre(GenreRequest request);
    GenreResponse updateGenre(Integer id, GenreRequest request);
    void deleteGenre(Integer id);
}

