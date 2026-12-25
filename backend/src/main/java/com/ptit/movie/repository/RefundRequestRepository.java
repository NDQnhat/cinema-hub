package com.ptit.movie.repository;

import com.ptit.movie.entity.RefundRequest;
import com.ptit.movie.entity.enums.RefundRequestStatus;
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
public interface RefundRequestRepository extends JpaRepository<RefundRequest, Long> {

    @Lock(LockModeType.PESSIMISTIC_WRITE)
    @Query("SELECT r FROM RefundRequest r WHERE r.id = :id")
    Optional<RefundRequest> findByIdWithLock(@Param("id") Long id);

    boolean existsByBookingIdAndStatusIn(Long bookingId, Collection<RefundRequestStatus> statuses);

    Optional<RefundRequest> findTopByBookingIdOrderByCreatedAtDesc(Long bookingId);

    @Query("""
            SELECT DISTINCT r FROM RefundRequest r
            LEFT JOIN FETCH r.booking b
            LEFT JOIN FETCH b.showtime st
            LEFT JOIN FETCH st.movie m
            LEFT JOIN FETCH r.user u
            LEFT JOIN FETCH r.reviewedBy rb
            LEFT JOIN FETCH r.payment p
            ORDER BY r.createdAt DESC
            """)
    List<RefundRequest> findAllWithDetails();

    @Query("""
            SELECT DISTINCT r FROM RefundRequest r
            LEFT JOIN FETCH r.booking b
            LEFT JOIN FETCH b.showtime st
            LEFT JOIN FETCH st.movie m
            LEFT JOIN FETCH r.user u
            LEFT JOIN FETCH r.reviewedBy rb
            LEFT JOIN FETCH r.payment p
            WHERE r.status = :status
            ORDER BY r.createdAt DESC
            """)
    List<RefundRequest> findByStatusWithDetails(@Param("status") RefundRequestStatus status);

    @Query("""
            SELECT DISTINCT r FROM RefundRequest r
            LEFT JOIN FETCH r.booking b
            LEFT JOIN FETCH b.showtime st
            LEFT JOIN FETCH st.movie m
            LEFT JOIN FETCH r.user u
            LEFT JOIN FETCH r.reviewedBy rb
            LEFT JOIN FETCH r.payment p
            WHERE r.user.id = :userId
            ORDER BY r.createdAt DESC
            """)
    List<RefundRequest> findByUserIdWithDetails(@Param("userId") Long userId);
}
