package com.ptit.movie.repository;

import com.ptit.movie.entity.PromotionUsage;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

@Repository
public interface PromotionUsageRepository extends JpaRepository<PromotionUsage, Long> {
    boolean existsByBookingId(Long bookingId);
}
