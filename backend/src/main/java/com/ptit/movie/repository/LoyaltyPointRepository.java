package com.ptit.movie.repository;

import com.ptit.movie.entity.LoyaltyPoint;
import jakarta.persistence.LockModeType;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Lock;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.util.List;
import java.util.Optional;

@Repository
public interface LoyaltyPointRepository extends JpaRepository<LoyaltyPoint, Long> {
    Optional<LoyaltyPoint> findByUserId(Long userId);

    @Lock(LockModeType.PESSIMISTIC_WRITE)
    @Query("SELECT lp FROM LoyaltyPoint lp WHERE lp.userId = :userId")
    Optional<LoyaltyPoint> findWithLockByUserId(@Param("userId") Long userId);

    @Query("SELECT lp FROM LoyaltyPoint lp JOIN FETCH lp.user ORDER BY lp.totalEarned DESC")
    List<LoyaltyPoint> findAllWithUser();
}
