package com.ptit.movie.repository;

import com.ptit.movie.entity.UserPromotion;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import java.util.List;

@Repository
public interface UserPromotionRepository extends JpaRepository<UserPromotion, Long> {
    List<UserPromotion> findByUserIdOrderBySavedAtDesc(Long userId);
    boolean existsByUserIdAndPromoCodeIgnoreCase(Long userId, String promoCode);
}
