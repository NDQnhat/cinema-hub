package com.ptit.movie.repository;

import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import jakarta.persistence.LockModeType;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Lock;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.time.LocalDateTime;
import java.util.Collection;
import java.util.List;

@Repository
public interface ShowtimeSeatRepository extends JpaRepository<ShowtimeSeat, Long> {

    @Lock(LockModeType.PESSIMISTIC_WRITE)
    @Query("SELECT s FROM ShowtimeSeat s WHERE s.showtime.id = :showtimeId AND s.seat.id IN :seatIds ORDER BY s.id ASC")
    List<ShowtimeSeat> findWithLockByShowtimeIdAndSeatIdIn(@Param("showtimeId") Long showtimeId, @Param("seatIds") List<Long> seatIds);

    @Lock(LockModeType.PESSIMISTIC_WRITE)
    @Query("SELECT s FROM ShowtimeSeat s WHERE s.id IN :ids ORDER BY s.id ASC")
    List<ShowtimeSeat> findWithLockByIdInOrderByIdAsc(@Param("ids") Collection<Long> ids);

    boolean existsBySeatIdAndStatusIn(Long seatId, Collection<ShowtimeSeatStatus> statuses);

    List<ShowtimeSeat> findByStatusAndHeldUntilBefore(ShowtimeSeatStatus status, LocalDateTime heldUntil);

    @Query("""
            SELECT ss FROM ShowtimeSeat ss
            WHERE ss.showtime.endTime <= :now
            AND ss.status IN :statuses
            """)
    List<ShowtimeSeat> findEndedShowtimeSeatsByStatusIn(
            @Param("now") LocalDateTime now,
            @Param("statuses") Collection<ShowtimeSeatStatus> statuses);

    @Query("""
            SELECT ss FROM ShowtimeSeat ss
            JOIN FETCH ss.seat seat
            LEFT JOIN FETCH seat.seatType
            LEFT JOIN FETCH seat.room
            WHERE ss.showtime.id = :showtimeId
            ORDER BY seat.row ASC, seat.seatNumber ASC
            """)
    List<ShowtimeSeat> findByShowtimeIdWithSeatDetails(@Param("showtimeId") Long showtimeId);

    List<ShowtimeSeat> findByShowtimeId(Long showtimeId);

    List<ShowtimeSeat> findBySeatRoomId(Long roomId);

    List<ShowtimeSeat> findBySeatRoomCinemaId(Long cinemaId);

    void deleteByShowtimeId(Long showtimeId);

    void deleteBySeatRoomId(Long roomId);

    void deleteBySeatRoomCinemaId(Long cinemaId);
}
