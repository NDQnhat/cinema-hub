package com.ptit.movie.repository;

import com.ptit.movie.entity.PointLog;
import com.ptit.movie.entity.enums.PointActionType;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import java.util.List;

@Repository
public interface PointLogRepository extends JpaRepository<PointLog, Long> {
    List<PointLog> findByUserIdOrderByCreatedAtDesc(Long userId, Pageable pageable);

    boolean existsByBookingIdAndActionType(Long bookingId, PointActionType actionType);

    List<PointLog> findByBookingIdAndActionType(Long bookingId, PointActionType actionType);
}
