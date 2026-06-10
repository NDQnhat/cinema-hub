package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.MovieCreateRequest;
import com.ptit.movie.dto.response.MovieResponseDTO;
import com.ptit.movie.dto.response.PagedResponse;
import com.ptit.movie.entity.Actor;
import com.ptit.movie.entity.Director;
import com.ptit.movie.entity.Genre;
import com.ptit.movie.entity.Movie;
import com.ptit.movie.entity.MovieActor;
import com.ptit.movie.entity.enums.MovieStatus;
import com.ptit.movie.entity.enums.ShowtimeStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.mapper.MovieMapper;
import com.ptit.movie.repository.ActorRepository;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.DirectorRepository;
import com.ptit.movie.repository.GenreRepository;
import com.ptit.movie.repository.MovieRepository;
import com.ptit.movie.repository.ShowtimeRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.repository.specification.MovieSpecification;
import com.ptit.movie.service.MovieService;
import lombok.RequiredArgsConstructor;
import org.springframework.cache.annotation.CacheEvict;
import org.springframework.cache.annotation.Cacheable;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.HashSet;
import java.util.List;
import java.util.Set;
import java.util.stream.Collectors;
import java.time.LocalDateTime;

@Service
@RequiredArgsConstructor
public class MovieServiceImpl implements MovieService {

    private final MovieRepository movieRepository;
    private final GenreRepository genreRepository;
    private final ActorRepository actorRepository;
    private final DirectorRepository directorRepository;
    private final ShowtimeRepository showtimeRepository;
    private final ShowtimeSeatRepository showtimeSeatRepository;
    private final BookingRepository bookingRepository;
    private final MovieMapper movieMapper;

    @Override
    @Transactional(readOnly = true)
    @Cacheable(value = "movies", key = "'movies::status::' + (#status != null ? #status : 'ALL') + '::page::' + #pageable.pageNumber + '::size::' + #pageable.pageSize")
    public PagedResponse<MovieResponseDTO> getMovies(MovieStatus status, Pageable pageable) {
        Page<Movie> moviePage;
        if (status != null) {
            moviePage = movieRepository.findByStatus(status, pageable);
        } else {
            moviePage = movieRepository.findAll(pageable);
        }
        Page<MovieResponseDTO> dtoPage = moviePage.map(movieMapper::toResponseDTO);
        return new PagedResponse<>(dtoPage);
    }

    @Override
    @Transactional(readOnly = true)
    public MovieResponseDTO getMovieById(Long id) {
        Movie movie = movieRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Movie not found with id: " + id));
        return movieMapper.toResponseDTO(movie);
    }

    @Override
    @Transactional(readOnly = true)
    public PagedResponse<MovieResponseDTO> getComingSoonMovies(Pageable pageable) {
        return getMovies(MovieStatus.COMING_SOON, pageable);
    }

    @Override
    @Transactional
    @CacheEvict(value = "movies", allEntries = true)
    public MovieResponseDTO createMovie(MovieCreateRequest request) {
        Movie movie = new Movie();
        mapRequestToMovie(request, movie);
        movie = movieRepository.save(movie);
        return movieMapper.toResponseDTO(movie);
    }

    @Override
    @Transactional
    @CacheEvict(value = "movies", allEntries = true)
    public MovieResponseDTO updateMovie(Long id, MovieCreateRequest request) {
        Movie movie = movieRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Movie not found with id: " + id));
        mapRequestToMovie(request, movie);
        movie = movieRepository.save(movie);
        return movieMapper.toResponseDTO(movie);
    }

    @Override
    @Transactional
    @CacheEvict(value = "movies", allEntries = true)
    public void deleteMovie(Long id) {
        Movie movie = movieRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Movie not found with id: " + id));

        if (showtimeRepository.existsByMovieIdAndStatusIn(id, List.of(ShowtimeStatus.SCHEDULED, ShowtimeStatus.ONGOING))) {
            throw new BusinessException("Cannot delete movie with active showtimes. Cancel them first.");
        }

        for (var showtime : showtimeRepository.findByMovieId(id)) {
            if (bookingRepository.existsByShowtimeId(showtime.getId())) {
                throw new BusinessException("Cannot delete movie with showtimes that already have bookings.");
            }
            showtimeSeatRepository.deleteByShowtimeId(showtime.getId());
            showtimeRepository.delete(showtime);
        }

        movie.getGenres().clear();
        movie.getActors().clear();
        movieRepository.delete(movie);
    }

    @Override
    @Transactional(readOnly = true)
    public PagedResponse<MovieResponseDTO> searchMovies(String keyword, Integer genreId, String country, Integer year, Pageable pageable) {
        Page<Movie> moviePage = movieRepository.findAll(
                MovieSpecification.filterMovies(keyword, genreId, country, year),
                pageable
        );
        Page<MovieResponseDTO> dtoPage = moviePage.map(movieMapper::toResponseDTO);
        return new PagedResponse<>(dtoPage);
    }

    private void mapRequestToMovie(MovieCreateRequest request, Movie movie) {
        movie.setTitle(request.getTitle());
        if (movie.getSlug() == null) {
            movie.setSlug(request.getTitle().toLowerCase().replace(" ", "-") + "-" + System.currentTimeMillis());
        }
        movie.setDescription(request.getDescription());
        movie.setDurationMinutes(request.getDurationMinutes() != null ? request.getDurationMinutes() : 90);
        movie.setReleaseDate(request.getReleaseDate());
        movie.setAgeLimit(request.getAgeLimit() != null ? request.getAgeLimit() : 0);
        movie.setPosterUrl(request.getPosterUrl());
        movie.setTrailerUrl(request.getTrailerUrl());
        movie.setStatus(request.getStatus() != null ? request.getStatus() : MovieStatus.COMING_SOON);
        movie.setCountry(request.getCountry());
        movie.setIs3d(movie.getIs3d() != null ? movie.getIs3d() : false);
        if (movie.getCreatedAt() == null) {
            movie.setCreatedAt(LocalDateTime.now());
        }
        movie.setUpdatedAt(LocalDateTime.now());

        if (request.getDirectorId() != null) {
            Director director = directorRepository.findById(request.getDirectorId())
                    .orElseThrow(() -> new ResourceNotFoundException("Director not found"));
            movie.setDirector(director);
        }

        if (request.getGenreIds() != null && !request.getGenreIds().isEmpty()) {
            List<Genre> genres = genreRepository.findAllById(request.getGenreIds());
            movie.setGenres(new HashSet<>(genres));
        }

        if (request.getActorIds() != null && !request.getActorIds().isEmpty()) {
            List<Actor> actors = actorRepository.findAllById(request.getActorIds());
            Set<MovieActor> movieActors = actors.stream().map(actor -> {
                MovieActor ma = new MovieActor();
                ma.setMovie(movie);
                ma.setActor(actor);
                return ma;
            }).collect(Collectors.toSet());
            
            if (movie.getActors() != null) {
                movie.getActors().clear();
                movie.getActors().addAll(movieActors);
            } else {
                movie.setActors(movieActors);
            }
        }
    }
}
