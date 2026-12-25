package com.ptit.movie.repository;

import com.ptit.movie.entity.BookingDetail;
import com.ptit.movie.entity.enums.BookingStatus;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.util.Collection;
import java.util.List;

@Repository
public interface BookingDetailRepository extends JpaRepository<BookingDetail, Long> {
    List<BookingDetail> findByBookingId(Long bookingId);

    @Query("""
            SELECT bd FROM BookingDetail bd
            JOIN FETCH bd.showtimeSeat ss
            JOIN FETCH ss.seat s
            WHERE bd.booking.id IN :bookingIds
            ORDER BY bd.id ASC
            """)
    List<BookingDetail> findByBookingIdInWithSeatDetails(@Param("bookingIds") Collection<Long> bookingIds);

    @Query("""
            SELECT CASE WHEN COUNT(bd) > 0 THEN true ELSE false END
            FROM BookingDetail bd
            WHERE bd.showtimeSeat.id = :showtimeSeatId
              AND bd.booking.id <> :excludedBookingId
              AND bd.booking.status IN :activeStatuses
            """)
    boolean existsActiveBookingForSeatExcludingBooking(
            @Param("showtimeSeatId") Long showtimeSeatId,
            @Param("excludedBookingId") Long excludedBookingId,
            @Param("activeStatuses") Collection<BookingStatus> activeStatuses);

    @Query(value = "SELECT m.id, m.title, COALESCE(SUM(tc.ticket_count), 0) AS ticket_count, COALESCE(SUM(pt.revenue), 0) AS revenue " +
            "FROM bookings b " +
            "JOIN (SELECT booking_id, SUM(amount) AS revenue FROM payments WHERE status = 'SUCCESS' GROUP BY booking_id) pt ON pt.booking_id = b.id " +
            "LEFT JOIN (SELECT booking_id, COUNT(*) AS ticket_count FROM booking_details GROUP BY booking_id) tc ON tc.booking_id = b.id " +
            "JOIN showtimes s ON s.id = b.showtime_id " +
            "JOIN movies m ON m.id = s.movie_id " +
            "GROUP BY m.id, m.title " +
            "ORDER BY ticket_count DESC, revenue DESC LIMIT :limit", nativeQuery = true)
    List<Object[]> findTopMoviesByTicketCount(@Param("limit") int limit);

    @Query(value = "SELECT m.id, m.title, COUNT(b.id) AS ticket_count, COALESCE(SUM(b.final_amount), 0) AS revenue " +
            "FROM bookings b " +
            "JOIN showtimes s ON s.id = b.showtime_id " +
            "JOIN movies m ON m.id = s.movie_id " +
            "WHERE b.status IN ('PAID', 'CHECKED_IN', 'COMPLETED') " +
            "GROUP BY m.id, m.title " +
            "ORDER BY ticket_count DESC LIMIT :limit", nativeQuery = true)
    List<Object[]> findTopMoviesByBookingCount(@Param("limit") int limit);
}
