package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.ShowtimeCreateRequest;
import com.ptit.movie.entity.Movie;
import com.ptit.movie.entity.Room;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.enums.ShowtimeStatus;
import com.ptit.movie.exception.ConflictException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.MovieRepository;
import com.ptit.movie.repository.RoomRepository;
import com.ptit.movie.repository.ShowtimeRepository;
import com.ptit.movie.service.ShowtimeService;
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

    @Override
    public List<Object> getShowtimesByMovieAndDate(Long movieId, LocalDate date) {
        return List.of();
    }

    @Override
    public List<Object> getShowtimesByCinemaAndDate(Long cinemaId, LocalDate date) {
        return List.of();
    }

    // Tạo suất chiếu mới — kiểm tra xung đột phòng
    @Override
    @Transactional
    public Object createShowtime(ShowtimeCreateRequest request) {
        Movie movie = movieRepository.findById(request.movieId())
                .orElseThrow(() -> new ResourceNotFoundException("Movie not found: " + request.movieId()));
        Room room = roomRepository.findById(request.roomId())
                .orElseThrow(() -> new ResourceNotFoundException("Room not found: " + request.roomId()));

        LocalDateTime startTime = request.startTime();
        LocalDateTime endTime = startTime.plusMinutes(movie.getDurationMinutes() != null ? movie.getDurationMinutes() : 120).plusMinutes(15);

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

        return showtimeRepository.save(showtime);
    }
}
