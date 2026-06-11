package com.ptit.movie.repository;

import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.enums.ShowtimeStatus;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.time.LocalDateTime;
import java.util.Collection;
import java.util.List;

@Repository
public interface ShowtimeRepository extends JpaRepository<Showtime, Long> {
    
    @Query("SELECT CASE WHEN COUNT(s) > 0 THEN true ELSE false END FROM Showtime s WHERE s.room.id = :roomId AND ((s.startTime < :endTime AND s.endTime > :startTime))")
    boolean existsByRoomIdAndStartTimeBetweenOrEndTimeBetween(@Param("roomId") Long roomId, @Param("startTime") LocalDateTime startTime, @Param("endTime") LocalDateTime endTime);

    @Query("SELECT CASE WHEN COUNT(s) > 0 THEN true ELSE false END FROM Showtime s WHERE s.room.id = :roomId AND s.id <> :showtimeId AND (s.startTime < :endTime AND s.endTime > :startTime)")
    boolean existsByRoomIdAndTimeRangeAndIdNot(@Param("roomId") Long roomId, @Param("showtimeId") Long showtimeId, @Param("startTime") LocalDateTime startTime, @Param("endTime") LocalDateTime endTime);

    boolean existsByMovieIdAndStatusIn(Long movieId, Collection<ShowtimeStatus> statuses);

    boolean existsByRoomIdAndStatusIn(Long roomId, Collection<ShowtimeStatus> statuses);

    boolean existsByRoomCinemaIdAndStatusIn(Long cinemaId, Collection<ShowtimeStatus> statuses);

    List<Showtime> findByMovieId(Long movieId);

    List<Showtime> findByRoomId(Long roomId);

    List<Showtime> findByRoomCinemaId(Long cinemaId);

    List<Showtime> findByMovieIdAndStartTimeBetweenOrderByStartTimeAsc(
            Long movieId, LocalDateTime startTime, LocalDateTime endTime);

    List<Showtime> findByRoomCinemaIdAndStartTimeBetweenOrderByStartTimeAsc(
            Long cinemaId, LocalDateTime startTime, LocalDateTime endTime);
}
