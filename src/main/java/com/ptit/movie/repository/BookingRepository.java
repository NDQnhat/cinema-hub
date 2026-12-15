package com.ptit.movie.repository;

import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.enums.BookingStatus;
import jakarta.persistence.LockModeType;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Lock;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.time.LocalDateTime;
import java.util.Collection;
import java.util.List;
import java.util.Optional;

@Repository
public interface BookingRepository extends JpaRepository<Booking, Long> {
    @Lock(LockModeType.PESSIMISTIC_WRITE)
    @Query("SELECT b FROM Booking b WHERE b.id = :id")
    Optional<Booking> findByIdWithLock(@Param("id") Long id);

    List<Booking> findByStatusAndExpiresAtBefore(BookingStatus status, LocalDateTime expiresAt);

    List<Booking> findByStatusInAndExpiresAtBefore(List<BookingStatus> statuses, LocalDateTime expiresAt);

    List<Booking> findByStatusAndCreatedAtBefore(BookingStatus status, LocalDateTime createdAt);

    boolean existsByShowtimeId(Long showtimeId);

    @Query(
            "SELECT CASE WHEN COUNT(b) > 0 THEN true ELSE false END " +
            "FROM Booking b WHERE b.user.id = :userId " +
            "AND b.showtime.movie.id = :movieId AND b.status = :status")
    boolean existsByUserIdAndShowtimeMovieIdAndStatus(
            @Param("userId") Long userId,
            @Param("movieId") Long movieId,
            @Param("status") BookingStatus status);

    @Query(
            "SELECT CASE WHEN COUNT(b) > 0 THEN true ELSE false END " +
            "FROM Booking b WHERE b.user.id = :userId " +
            "AND b.showtime.movie.id = :movieId AND b.status IN :statuses")
    boolean existsByUserIdAndShowtimeMovieIdAndStatusIn(
            @Param("userId") Long userId,
            @Param("movieId") Long movieId,
            @Param("statuses") Collection<BookingStatus> statuses);

    List<Booking> findByUserIdOrderByCreatedAtDesc(Long userId);

    @Query("SELECT DISTINCT b FROM Booking b " +
           "LEFT JOIN FETCH b.showtime st " +
           "LEFT JOIN FETCH st.movie m " +
           "LEFT JOIN FETCH st.room r " +
           "LEFT JOIN FETCH r.cinema c " +
           "LEFT JOIN FETCH b.user u " +
           "ORDER BY b.createdAt DESC")
    List<Booking> findAllWithDetails();

    @Query("SELECT DISTINCT b FROM Booking b " +
           "LEFT JOIN FETCH b.showtime st " +
           "LEFT JOIN FETCH st.movie m " +
           "LEFT JOIN FETCH st.room r " +
           "LEFT JOIN FETCH r.cinema c " +
           "LEFT JOIN FETCH b.user u " +
           "WHERE b.user.id = :userId ORDER BY b.createdAt DESC")
    List<Booking> findByUserIdWithDetails(@Param("userId") Long userId);

    @Query("SELECT DISTINCT b FROM Booking b " +
           "LEFT JOIN FETCH b.showtime st " +
           "LEFT JOIN FETCH st.movie m " +
           "LEFT JOIN FETCH st.room r " +
           "LEFT JOIN FETCH r.cinema c " +
           "LEFT JOIN FETCH b.user u " +
           "WHERE b.id = :id")
    Optional<Booking> findByIdWithDetails(@Param("id") Long id);

    @Query("SELECT DISTINCT b FROM Booking b " +
           "JOIN FETCH b.user u " +
           "JOIN FETCH b.showtime st " +
           "LEFT JOIN FETCH st.movie m " +
           "LEFT JOIN FETCH st.room r " +
           "LEFT JOIN FETCH r.cinema c " +
           "WHERE b.status IN :statuses AND st.startTime >= :start AND st.startTime <= :end")
    List<Booking> findPaidBookingsWithShowtimeBetween(
            @Param("start") LocalDateTime start,
            @Param("end") LocalDateTime end,
            @Param("statuses") Collection<BookingStatus> statuses);
}
