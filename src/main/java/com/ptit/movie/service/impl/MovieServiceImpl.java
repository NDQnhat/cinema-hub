package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.MovieCreateRequest;
import com.ptit.movie.dto.request.MovieUpdateRequest;
import com.ptit.movie.dto.response.MovieResponseDTO;
import com.ptit.movie.dto.response.PagedResponse;
import com.ptit.movie.entity.Actor;
import com.ptit.movie.entity.Director;
import com.ptit.movie.entity.Genre;
import com.ptit.movie.entity.Movie;
import com.ptit.movie.entity.MovieActor;
import com.ptit.movie.entity.enums.MovieStatus;
import com.ptit.movie.entity.enums.MovieType;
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
import org.springframework.data.domain.PageImpl;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Pageable;
import org.springframework.data.domain.Sort;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.function.Function;
import java.util.stream.Collectors;
import java.time.LocalDate;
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
    @Cacheable(value = "movies", key = "'movies::status::' + (#status != null ? #status : 'ALL') + '::page::' + (#pageable != null ? #pageable.pageNumber : 0) + '::size::' + (#pageable != null ? #pageable.pageSize : 10) + '::sort::' + (#pageable != null ? #pageable.sort.toString() : 'UNSORTED')")
    public PagedResponse<MovieResponseDTO> getMovies(MovieStatus status, Pageable pageable) {
        Pageable safePageable = pageable != null ? pageable : PageRequest.of(0, 10);
        Page<Movie> moviePage = findMoviePageByStatus(status, safePageable);
        Page<MovieResponseDTO> dtoPage = hydratePage(moviePage).map(movieMapper::toResponseDTO);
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
    @Transactional(readOnly = true)
    public PagedResponse<MovieResponseDTO> getMoviesSortedByDuration(String order, Pageable pageable) {
        Pageable safePageable = pageable != null ? pageable : PageRequest.of(0, 10);
        Sort sort = "desc".equalsIgnoreCase(order)
                ? Sort.by(Sort.Direction.DESC, "durationMinutes")
                : Sort.by(Sort.Direction.ASC, "durationMinutes");
        Pageable sortedPageable = PageRequest.of(safePageable.getPageNumber(), safePageable.getPageSize(), sort);
        Page<Movie> moviePage = movieRepository.findAll(sortedPageable);
        Page<MovieResponseDTO> dtoPage = hydratePage(moviePage).map(movieMapper::toResponseDTO);
        return new PagedResponse<>(dtoPage);
    }

    @Override
    @Transactional(readOnly = true)
    public PagedResponse<MovieResponseDTO> getMoviesByType(MovieType type, Pageable pageable) {
        Pageable safePageable = pageable != null ? pageable : PageRequest.of(0, 10);
        Page<Movie> moviePage = movieRepository.findByType(type, safePageable);
        Page<MovieResponseDTO> dtoPage = hydratePage(moviePage).map(movieMapper::toResponseDTO);
        return new PagedResponse<>(dtoPage);
    }

    @Override
    @Transactional
    @CacheEvict(value = "movies", allEntries = true)
    public MovieResponseDTO createMovie(MovieCreateRequest request) {
        Movie movie = new Movie();
        mapCreateRequestToMovie(request, movie);
        movie = movieRepository.save(movie);
        return movieMapper.toResponseDTO(movie);
    }

    @Override
    @Transactional
    @CacheEvict(value = "movies", allEntries = true)
    public MovieResponseDTO updateMovie(Long id, MovieUpdateRequest request) {
        Movie movie = movieRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Movie not found with id: " + id));
        applyUpdateRequestToMovie(request, movie);
        movie = movieRepository.save(movie);
        return movieMapper.toResponseDTO(movie);
    }

    @Override
    @Transactional
    @CacheEvict(value = "movies", allEntries = true)
    public void deleteMovie(Long id) {
        Movie movie = movieRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Movie not found with id: " + id));

        if (showtimeRepository.existsByMovieIdAndStatusNotAndEndTimeGreaterThanEqual(
                id, ShowtimeStatus.CANCELLED, LocalDateTime.now())) {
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
    public PagedResponse<MovieResponseDTO> searchMovies(String keyword, Integer genreId, MovieType type, String country, Integer year, Pageable pageable) {
        Pageable safePageable = pageable != null ? pageable : PageRequest.of(0, 10);
        Page<Movie> moviePage = movieRepository.findAll(
                MovieSpecification.filterMovies(keyword, genreId, type, country, year),
                safePageable
        );
        Page<MovieResponseDTO> dtoPage = hydratePage(moviePage).map(movieMapper::toResponseDTO);
        return new PagedResponse<>(dtoPage);
    }

    private Page<Movie> findMoviePageByStatus(MovieStatus status, Pageable pageable) {
        if (status == null) {
            return movieRepository.findAll(pageable);
        }

        LocalDate today = LocalDate.now();
        return switch (status) {
            case COMING_SOON -> movieRepository.findComingSoon(today, pageable);
            case NOW_SHOWING -> movieRepository.findNowShowing(today, pageable);
            case ENDED -> movieRepository.findEnded(today, pageable);
        };
    }

    private Page<Movie> hydratePage(Page<Movie> moviePage) {
        if (moviePage.isEmpty()) {
            return moviePage;
        }

        List<Long> ids = moviePage.getContent().stream()
                .map(Movie::getId)
                .toList();
        Map<Long, Movie> hydratedById = movieRepository.findAllWithDetailsByIdIn(ids).stream()
                .collect(Collectors.toMap(Movie::getId, Function.identity(), (first, second) -> first));
        List<Movie> hydratedContent = ids.stream()
                .map(hydratedById::get)
                .filter(java.util.Objects::nonNull)
                .toList();

        return new PageImpl<>(hydratedContent, moviePage.getPageable(), moviePage.getTotalElements());
    }

    private void mapCreateRequestToMovie(MovieCreateRequest request, Movie movie) {
        movie.setTitle(request.getTitle());
        if (movie.getSlug() == null) {
            movie.setSlug(request.getTitle().toLowerCase().replace(" ", "-") + "-" + System.currentTimeMillis());
        }
        movie.setDescription(request.getDescription());
        movie.setDurationMinutes(request.getDurationMinutes() != null ? request.getDurationMinutes() : 90);
        movie.setReleaseDate(request.getReleaseDate());
        movie.setEndDate(request.getEndDate());
        validateScreeningDates(movie.getReleaseDate(), movie.getEndDate());
        movie.setAgeLimit(request.getAgeLimit() != null ? request.getAgeLimit() : 0);
        movie.setPosterUrl(request.getPosterUrl());
        movie.setTrailerUrl(request.getTrailerUrl());
        movie.setStatus(resolveMovieStatus(movie.getReleaseDate(), movie.getEndDate()));
        movie.setType(request.getType());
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
            movie.setGenres(resolveGenres(request.getGenreIds()));
        }

        if (request.getActorIds() != null && !request.getActorIds().isEmpty()) {
            replaceActors(movie, request.getActorIds());
        }
    }

    private void applyUpdateRequestToMovie(MovieUpdateRequest request, Movie movie) {
        if (request.getTitle() != null) {
            movie.setTitle(request.getTitle());
        }
        if (request.getDescription() != null) {
            movie.setDescription(request.getDescription());
        }
        if (request.getDurationMinutes() != null) {
            movie.setDurationMinutes(request.getDurationMinutes());
        }
        if (request.getReleaseDate() != null) {
            movie.setReleaseDate(request.getReleaseDate());
        }
        if (request.getEndDate() != null) {
            movie.setEndDate(request.getEndDate());
        }
        validateScreeningDates(movie.getReleaseDate(), movie.getEndDate());
        if (request.getAgeLimit() != null) {
            movie.setAgeLimit(request.getAgeLimit());
        }
        if (request.getPosterUrl() != null) {
            movie.setPosterUrl(request.getPosterUrl());
        }
        if (request.getTrailerUrl() != null) {
            movie.setTrailerUrl(request.getTrailerUrl());
        }
        movie.setStatus(resolveMovieStatus(movie.getReleaseDate(), movie.getEndDate()));
        if (request.getType() != null) {
            movie.setType(request.getType());
        }
        if (request.getCountry() != null) {
            movie.setCountry(request.getCountry());
        }
        if (request.getDirectorId() != null) {
            Director director = directorRepository.findById(request.getDirectorId())
                    .orElseThrow(() -> new ResourceNotFoundException("Director not found"));
            movie.setDirector(director);
        }
        if (request.getGenreIds() != null) {
            movie.setGenres(resolveGenres(request.getGenreIds()));
        }
        if (request.getActorIds() != null) {
            replaceActors(movie, request.getActorIds());
        }
        movie.setUpdatedAt(LocalDateTime.now());
    }

    private void validateScreeningDates(LocalDate releaseDate, LocalDate endDate) {
        if (releaseDate == null || endDate == null) {
            throw new BusinessException("releaseDate and endDate are required");
        }
        if (endDate.isBefore(releaseDate)) {
            throw new BusinessException("endDate must be on or after releaseDate");
        }
    }

    private MovieStatus resolveMovieStatus(LocalDate releaseDate, LocalDate endDate) {
        LocalDate today = LocalDate.now();
        if (endDate != null && today.isAfter(endDate)) {
            return MovieStatus.ENDED;
        }
        if (releaseDate != null && today.isBefore(releaseDate)) {
            return MovieStatus.COMING_SOON;
        }
        return MovieStatus.NOW_SHOWING;
    }

    private HashSet<Genre> resolveGenres(List<Integer> genreIds) {
        List<Genre> genres = genreRepository.findAllById(genreIds);
        return new HashSet<>(genres);
    }

    private void replaceActors(Movie movie, List<Long> actorIds) {
        List<Actor> actors = actorRepository.findAllById(actorIds);
        Set<MovieActor> movieActors = actors.stream().map(actor -> {
            MovieActor ma = new MovieActor();
            ma.setMovie(movie);
            ma.setActor(actor);
            return ma;
        }).collect(Collectors.toSet());

        movie.getActors().clear();
        movie.getActors().addAll(movieActors);
    }
}
