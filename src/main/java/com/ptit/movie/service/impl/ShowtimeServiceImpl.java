package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.ShowtimeCreateRequest;
import com.ptit.movie.dto.request.ShowtimeRequest;
import com.ptit.movie.dto.response.ShowtimeResponse;
import com.ptit.movie.entity.Movie;
import com.ptit.movie.entity.Room;
import com.ptit.movie.entity.Showtime;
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
        LocalDateTime end = date.plusDays(1).atStartOfDay();
        return showtimeRepository.findByMovieIdAndStartTimeBetweenWithRoomAndCinema(movieId, start, end)
                .stream()
                .map(this::mapToResponse)
                .map(response -> (Object) response)
                .toList();
    }

    @Override
    @Transactional(readOnly = true)
    public List<Object> getShowtimesByCinemaAndDate(Long cinemaId, LocalDate date) {
        LocalDateTime start = date.atStartOfDay();
        LocalDateTime end = date.plusDays(1).atStartOfDay();
        return showtimeRepository.findByRoomCinemaIdAndStartTimeBetweenWithRoomAndCinema(cinemaId, start, end)
                .stream()
                .map(this::mapToResponse)
                .map(response -> (Object) response)
                .toList();
    }

    // Tạo suất chiếu mới — kiểm tra xung đột phòng
    @Override
    @Transactional
    public ShowtimeResponse createShowtime(ShowtimeCreateRequest request) {
        Movie movie = movieRepository.findById(request.movieId())
                .orElseThrow(() -> new ResourceNotFoundException("Movie not found: " + request.movieId()));
        Room room = roomRepository.findByIdAndIsDeletedFalse(request.roomId())
                .orElseThrow(() -> new ResourceNotFoundException("Room not found: " + request.roomId()));

        LocalDateTime startTime = request.startTime();
        LocalDateTime endTime = startTime.plusMinutes(movie.getDurationMinutes() != null ? movie.getDurationMinutes() : 120).plusMinutes(15);
        if (!endTime.isAfter(startTime)) {
            throw new BusinessException("End time must be after start time");
        }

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
        for (Seat seat : seats) {
            BigDecimal price = priceConfigService.calculateSeatPrice(savedShowtime, seat);
            ShowtimeSeat showtimeSeat = ShowtimeSeat.builder()
                    .showtime(savedShowtime)
                    .seat(seat)
                    .status(ShowtimeSeatStatus.AVAILABLE)
                    .price(price)
                    .build();
            showtimeSeatRepository.save(showtimeSeat);
        }

        return mapToResponse(savedShowtime);
    }

    @Override
    @Transactional(readOnly = true)
    public List<ShowtimeResponse> getAllShowtimes() {
        return showtimeRepository.findAll().stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional(readOnly = true)
    public ShowtimeResponse getShowtimeById(Long id) {
        Showtime showtime = showtimeRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Showtime not found: " + id));
        return mapToResponse(showtime);
    }

    @Override
    @Transactional
    public ShowtimeResponse updateShowtime(Long id, ShowtimeRequest request) {
        Showtime showtime = showtimeRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Showtime not found: " + id));

        if (request.movieId() != null) {
            Movie movie = movieRepository.findById(request.movieId())
                    .orElseThrow(() -> new ResourceNotFoundException("Movie not found: " + request.movieId()));
            showtime.setMovie(movie);
        }

        if (request.roomId() != null) {
            Room room = roomRepository.findByIdAndIsDeletedFalse(request.roomId())
                    .orElseThrow(() -> new ResourceNotFoundException("Room not found: " + request.roomId()));
            showtime.setRoom(room);
        }

        LocalDateTime startTime = request.startTime() != null ? request.startTime() : showtime.getStartTime();
        LocalDateTime endTime = request.endTime();
        if (endTime == null) {
            Integer duration = showtime.getMovie() != null ? showtime.getMovie().getDurationMinutes() : null;
            int runtime = duration != null ? duration : 120;
            endTime = startTime.plusMinutes(runtime).plusMinutes(15);
        }
        if (!endTime.isAfter(startTime)) {
            throw new BusinessException("End time must be after start time");
        }

        boolean conflict = showtimeRepository.existsByRoomIdAndTimeRangeAndIdNot(
                showtime.getRoom().getId(), showtime.getId(), startTime, endTime);
        if (conflict) {
            throw new ConflictException("Xung đột lịch chiếu trong cùng phòng");
        }

        showtime.setStartTime(startTime);
        showtime.setEndTime(endTime);

        if (request.basePrice() != null) {
            showtime.setBasePrice(request.basePrice());
        }
        if (request.status() != null) {
            showtime.setStatus(request.status());
        }

        return mapToResponse(showtimeRepository.save(showtime));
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

    private ShowtimeResponse mapToResponse(Showtime showtime) {
        Room room = showtime.getRoom();
        return new ShowtimeResponse(
                showtime.getId(),
                showtime.getMovie() != null ? showtime.getMovie().getId() : null,
                room != null ? room.getId() : null,
                room != null ? room.getId() : null,
                room != null ? room.getName() : null,
                room != null && room.getCinema() != null ? room.getCinema().getId() : null,
                room != null && room.getCinema() != null ? room.getCinema().getName() : null,
                room != null && room.getCinema() != null ? room.getCinema().getAddress() : null,
                showtime.getStartTime(),
                showtime.getEndTime(),
                showtime.getBasePrice(),
                showtime.getStatus(),
                showtime.getCreatedAt()
        );
    }
}
