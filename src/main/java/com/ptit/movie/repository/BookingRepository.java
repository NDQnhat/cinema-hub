package com.ptit.movie.repository;

import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.enums.BookingStatus;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import java.time.LocalDateTime;
import java.util.List;

@Repository
public interface BookingRepository extends JpaRepository<Booking, Long> {
    List<Booking> findByStatusAndExpiresAtBefore(BookingStatus status, LocalDateTime expiresAt);

    List<Booking> findByStatusInAndExpiresAtBefore(List<BookingStatus> statuses, LocalDateTime expiresAt);

    List<Booking> findByStatusAndCreatedAtBefore(BookingStatus status, LocalDateTime createdAt);

    boolean existsByShowtimeId(Long showtimeId);

    // Kiểm tra user đã mua vé cho phim cụ thể — thay thế findAll().stream() N+1
    @org.springframework.data.jpa.repository.Query(
            "SELECT CASE WHEN COUNT(b) > 0 THEN true ELSE false END " +
            "FROM Booking b WHERE b.user.id = :userId " +
            "AND b.showtime.movie.id = :movieId AND b.status = :status")
    boolean existsByUserIdAndShowtimeMovieIdAndStatus(
            @org.springframework.data.repository.query.Param("userId") Long userId,
            @org.springframework.data.repository.query.Param("movieId") Long movieId,
            @org.springframework.data.repository.query.Param("status") BookingStatus status);

    List<Booking> findByUserIdOrderByCreatedAtDesc(Long userId);
}
