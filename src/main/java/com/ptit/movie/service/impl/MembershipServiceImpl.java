package com.ptit.movie.service.impl;

import com.ptit.movie.entity.LoyaltyPoint;
import com.ptit.movie.entity.enums.LoyaltyTier;
import com.ptit.movie.repository.LoyaltyPointRepository;
import com.ptit.movie.service.MembershipService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
@RequiredArgsConstructor
public class MembershipServiceImpl implements MembershipService {

    private final LoyaltyPointRepository loyaltyPointRepository;

    // Cộng điểm thành viên sau thanh toán thành công, tự động nâng hạng nếu đủ điều kiện
    @Override
    @Transactional
    public void awardPoints(Long userId, Integer amount) {
        LoyaltyPoint profile = loyaltyPointRepository.findByUserId(userId)
                .orElseThrow(() -> new RuntimeException("Membership not found"));

        profile.setTotalEarned(profile.getTotalEarned() + amount);
        profile.setCurrentPoints(profile.getCurrentPoints() + amount);

        // Rank logic: Bronze 0-999pts, Silver 1000-4999, Gold 5000-9999, Platinum 10000+.
        int total = profile.getTotalEarned();
        if (total >= 10000) {
            profile.setTier(LoyaltyTier.PLATINUM);
        } else if (total >= 5000) {
            profile.setTier(LoyaltyTier.GOLD);
        } else if (total >= 1000) {
            profile.setTier(LoyaltyTier.SILVER);
        } else {
            profile.setTier(LoyaltyTier.BRONZE);
        }

        loyaltyPointRepository.save(profile);
    }
}
