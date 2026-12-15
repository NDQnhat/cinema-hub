package com.ptit.movie.repository;

import com.ptit.movie.entity.Promotion;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.util.Optional;

@Repository
public interface PromotionRepository extends JpaRepository<Promotion, Long> {
    Optional<Promotion> findByCode(String code);

    Optional<Promotion> findByCodeIgnoreCase(String code);

    boolean existsByCodeIgnoreCase(String code);

    boolean existsByCodeIgnoreCaseAndIdNot(String code, Long id);

    @Modifying(flushAutomatically = true)
    @Query("""
            UPDATE Promotion p
            SET p.usedCount = COALESCE(p.usedCount, 0) + 1,
                p.version = COALESCE(p.version, 0) + 1
            WHERE p.id = :id
              AND (p.usageLimit IS NULL OR COALESCE(p.usedCount, 0) < p.usageLimit)
            """)
    int incrementUsedCount(@Param("id") Long id);

    @Modifying(flushAutomatically = true)
    @Query("""
            UPDATE Promotion p
            SET p.usedCount = GREATEST(COALESCE(p.usedCount, 0) - 1, 0),
                p.version = COALESCE(p.version, 0) + 1
            WHERE p.id = :id
            """)
    int decrementUsedCount(@Param("id") Long id);

    @Query("""
            SELECT p FROM Promotion p
            WHERE p.isActive = true
              AND p.startTime <= :now
              AND p.endTime >= :now
              AND (p.usageLimit IS NULL OR COALESCE(p.usedCount, 0) < p.usageLimit)
            ORDER BY p.endTime ASC, p.id DESC
            """)
    java.util.List<Promotion> findPublicActivePromotions(@Param("now") java.time.LocalDateTime now);

    @Modifying(flushAutomatically = true)
    @Query("""
            UPDATE Promotion p
            SET p.version = COALESCE(p.version, 0),
                p.usedCount = COALESCE(p.usedCount, 0)
            WHERE p.id = :id
              AND (p.version IS NULL OR p.usedCount IS NULL)
            """)
    int initializeCountersIfNull(@Param("id") Long id);
}
