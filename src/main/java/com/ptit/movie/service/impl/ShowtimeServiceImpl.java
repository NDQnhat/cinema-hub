package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.ShowtimeCreateRequest;
import com.ptit.movie.dto.request.ShowtimeRequest;
import com.ptit.movie.dto.response.ShowtimeResponse;
import com.ptit.movie.entity.Movie;
import com.ptit.movie.entity.Room;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.enums.MovieStatus;
import com.ptit.movie.entity.enums.ShowtimeStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ConflictException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.MovieRepository;
import com.ptit.movie.repository.RoomRepository;
import com.ptit.movie.repository.ShowtimeRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.repository.SeatRepository;
import com.ptit.movie.service.ShowtimeService;
import com.ptit.movie.service.PriceConfigService;
import com.ptit.movie.entity.Seat;
import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import java.math.BigDecimal;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDate;
import java.time.LocalDateTime;
import java.util.List;

@Service
@RequiredArgsConstructor
public class ShowtimeServiceImpl implements ShowtimeService {

    private final ShowtimeRepository showtimeRepository;
    private final MovieRepository movieRepository;
    private final RoomRepository roomRepository;
    private final BookingRepository bookingRepository;
    private final ShowtimeSeatRepository showtimeSeatRepository;
    private final SeatRepository seatRepository;
    private final PriceConfigService priceConfigService;

    @Override
    @Transactional(readOnly = true)
    public List<Object> getShowtimesByMovieAndDate(Long movieId, LocalDate date) {
        LocalDateTime start = date.atStartOfDay();
        LocalDateTime now = LocalDateTime.now();
        if (date.equals(now.toLocalDate())) {
            start = now;
        } else if (date.isBefore(now.toLocalDate())) {
            return List.of();
        }
        LocalDateTime end = date.plusDays(1).atStartOfDay();
        return showtimeRepository.findByMovieIdAndStartTimeBetweenWithRoomAndCinema(movieId, start, end)
                .stream()
                .filter(s -> resolveShowtimeStatus(s) == ShowtimeStatus.SCHEDULED)
                .map(this::mapToResponse)
                .map(response -> (Object) response)
                .toList();
    }

    @Override
    @Transactional(readOnly = true)
    public List<Object> getShowtimesByCinemaAndDate(Long cinemaId, LocalDate date) {
        LocalDateTime start = date.atStartOfDay();
        LocalDateTime now = LocalDateTime.now();
        if (date.equals(now.toLocalDate())) {
            start = now;
        } else if (date.isBefore(now.toLocalDate())) {
            return List.of();
        }
        LocalDateTime end = date.plusDays(1).atStartOfDay();
        return showtimeRepository.findByRoomCinemaIdAndStartTimeBetweenWithRoomAndCinema(cinemaId, start, end)
                .stream()
                .filter(s -> resolveShowtimeStatus(s) == ShowtimeStatus.SCHEDULED)
                .map(this::mapToResponse)
                .map(response -> (Object) response)
                .toList();
    }

    @Override
    @Transactional(readOnly = true)
    public List<LocalDate> getShowtimeDatesByMovie(Long movieId) {
        LocalDateTime now = LocalDateTime.now();
        return showtimeRepository.findStartTimesByMovieIdAndStartTimeAfterAndStatusNot(
                        movieId, now, ShowtimeStatus.CANCELLED)
                .stream()
                .map(LocalDateTime::toLocalDate)
                .distinct()
                .sorted()
                .toList();
    }

    // Tạo suất chiếu mới — kiểm tra xung đột phòng
    @Override
    @Transactional
    public ShowtimeResponse createShowtime(ShowtimeCreateRequest request) {
        Movie movie = movieRepository.findById(request.movieId())
                .orElseThrow(() -> new ResourceNotFoundException("Movie not found: " + request.movieId()));
        Room room = roomRepository.findWithLockByIdAndIsDeletedFalse(request.roomId())
                .orElseThrow(() -> new ResourceNotFoundException("Room not found: " + request.roomId()));

        if (resolveMovieStatus(movie) != MovieStatus.NOW_SHOWING) {
            throw new BusinessException("Chỉ có thể tạo suất chiếu cho phim đang chiếu");
        }

        LocalDateTime startTime = request.startTime();
        if (startTime == null || startTime.isBefore(LocalDateTime.now())) {
            throw new BusinessException("Không thể tạo suất chiếu trong quá khứ");
        }
        LocalDateTime endTime = calculateEndTime(startTime, movie);
        validateShowtimeWithinMovieDates(startTime, movie);
        validateBasePrice(request.basePrice());

        boolean conflict = showtimeRepository.existsByRoomIdAndStartTimeBetweenOrEndTimeBetween(
                room.getId(), startTime, endTime
        );

        if (conflict) {
            throw new ConflictException("Xung đột lịch chiếu trong cùng phòng");
        }

        Showtime showtime = Showtime.builder()
                .movie(movie)
                .room(room)
                .startTime(startTime)
                .endTime(endTime)
                .basePrice(request.basePrice())
                .status(ShowtimeStatus.SCHEDULED)
                .createdAt(LocalDateTime.now())
                .build();

        Showtime savedShowtime = showtimeRepository.save(showtime);

        List<Seat> seats = seatRepository.findByRoomIdAndIsDeletedFalse(room.getId());
        List<ShowtimeSeat> showtimeSeats = seats.stream()
                .map(seat -> ShowtimeSeat.builder()
                        .showtime(savedShowtime)
                        .seat(seat)
                        .status(ShowtimeSeatStatus.AVAILABLE)
                        .price(priceConfigService.calculateSeatPrice(savedShowtime, seat))
                        .build())
                .toList();
        showtimeSeatRepository.saveAll(showtimeSeats);

        return mapToResponse(savedShowtime);
    }

    @Override
    @Transactional(readOnly = true)
    public List<ShowtimeResponse> getAllShowtimes() {
        return showtimeRepository.findAllWithDetails().stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional(readOnly = true)
    public ShowtimeResponse getShowtimeById(Long id) {
        Showtime showtime = showtimeRepository.findByIdWithDetails(id)
                .orElseThrow(() -> new ResourceNotFoundException("Showtime not found: " + id));
        return mapToResponse(showtime);
    }

    @Override
    @Transactional
    public ShowtimeResponse updateShowtime(Long id, ShowtimeRequest request) {
        Showtime showtime = showtimeRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Showtime not found: " + id));

        boolean hasBookings = bookingRepository.existsByShowtimeId(id);
        Long targetRoomId = request.roomId() != null ? request.roomId() : showtime.getRoom().getId();
        Room targetRoom = roomRepository.findWithLockByIdAndIsDeletedFalse(targetRoomId)
                .orElseThrow(() -> new ResourceNotFoundException("Room not found: " + targetRoomId));

        if (hasBookings) {
            if (request.roomId() != null && !request.roomId().equals(showtime.getRoom().getId())) {
                throw new BusinessException("Cannot change room for a showtime that already has bookings");
            }
            if (request.movieId() != null && !request.movieId().equals(showtime.getMovie().getId())) {
                throw new BusinessException("Cannot change movie for a showtime that already has bookings");
            }
        }

        if (request.movieId() != null) {
            Movie movie = movieRepository.findById(request.movieId())
                    .orElseThrow(() -> new ResourceNotFoundException("Movie not found: " + request.movieId()));
            showtime.setMovie(movie);
        }

        if (request.roomId() != null) {
            showtime.setRoom(targetRoom);
        }

        LocalDateTime startTime = request.startTime() != null ? request.startTime() : showtime.getStartTime();
        LocalDateTime endTime = calculateEndTime(startTime, showtime.getMovie());
        validateShowtimeWithinMovieDates(startTime, showtime.getMovie());

        boolean conflict = showtimeRepository.existsByRoomIdAndTimeRangeAndIdNot(
                showtime.getRoom().getId(), showtime.getId(), startTime, endTime);
        if (conflict) {
            throw new ConflictException("Xung đột lịch chiếu trong cùng phòng");
        }

        showtime.setStartTime(startTime);
        showtime.setEndTime(endTime);

        if (request.basePrice() != null) {
            validateBasePrice(request.basePrice());
            showtime.setBasePrice(request.basePrice());
        }
        if (request.status() != null) {
            showtime.setStatus(request.status());
        }

        Showtime saved = showtimeRepository.save(showtime);
        refreshAvailableSeatPrices(saved);
        return mapToResponse(saved);
    }

    @Override
    @Transactional
    public void deleteShowtime(Long id) {
        Showtime showtime = showtimeRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Showtime not found: " + id));
        if (bookingRepository.existsByShowtimeId(id)) {
            throw new BusinessException("Cannot delete showtime with existing bookings.");
        }
        showtimeSeatRepository.deleteByShowtimeId(id);
        showtimeRepository.delete(showtime);
    }

    private LocalDateTime calculateEndTime(LocalDateTime startTime, Movie movie) {
        if (startTime == null) {
            throw new BusinessException("startTime is required");
        }
        if (movie == null || movie.getDurationMinutes() == null || movie.getDurationMinutes() <= 0) {
            throw new BusinessException("Movie duration must be configured and greater than 0");
        }
        return startTime.plusMinutes(movie.getDurationMinutes());
    }

    private void validateBasePrice(BigDecimal basePrice) {
        if (basePrice == null) {
            throw new BusinessException("basePrice is required");
        }
        if (basePrice.compareTo(BigDecimal.ZERO) < 0) {
            throw new BusinessException("basePrice must be greater than or equal to 0");
        }
    }

    private void validateShowtimeWithinMovieDates(LocalDateTime startTime, Movie movie) {
        if (startTime == null || movie == null) {
            return;
        }

        LocalDate showDate = startTime.toLocalDate();
        if (movie.getReleaseDate() != null && showDate.isBefore(movie.getReleaseDate())) {
            throw new BusinessException("Showtime must not be before movie releaseDate");
        }
        if (movie.getEndDate() != null && showDate.isAfter(movie.getEndDate())) {
            throw new BusinessException("Showtime must not be after movie endDate");
        }
    }

    private void refreshAvailableSeatPrices(Showtime showtime) {
        List<ShowtimeSeat> seats = showtimeSeatRepository.findByShowtimeId(showtime.getId());
        for (ShowtimeSeat seat : seats) {
            if (seat.getStatus() == ShowtimeSeatStatus.AVAILABLE) {
                seat.setPrice(priceConfigService.calculateSeatPrice(showtime, seat.getSeat()));
            }
        }
        showtimeSeatRepository.saveAll(seats);
    }

    private MovieStatus resolveMovieStatus(Movie movie) {
        LocalDate today = LocalDate.now();
        if (movie.getEndDate() != null && today.isAfter(movie.getEndDate())) {
            return MovieStatus.ENDED;
        }
        if (movie.getReleaseDate() != null && today.isBefore(movie.getReleaseDate())) {
            return MovieStatus.COMING_SOON;
        }
        return MovieStatus.NOW_SHOWING;
    }

    private ShowtimeStatus resolveShowtimeStatus(Showtime showtime) {
        if (showtime.getStatus() == ShowtimeStatus.CANCELLED) {
            return ShowtimeStatus.CANCELLED;
        }

        LocalDateTime now = LocalDateTime.now();
        if (showtime.getEndTime() != null && !now.isBefore(showtime.getEndTime())) {
            return ShowtimeStatus.ENDED;
        }
        if (showtime.getStartTime() != null && !now.isBefore(showtime.getStartTime())) {
            return ShowtimeStatus.ONGOING;
        }
        return ShowtimeStatus.SCHEDULED;
    }

    private ShowtimeResponse mapToResponse(Showtime showtime) {
        Room room = showtime.getRoom();
        Movie movie = showtime.getMovie();
        return new ShowtimeResponse(
                showtime.getId(),
                movie != null ? movie.getId() : null,
                room != null ? room.getId() : null,
                room != null ? room.getId() : null,
                room != null ? room.getName() : null,
                room != null && room.getCinema() != null ? room.getCinema().getId() : null,
                room != null && room.getCinema() != null ? room.getCinema().getName() : null,
                room != null && room.getCinema() != null ? room.getCinema().getAddress() : null,
                showtime.getStartTime(),
                showtime.getEndTime(),
                showtime.getBasePrice(),
                resolveShowtimeStatus(showtime),
                showtime.getCreatedAt(),
                movie != null ? movie.getTitle() : null
        );
    }
}
