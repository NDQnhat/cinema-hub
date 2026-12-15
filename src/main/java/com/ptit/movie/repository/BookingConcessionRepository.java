package com.ptit.movie.repository;

import com.ptit.movie.entity.BookingConcession;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.util.Collection;
import java.util.List;

@Repository
public interface BookingConcessionRepository extends JpaRepository<BookingConcession, Long> {
    @Query("SELECT bc FROM BookingConcession bc JOIN FETCH bc.concession WHERE bc.booking.id = :bookingId")
    List<BookingConcession> findByBookingId(@Param("bookingId") Long bookingId);

    @Query("SELECT bc FROM BookingConcession bc JOIN FETCH bc.concession WHERE bc.booking.id IN :bookingIds")
    List<BookingConcession> findByBookingIdInWithConcession(@Param("bookingIds") Collection<Long> bookingIds);

    void deleteByBookingId(Long bookingId);

    boolean existsByConcessionId(Long concessionId);
}
