package com.ptit.movie.repository;

import com.ptit.movie.entity.BookingDetail;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.util.List;

@Repository
public interface BookingDetailRepository extends JpaRepository<BookingDetail, Long> {
    List<BookingDetail> findByBookingId(Long bookingId);

    @Query(value = "SELECT m.id, m.title, COUNT(bd.id) AS ticket_count, COALESCE(SUM(bd.ticket_price), 0) AS revenue " +
            "FROM booking_details bd " +
            "JOIN bookings b ON b.id = bd.booking_id " +
            "JOIN showtime_seats ss ON ss.id = bd.showtime_seat_id " +
            "JOIN showtimes s ON s.id = ss.showtime_id " +
            "JOIN movies m ON m.id = s.movie_id " +
            "WHERE b.status IN ('PAID', 'CONFIRMED') " +
            "GROUP BY m.id, m.title " +
            "ORDER BY ticket_count DESC LIMIT :limit", nativeQuery = true)
    List<Object[]> findTopMoviesByTicketCount(@Param("limit") int limit);

    @Query(value = "SELECT m.id, m.title, COUNT(b.id) AS ticket_count, COALESCE(SUM(b.final_amount), 0) AS revenue " +
            "FROM bookings b " +
            "JOIN showtimes s ON s.id = b.showtime_id " +
            "JOIN movies m ON m.id = s.movie_id " +
            "WHERE b.status IN ('PAID', 'CONFIRMED') " +
            "GROUP BY m.id, m.title " +
            "ORDER BY ticket_count DESC LIMIT :limit", nativeQuery = true)
    List<Object[]> findTopMoviesByBookingCount(@Param("limit") int limit);
}
