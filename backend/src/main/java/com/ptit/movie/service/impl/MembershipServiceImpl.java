package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.LoyaltyConfigRequest;
import com.ptit.movie.dto.response.AdminLoyaltyMemberResponse;
import com.ptit.movie.dto.response.LoyaltyConfigResponse;
import com.ptit.movie.dto.response.LoyaltyProfileResponse;
import com.ptit.movie.dto.response.LoyaltyRedeemResponse;
import com.ptit.movie.dto.response.PointLogResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.LoyaltyConfig;
import com.ptit.movie.entity.LoyaltyPoint;
import com.ptit.movie.entity.PointLog;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.LoyaltyTier;
import com.ptit.movie.entity.enums.NotificationType;
import com.ptit.movie.entity.enums.PointActionType;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ConflictException;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingDetailRepository;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.LoyaltyConfigRepository;
import com.ptit.movie.repository.LoyaltyPointRepository;
import com.ptit.movie.repository.PointLogRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.MembershipService;
import com.ptit.movie.service.NotificationService;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.data.domain.PageRequest;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.math.RoundingMode;
import java.time.LocalDateTime;
import java.util.List;
import java.util.Map;

@Service
@RequiredArgsConstructor
@Slf4j
public class MembershipServiceImpl implements MembershipService {

    private static final long CONFIG_SINGLETON_ID = 1L;

    private final LoyaltyPointRepository loyaltyPointRepository;
    private final LoyaltyConfigRepository loyaltyConfigRepository;
    private final PointLogRepository pointLogRepository;
    private final BookingRepository bookingRepository;
    private final BookingDetailRepository bookingDetailRepository;
    private final UserRepository userRepository;

    @Autowired(required = false)
    private NotificationService notificationService;

    @Override
    @Transactional
    public void awardPoints(Long userId, Integer amount) {
        if (amount == null || amount <= 0) {
            return;
        }
        User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("Không tìm thấy người dùng: " + userId));
        LoyaltyPoint profile = getOrCreateProfileWithLock(user);
        LoyaltyConfig cfg = getOrCreateConfigEntity();

        profile.setTotalEarned(safeInt(profile.getTotalEarned()) + amount);
        profile.setCurrentPoints(safeInt(profile.getCurrentPoints()) + amount);
        profile.setTier(calculateTier(profile, cfg));
        profile.setUpdatedAt(LocalDateTime.now());
        loyaltyPointRepository.save(profile);
    }

    @Override
    @Transactional
    public LoyaltyConfigResponse getConfig() {
        return mapConfigToResponse(getOrCreateConfigEntity());
    }

    @Override
    @Transactional
    public LoyaltyConfigResponse updateConfig(LoyaltyConfigRequest request) {
        validateTierOrdering(request);
        LoyaltyConfig cfg = loyaltyConfigRepository.findById(CONFIG_SINGLETON_ID)
                .orElseGet(() -> LoyaltyConfig.builder().id(CONFIG_SINGLETON_ID).build());

        cfg.setVndPerPoint(request.vndPerPoint());
        cfg.setPointRedeemValueVnd(request.pointRedeemValueVnd());
        cfg.setMaxRedeemPercent(request.maxRedeemPercent());
        cfg.setSilverMinPoints(request.silverMinPoints());
        cfg.setSilverMinSpend(request.silverMinSpend());
        cfg.setSilverMinTickets(request.silverMinTickets());
        cfg.setSilverMultiplier(request.silverMultiplier());
        cfg.setGoldMinPoints(request.goldMinPoints());
        cfg.setGoldMinSpend(request.goldMinSpend());
        cfg.setGoldMinTickets(request.goldMinTickets());
        cfg.setGoldMultiplier(request.goldMultiplier());
        cfg.setPlatinumMinPoints(request.platinumMinPoints());
        cfg.setPlatinumMinSpend(request.platinumMinSpend());
        cfg.setPlatinumMinTickets(request.platinumMinTickets());
        cfg.setPlatinumMultiplier(request.platinumMultiplier());
        cfg.setUpdatedAt(LocalDateTime.now());

        return mapConfigToResponse(loyaltyConfigRepository.save(cfg));
    }

    @Override
    @Transactional
    public LoyaltyProfileResponse getMyProfile(Long userId) {
        User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("Không tìm thấy người dùng: " + userId));
        LoyaltyConfig cfg = getOrCreateConfigEntity();
        LoyaltyPoint profile = loyaltyPointRepository.findByUserId(userId)
                .orElseGet(() -> loyaltyPointRepository.save(buildDefaultProfile(user)));
        return buildProfileResponse(profile, cfg);
    }

    @Override
    @Transactional(readOnly = true)
    public List<PointLogResponse> getMyHistory(Long userId, int page, int size) {
        int safePage = Math.max(0, page);
        int safeSize = Math.min(Math.max(1, size), 100);
        return pointLogRepository.findByUserIdOrderByCreatedAtDesc(userId, PageRequest.of(safePage, safeSize))
                .stream()
                .map(this::mapLogToResponse)
                .toList();
    }

    @Override
    @Transactional
    public LoyaltyRedeemResponse redeemPointsForBooking(Long bookingId, Long userId, int pointsToUse) {
        if (pointsToUse <= 0) {
            throw new BusinessException("Số điểm quy đổi phải lớn hơn 0");
        }
        Booking booking = bookingRepository.findByIdWithLock(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Không tìm thấy đơn đặt vé: " + bookingId));

        if (booking.getUser() == null || !booking.getUser().getId().equals(userId)) {
            throw new ForbiddenException("Bạn không có quyền sử dụng điểm cho đơn đặt vé này");
        }
        if (booking.getStatus() != BookingStatus.PENDING && booking.getStatus() != BookingStatus.CONFIRMED) {
            throw new BusinessException("Chỉ có thể đổi điểm trước khi thanh toán");
        }
        if (booking.getExpiresAt() != null && !booking.getExpiresAt().isAfter(LocalDateTime.now())) {
            throw new BusinessException("Đơn đặt vé đã hết hạn");
        }
        if (safeInt(booking.getPointsUsed()) > 0) {
            throw new ConflictException("Đơn đặt vé này đã áp dụng đổi điểm thưởng");
        }

        LoyaltyConfig cfg = getOrCreateConfigEntity();
        LoyaltyPoint profile = getOrCreateProfileWithLock(booking.getUser());

        if (safeInt(profile.getCurrentPoints()) < pointsToUse) {
            throw new BusinessException("Số dư điểm hiện tại không đủ (hiện có " + safeInt(profile.getCurrentPoints()) + " điểm)");
        }

        BigDecimal baseAfterPromo = computeBaseAfterPromo(booking);
        if (baseAfterPromo.compareTo(BigDecimal.ZERO) <= 0) {
            throw new BusinessException("Giá trị đơn hàng sau khuyến mãi đã là 0đ");
        }

        BigDecimal maxDiscountAllowed = baseAfterPromo
                .multiply(BigDecimal.valueOf(cfg.getMaxRedeemPercent()))
                .divide(BigDecimal.valueOf(100), 0, RoundingMode.DOWN);
        int maxRedeemablePoints = maxDiscountAllowed
                .divide(cfg.getPointRedeemValueVnd(), 0, RoundingMode.DOWN)
                .intValue();
        if (maxRedeemablePoints <= 0) {
            throw new BusinessException("Giá trị đơn hàng chưa đủ để đổi điểm thưởng");
        }
        if (pointsToUse > maxRedeemablePoints) {
            throw new BusinessException(
                    "Đơn hàng này cho phép đổi tối đa " + maxRedeemablePoints + " điểm (giảm tối đa "
                            + cfg.getMaxRedeemPercent() + "% đơn hàng)"
            );
        }

        BigDecimal discount = cfg.getPointRedeemValueVnd().multiply(BigDecimal.valueOf(pointsToUse));
        if (discount.compareTo(baseAfterPromo) > 0) {
            discount = baseAfterPromo;
        }
        BigDecimal nextFinalAmount = baseAfterPromo.subtract(discount).max(BigDecimal.ZERO);

        profile.setCurrentPoints(safeInt(profile.getCurrentPoints()) - pointsToUse);
        profile.setUpdatedAt(LocalDateTime.now());
        loyaltyPointRepository.save(profile);

        booking.setPointsUsed(pointsToUse);
        booking.setPointsDiscount(discount);
        booking.setFinalAmount(nextFinalAmount);
        bookingRepository.save(booking);

        pointLogRepository.save(PointLog.builder()
                .user(booking.getUser())
                .booking(booking)
                .changeAmount(-pointsToUse)
                .actionType(PointActionType.SPEND)
                .reason("Đổi điểm giảm giá đơn #" + booking.getBookingCode())
                .createdAt(LocalDateTime.now())
                .build());

        return new LoyaltyRedeemResponse(
                booking.getId(),
                pointsToUse,
                discount,
                nextFinalAmount,
                profile.getCurrentPoints()
        );
    }

    @Override
    @Transactional
    public void earnPointsForBooking(Booking booking) {
        if (booking == null || booking.getId() == null || booking.getUser() == null) {
            return;
        }
        if (pointLogRepository.existsByBookingIdAndActionType(booking.getId(), PointActionType.EARN)) {
            return;
        }

        LoyaltyConfig cfg = getOrCreateConfigEntity();
        LoyaltyPoint profile = getOrCreateProfileWithLock(booking.getUser());
        LoyaltyTier previousTier = profile.getTier() != null ? profile.getTier() : LoyaltyTier.BRONZE;

        BigDecimal paidAmount = booking.getFinalAmount() != null ? booking.getFinalAmount() : BigDecimal.ZERO;
        BigDecimal multiplier = multiplierForTier(previousTier, cfg);
        int earned = 0;
        if (paidAmount.compareTo(BigDecimal.ZERO) > 0 && cfg.getVndPerPoint().compareTo(BigDecimal.ZERO) > 0) {
            earned = paidAmount
                    .divide(cfg.getVndPerPoint(), 4, RoundingMode.DOWN)
                    .multiply(multiplier)
                    .setScale(0, RoundingMode.FLOOR)
                    .intValue();
        }

        int ticketCount = bookingDetailRepository.findByBookingId(booking.getId()).size();
        profile.setCurrentPoints(safeInt(profile.getCurrentPoints()) + earned);
        profile.setTotalEarned(safeInt(profile.getTotalEarned()) + earned);
        profile.setTotalSpend(safeDecimal(profile.getTotalSpend()).add(paidAmount));
        profile.setTotalTickets(safeInt(profile.getTotalTickets()) + ticketCount);

        LoyaltyTier updatedTier = calculateTier(profile, cfg);
        profile.setTier(updatedTier);
        profile.setUpdatedAt(LocalDateTime.now());
        loyaltyPointRepository.save(profile);

        pointLogRepository.save(PointLog.builder()
                .user(booking.getUser())
                .booking(booking)
                .changeAmount(earned)
                .actionType(PointActionType.EARN)
                .reason("Tích điểm từ đơn đặt vé #" + booking.getBookingCode())
                .createdAt(LocalDateTime.now())
                .build());

        if (notificationService != null && updatedTier.ordinal() > previousTier.ordinal()) {
            notificationService.createNotificationSafe(
                    booking.getUser().getId(),
                    "Chúc mừng nâng hạng thành viên " + updatedTier.name() + "!",
                    "Bạn vừa đạt hạng " + updatedTier.name() + " tại Cinema Hub với hệ số tích điểm x"
                            + multiplierForTier(updatedTier, cfg) + ".",
                    NotificationType.PROMOTION,
                    Map.of("kind", "TIER_UPGRADE", "tier", updatedTier.name())
            );
        }
    }

    @Override
    @Transactional
    public void reversePointsForBooking(Booking booking) {
        if (booking == null || booking.getId() == null || booking.getUser() == null) {
            return;
        }
        if (pointLogRepository.existsByBookingIdAndActionType(booking.getId(), PointActionType.REFUND)) {
            return;
        }

        LoyaltyConfig cfg = getOrCreateConfigEntity();
        LoyaltyPoint profile = getOrCreateProfileWithLock(booking.getUser());

        int earnedToReverse = pointLogRepository
                .findByBookingIdAndActionType(booking.getId(), PointActionType.EARN)
                .stream()
                .mapToInt(pl -> safeInt(pl.getChangeAmount()))
                .sum();
        int spentToRestore = safeInt(booking.getPointsUsed());

        int nextCurrent = Math.max(0, safeInt(profile.getCurrentPoints()) - earnedToReverse + spentToRestore);
        int nextEarned = Math.max(0, safeInt(profile.getTotalEarned()) - earnedToReverse);

        BigDecimal paidAmount = booking.getFinalAmount() != null ? booking.getFinalAmount() : BigDecimal.ZERO;
        int ticketCount = bookingDetailRepository.findByBookingId(booking.getId()).size();

        profile.setCurrentPoints(nextCurrent);
        profile.setTotalEarned(nextEarned);
        profile.setTotalSpend(safeDecimal(profile.getTotalSpend()).subtract(paidAmount).max(BigDecimal.ZERO));
        profile.setTotalTickets(Math.max(0, safeInt(profile.getTotalTickets()) - ticketCount));
        profile.setTier(calculateTier(profile, cfg));
        profile.setUpdatedAt(LocalDateTime.now());
        loyaltyPointRepository.save(profile);

        int netDelta = spentToRestore - earnedToReverse;
        if (netDelta != 0 || earnedToReverse > 0 || spentToRestore > 0) {
            pointLogRepository.save(PointLog.builder()
                    .user(booking.getUser())
                    .booking(booking)
                    .changeAmount(netDelta)
                    .actionType(PointActionType.REFUND)
                    .reason("Hoàn / thu hồi điểm do hoàn tiền đơn #" + booking.getBookingCode())
                    .createdAt(LocalDateTime.now())
                    .build());
        }

        if (spentToRestore > 0) {
            booking.setPointsUsed(0);
            booking.setPointsDiscount(BigDecimal.ZERO);
            bookingRepository.save(booking);
        }
    }

    @Override
    @Transactional
    public void refundSpentPointsForUnpaidBooking(Long bookingId) {
        if (bookingId == null) {
            return;
        }
        Booking booking = bookingRepository.findByIdWithLock(bookingId).orElse(null);
        if (booking == null || booking.getUser() == null) {
            return;
        }
        int spent = safeInt(booking.getPointsUsed());
        if (spent <= 0) {
            return;
        }

        LoyaltyPoint profile = getOrCreateProfileWithLock(booking.getUser());
        profile.setCurrentPoints(safeInt(profile.getCurrentPoints()) + spent);
        profile.setUpdatedAt(LocalDateTime.now());
        loyaltyPointRepository.save(profile);

        pointLogRepository.save(PointLog.builder()
                .user(booking.getUser())
                .booking(booking)
                .changeAmount(spent)
                .actionType(PointActionType.REFUND)
                .reason("Hoàn lại điểm đã dùng cho đơn hủy/hết hạn #" + booking.getBookingCode())
                .createdAt(LocalDateTime.now())
                .build());

        booking.setPointsUsed(0);
        booking.setPointsDiscount(BigDecimal.ZERO);
        bookingRepository.save(booking);
    }

    @Override
    @Transactional(readOnly = true)
    public List<AdminLoyaltyMemberResponse> getAllMembersAdmin() {
        return loyaltyPointRepository.findAllWithUser().stream()
                .map(lp -> new AdminLoyaltyMemberResponse(
                        lp.getUserId(),
                        lp.getUser() != null ? lp.getUser().getFullName() : null,
                        lp.getUser() != null ? lp.getUser().getEmail() : null,
                        safeInt(lp.getCurrentPoints()),
                        safeInt(lp.getTotalEarned()),
                        safeDecimal(lp.getTotalSpend()),
                        safeInt(lp.getTotalTickets()),
                        lp.getTier() != null ? lp.getTier() : LoyaltyTier.BRONZE,
                        lp.getUpdatedAt()
                ))
                .toList();
    }

    @Override
    @Transactional
    public AdminLoyaltyMemberResponse adminAdjustPoints(Long userId, int delta, String reason) {
        if (delta == 0) {
            throw new BusinessException("Số điểm điều chỉnh phải khác 0");
        }
        User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("Không tìm thấy người dùng: " + userId));
        LoyaltyConfig cfg = getOrCreateConfigEntity();
        LoyaltyPoint profile = getOrCreateProfileWithLock(user);

        int nextCurrent = safeInt(profile.getCurrentPoints()) + delta;
        if (nextCurrent < 0) {
            throw new BusinessException("Số điểm sau điều chỉnh không thể âm (hiện có " + safeInt(profile.getCurrentPoints()) + ")");
        }

        profile.setCurrentPoints(nextCurrent);
        if (delta > 0) {
            profile.setTotalEarned(safeInt(profile.getTotalEarned()) + delta);
        }
        profile.setTier(calculateTier(profile, cfg));
        profile.setUpdatedAt(LocalDateTime.now());
        loyaltyPointRepository.save(profile);

        pointLogRepository.save(PointLog.builder()
                .user(user)
                .changeAmount(delta)
                .actionType(delta > 0 ? PointActionType.EARN : PointActionType.SPEND)
                .reason("[Admin] " + (reason != null ? reason.trim() : "Điều chỉnh điểm"))
                .createdAt(LocalDateTime.now())
                .build());

        return new AdminLoyaltyMemberResponse(
                user.getId(),
                user.getFullName(),
                user.getEmail(),
                safeInt(profile.getCurrentPoints()),
                safeInt(profile.getTotalEarned()),
                safeDecimal(profile.getTotalSpend()),
                safeInt(profile.getTotalTickets()),
                profile.getTier(),
                profile.getUpdatedAt()
        );
    }

    private LoyaltyConfig getOrCreateConfigEntity() {
        return loyaltyConfigRepository.findById(CONFIG_SINGLETON_ID)
                .orElseGet(() -> loyaltyConfigRepository.save(
                        LoyaltyConfig.builder()
                                .id(CONFIG_SINGLETON_ID)
                                .updatedAt(LocalDateTime.now())
                                .build()
                ));
    }

    private LoyaltyPoint getOrCreateProfileWithLock(User user) {
        return loyaltyPointRepository.findWithLockByUserId(user.getId())
                .orElseGet(() -> loyaltyPointRepository.save(buildDefaultProfile(user)));
    }

    private LoyaltyPoint buildDefaultProfile(User user) {
        return LoyaltyPoint.builder()
                .userId(user.getId())
                .user(user)
                .currentPoints(0)
                .totalEarned(0)
                .totalSpend(BigDecimal.ZERO)
                .totalTickets(0)
                .tier(LoyaltyTier.BRONZE)
                .updatedAt(LocalDateTime.now())
                .build();
    }

    private LoyaltyTier calculateTier(LoyaltyPoint profile, LoyaltyConfig cfg) {
        int earned = safeInt(profile.getTotalEarned());
        BigDecimal spend = safeDecimal(profile.getTotalSpend());
        int tickets = safeInt(profile.getTotalTickets());

        if (earned >= cfg.getPlatinumMinPoints()
                || spend.compareTo(cfg.getPlatinumMinSpend()) >= 0
                || tickets >= cfg.getPlatinumMinTickets()) {
            return LoyaltyTier.PLATINUM;
        }
        if (earned >= cfg.getGoldMinPoints()
                || spend.compareTo(cfg.getGoldMinSpend()) >= 0
                || tickets >= cfg.getGoldMinTickets()) {
            return LoyaltyTier.GOLD;
        }
        if (earned >= cfg.getSilverMinPoints()
                || spend.compareTo(cfg.getSilverMinSpend()) >= 0
                || tickets >= cfg.getSilverMinTickets()) {
            return LoyaltyTier.SILVER;
        }
        return LoyaltyTier.BRONZE;
    }

    private BigDecimal multiplierForTier(LoyaltyTier tier, LoyaltyConfig cfg) {
        if (tier == null) return BigDecimal.ONE;
        return switch (tier) {
            case PLATINUM -> cfg.getPlatinumMultiplier();
            case GOLD -> cfg.getGoldMultiplier();
            case SILVER -> cfg.getSilverMultiplier();
            case BRONZE -> BigDecimal.ONE;
        };
    }

    private LoyaltyProfileResponse buildProfileResponse(LoyaltyPoint profile, LoyaltyConfig cfg) {
        LoyaltyTier currentTier = profile.getTier() != null ? profile.getTier() : calculateTier(profile, cfg);
        int earned = safeInt(profile.getTotalEarned());
        BigDecimal spend = safeDecimal(profile.getTotalSpend());
        int tickets = safeInt(profile.getTotalTickets());

        LoyaltyTier nextTier = null;
        int ptsRemaining = 0;
        BigDecimal spendRemaining = BigDecimal.ZERO;
        int ticketsRemaining = 0;
        int progressPct = 100;

        if (currentTier == LoyaltyTier.BRONZE) {
            nextTier = LoyaltyTier.SILVER;
            ptsRemaining = Math.max(0, cfg.getSilverMinPoints() - earned);
            spendRemaining = cfg.getSilverMinSpend().subtract(spend).max(BigDecimal.ZERO);
            ticketsRemaining = Math.max(0, cfg.getSilverMinTickets() - tickets);
            progressPct = computeBestProgress(earned, cfg.getSilverMinPoints(), spend, cfg.getSilverMinSpend(), tickets, cfg.getSilverMinTickets());
        } else if (currentTier == LoyaltyTier.SILVER) {
            nextTier = LoyaltyTier.GOLD;
            ptsRemaining = Math.max(0, cfg.getGoldMinPoints() - earned);
            spendRemaining = cfg.getGoldMinSpend().subtract(spend).max(BigDecimal.ZERO);
            ticketsRemaining = Math.max(0, cfg.getGoldMinTickets() - tickets);
            progressPct = computeBestProgress(earned, cfg.getGoldMinPoints(), spend, cfg.getGoldMinSpend(), tickets, cfg.getGoldMinTickets());
        } else if (currentTier == LoyaltyTier.GOLD) {
            nextTier = LoyaltyTier.PLATINUM;
            ptsRemaining = Math.max(0, cfg.getPlatinumMinPoints() - earned);
            spendRemaining = cfg.getPlatinumMinSpend().subtract(spend).max(BigDecimal.ZERO);
            ticketsRemaining = Math.max(0, cfg.getPlatinumMinTickets() - tickets);
            progressPct = computeBestProgress(earned, cfg.getPlatinumMinPoints(), spend, cfg.getPlatinumMinSpend(), tickets, cfg.getPlatinumMinTickets());
        }

        return new LoyaltyProfileResponse(
                profile.getUserId(),
                safeInt(profile.getCurrentPoints()),
                earned,
                spend,
                tickets,
                currentTier,
                multiplierForTier(currentTier, cfg),
                nextTier,
                progressPct,
                ptsRemaining,
                spendRemaining,
                ticketsRemaining,
                profile.getUpdatedAt(),
                mapConfigToResponse(cfg)
        );
    }

    private int computeBestProgress(
            int pts, int targetPts,
            BigDecimal spend, BigDecimal targetSpend,
            int tickets, int targetTickets) {
        double p1 = targetPts > 0 ? Math.min(1.0, (double) pts / targetPts) : 0.0;
        double p2 = targetSpend.compareTo(BigDecimal.ZERO) > 0
                ? Math.min(1.0, spend.doubleValue() / targetSpend.doubleValue())
                : 0.0;
        double p3 = targetTickets > 0 ? Math.min(1.0, (double) tickets / targetTickets) : 0.0;
        return (int) Math.round(Math.max(p1, Math.max(p2, p3)) * 100.0);
    }

    private void validateTierOrdering(LoyaltyConfigRequest r) {
        if (r.goldMinPoints() <= r.silverMinPoints() || r.platinumMinPoints() <= r.goldMinPoints()) {
            throw new BusinessException("Mốc điểm nâng hạng phải tăng dần: Silver < Gold < Platinum");
        }
        if (r.goldMinSpend().compareTo(r.silverMinSpend()) <= 0 || r.platinumMinSpend().compareTo(r.goldMinSpend()) <= 0) {
            throw new BusinessException("Mốc chi tiêu nâng hạng phải tăng dần: Silver < Gold < Platinum");
        }
        if (r.goldMinTickets() <= r.silverMinTickets() || r.platinumMinTickets() <= r.goldMinTickets()) {
            throw new BusinessException("Mốc số vé nâng hạng phải tăng dần: Silver < Gold < Platinum");
        }
    }

    private BigDecimal computeBaseAfterPromo(Booking b) {
        BigDecimal ticket = safeDecimal(b.getSubtotalTicket());
        BigDecimal food = safeDecimal(b.getSubtotalFood());
        BigDecimal promoDiscount = safeDecimal(b.getDiscountAmount());
        return ticket.add(food).subtract(promoDiscount).max(BigDecimal.ZERO);
    }

    private LoyaltyConfigResponse mapConfigToResponse(LoyaltyConfig cfg) {
        return new LoyaltyConfigResponse(
                cfg.getId(),
                cfg.getVndPerPoint(),
                cfg.getPointRedeemValueVnd(),
                cfg.getMaxRedeemPercent(),
                cfg.getSilverMinPoints(),
                cfg.getSilverMinSpend(),
                cfg.getSilverMinTickets(),
                cfg.getSilverMultiplier(),
                cfg.getGoldMinPoints(),
                cfg.getGoldMinSpend(),
                cfg.getGoldMinTickets(),
                cfg.getGoldMultiplier(),
                cfg.getPlatinumMinPoints(),
                cfg.getPlatinumMinSpend(),
                cfg.getPlatinumMinTickets(),
                cfg.getPlatinumMultiplier(),
                cfg.getUpdatedAt()
        );
    }

    private PointLogResponse mapLogToResponse(PointLog logEntry) {
        return new PointLogResponse(
                logEntry.getId(),
                logEntry.getBooking() != null ? logEntry.getBooking().getId() : null,
                logEntry.getBooking() != null ? logEntry.getBooking().getBookingCode() : null,
                logEntry.getChangeAmount(),
                logEntry.getActionType(),
                logEntry.getReason(),
                logEntry.getCreatedAt()
        );
    }

    private int safeInt(Integer v) {
        return v != null ? v : 0;
    }

    private BigDecimal safeDecimal(BigDecimal v) {
        return v != null ? v : BigDecimal.ZERO;
    }
}
