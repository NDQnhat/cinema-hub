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

    List<Showtime> findByStatusInAndEndTimeBefore(Collection<ShowtimeStatus> statuses, LocalDateTime endTime);

    @Query("""
            SELECT s FROM Showtime s
            JOIN FETCH s.room room
            JOIN FETCH s.movie movie
            WHERE room.id = :roomId
            AND s.status IN :statuses
            AND s.startTime >= :now
            ORDER BY s.startTime ASC
            """)
    List<Showtime> findDeleteBlockingShowtimesByRoomId(
            @Param("roomId") Long roomId,
            @Param("statuses") Collection<ShowtimeStatus> statuses,
            @Param("now") LocalDateTime now);

    @Query("""
            SELECT s FROM Showtime s
            JOIN FETCH s.room room
            JOIN FETCH s.movie movie
            WHERE room.cinema.id = :cinemaId
            AND s.status IN :statuses
            AND s.startTime >= :now
            ORDER BY s.startTime ASC
            """)
    List<Showtime> findDeleteBlockingShowtimesByCinemaId(
            @Param("cinemaId") Long cinemaId,
            @Param("statuses") Collection<ShowtimeStatus> statuses,
            @Param("now") LocalDateTime now);

    @Query("""
            SELECT s FROM Showtime s
            JOIN FETCH s.room room
            JOIN FETCH room.cinema
            WHERE s.movie.id = :movieId
            AND s.startTime >= :startTime
            AND s.startTime < :endTime
            ORDER BY s.startTime ASC
            """)
    List<Showtime> findByMovieIdAndStartTimeBetweenWithRoomAndCinema(
            @Param("movieId") Long movieId,
            @Param("startTime") LocalDateTime startTime,
            @Param("endTime") LocalDateTime endTime);

    @Query("""
            SELECT s.startTime FROM Showtime s
            WHERE s.movie.id = :movieId
            AND s.status = :status
            AND s.startTime >= :startTime
            ORDER BY s.startTime ASC
            """)
    List<LocalDateTime> findStartTimesByMovieIdAndStatusAndStartTimeAfter(
            @Param("movieId") Long movieId,
            @Param("status") ShowtimeStatus status,
            @Param("startTime") LocalDateTime startTime);

    @Query("""
            SELECT s FROM Showtime s
            JOIN FETCH s.room room
            JOIN FETCH room.cinema cinema
            WHERE cinema.id = :cinemaId
            AND s.startTime >= :startTime
            AND s.startTime < :endTime
            ORDER BY s.startTime ASC
            """)
    List<Showtime> findByRoomCinemaIdAndStartTimeBetweenWithRoomAndCinema(
            @Param("cinemaId") Long cinemaId,
            @Param("startTime") LocalDateTime startTime,
            @Param("endTime") LocalDateTime endTime);
}
