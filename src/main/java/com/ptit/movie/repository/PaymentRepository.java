package com.ptit.movie.repository;

import com.ptit.movie.entity.Payment;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.time.LocalDateTime;
import java.util.List;
import java.util.Optional;

@Repository
public interface PaymentRepository extends JpaRepository<Payment, Long> {
    Optional<Payment> findByTransactionCode(String transactionCode);
    List<Payment> findByBookingId(Long bookingId);

    @Query("SELECT p FROM Payment p WHERE p.booking.bookingCode = :bookingCode ORDER BY p.createdAt DESC")
    List<Payment> findByBookingBookingCode(@Param("bookingCode") String bookingCode);

    @Query(value = "SELECT DATE(COALESCE(p.paid_at, p.created_at)) AS `date`, COALESCE(SUM(p.amount), 0) AS revenue " +
            "FROM payments p " +
            "WHERE p.status = :status " +
            "AND COALESCE(p.paid_at, p.created_at) >= :from " +
            "AND COALESCE(p.paid_at, p.created_at) <= :to " +
            "GROUP BY DATE(COALESCE(p.paid_at, p.created_at)) " +
            "ORDER BY DATE(COALESCE(p.paid_at, p.created_at))", nativeQuery = true)
    List<Object[]> findRevenueGroupedByDate(
            @Param("status") String status,
            @Param("from") LocalDateTime from,
            @Param("to") LocalDateTime to);
}
