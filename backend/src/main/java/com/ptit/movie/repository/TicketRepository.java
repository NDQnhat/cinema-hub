package com.ptit.movie.repository;

import com.ptit.movie.entity.Ticket;
import com.ptit.movie.entity.enums.TicketStatus;
import jakarta.persistence.LockModeType;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Lock;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.util.Collection;
import java.util.List;
import java.util.Optional;

@Repository
public interface TicketRepository extends JpaRepository<Ticket, Long> {
    Optional<Ticket> findByQrToken(String qrToken);
    Optional<Ticket> findByTicketCode(String ticketCode);
    Optional<Ticket> findByTicketCodeAndQrToken(String ticketCode, String qrToken);
    Optional<Ticket> findByQrUrl(String qrUrl);

    @Lock(LockModeType.PESSIMISTIC_WRITE)
    @Query("SELECT t FROM Ticket t WHERE t.id = :id")
    Optional<Ticket> findWithLockById(@Param("id") Long id);
    boolean existsByBookingDetailId(Long bookingDetailId);
    List<Ticket> findByBookingDetailBookingId(Long bookingId);

    @Query("""
            SELECT t FROM Ticket t
            JOIN FETCH t.bookingDetail bd
            JOIN FETCH bd.showtimeSeat ss
            JOIN FETCH ss.showtime st
            JOIN FETCH st.room room
            JOIN FETCH st.movie movie
            WHERE room.id = :roomId
            AND t.status IN :statuses
            ORDER BY st.startTime ASC, t.id ASC
            """)
    List<Ticket> findDeleteBlockingTicketsByRoomId(
            @Param("roomId") Long roomId,
            @Param("statuses") Collection<TicketStatus> statuses);

    @Query("""
            SELECT t FROM Ticket t
            JOIN FETCH t.bookingDetail bd
            JOIN FETCH bd.showtimeSeat ss
            JOIN FETCH ss.showtime st
            JOIN FETCH st.room room
            JOIN FETCH st.movie movie
            WHERE room.cinema.id = :cinemaId
            AND t.status IN :statuses
            ORDER BY st.startTime ASC, t.id ASC
            """)
    List<Ticket> findDeleteBlockingTicketsByCinemaId(
            @Param("cinemaId") Long cinemaId,
            @Param("statuses") Collection<TicketStatus> statuses);

    // Batch query: lấy tất cả vé cho nhiều booking trong một query duy nhất — tránh N+1
    @Query("SELECT t FROM Ticket t WHERE t.bookingDetail.booking.id IN :bookingIds")
    List<Ticket> findByBookingDetailBookingIdIn(@Param("bookingIds") Collection<Long> bookingIds);
}
