package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.GenreRequest;
import com.ptit.movie.dto.response.GenreResponse;
import com.ptit.movie.entity.Genre;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.GenreRepository;
import com.ptit.movie.service.GenreService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.List;

@Service
@RequiredArgsConstructor
public class GenreServiceImpl implements GenreService {

    private final GenreRepository genreRepository;

    @Override
    @Transactional(readOnly = true)
    public List<GenreResponse> getAllGenres() {
        return genreRepository.findAll().stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional(readOnly = true)
    public GenreResponse getGenreById(Integer id) {
        Genre genre = genreRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Genre not found: " + id));
        return mapToResponse(genre);
    }

    @Override
    @Transactional
    public GenreResponse createGenre(GenreRequest request) {
        Genre genre = new Genre();
        genre.setName(request.name());
        genre.setSlug(resolveSlug(request));
        return mapToResponse(genreRepository.save(genre));
    }

    @Override
    @Transactional
    public GenreResponse updateGenre(Integer id, GenreRequest request) {
        Genre genre = genreRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Genre not found: " + id));
        if (request.name() != null) {
            genre.setName(request.name());
        }
        if (request.slug() != null || request.name() != null) {
            genre.setSlug(resolveSlug(request));
        }
        return mapToResponse(genreRepository.save(genre));
    }

    @Override
    @Transactional
    public void deleteGenre(Integer id) {
        Genre genre = genreRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Genre not found: " + id));
        genreRepository.deleteMovieAssociations(id);
        genreRepository.delete(genre);
    }

    private GenreResponse mapToResponse(Genre genre) {
        return new GenreResponse(genre.getId(), genre.getName(), genre.getSlug());
    }

    private String resolveSlug(GenreRequest request) {
        if (request.slug() != null && !request.slug().isBlank()) {
            return request.slug().trim();
        }
        String name = request.name() != null ? request.name().trim() : "";
        String slug = name.toLowerCase().replace(" ", "-");
        return slug + "-" + System.currentTimeMillis();
    }
}

