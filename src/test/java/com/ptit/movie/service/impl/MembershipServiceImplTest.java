package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.LoyaltyConfigRequest;
import com.ptit.movie.dto.response.LoyaltyProfileResponse;
import com.ptit.movie.dto.response.LoyaltyRedeemResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.BookingDetail;
import com.ptit.movie.entity.LoyaltyConfig;
import com.ptit.movie.entity.LoyaltyPoint;
import com.ptit.movie.entity.PointLog;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.LoyaltyTier;
import com.ptit.movie.entity.enums.NotificationType;
import com.ptit.movie.entity.enums.PointActionType;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.repository.BookingDetailRepository;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.LoyaltyConfigRepository;
import com.ptit.movie.repository.LoyaltyPointRepository;
import com.ptit.movie.repository.PointLogRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.NotificationService;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.test.util.ReflectionTestUtils;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.List;
import java.util.Optional;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.*;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class MembershipServiceImplTest {

    @Mock
    private LoyaltyPointRepository loyaltyPointRepository;
    @Mock
    private LoyaltyConfigRepository loyaltyConfigRepository;
    @Mock
    private PointLogRepository pointLogRepository;
    @Mock
    private BookingRepository bookingRepository;
    @Mock
    private BookingDetailRepository bookingDetailRepository;
    @Mock
    private UserRepository userRepository;
    @Mock
    private NotificationService notificationService;

    @InjectMocks
    private MembershipServiceImpl membershipService;

    private LoyaltyConfig defaultCfg;
    private User user;

    @BeforeEach
    void setUp() {
        ReflectionTestUtils.setField(membershipService, "notificationService", notificationService);
        defaultCfg = LoyaltyConfig.builder()
                .id(1L)
                .vndPerPoint(new BigDecimal("10000"))
                .pointRedeemValueVnd(new BigDecimal("1000"))
                .maxRedeemPercent(50)
                .silverMinPoints(500).silverMinSpend(new BigDecimal("2000000")).silverMinTickets(5).silverMultiplier(new BigDecimal("1.10"))
                .goldMinPoints(2000).goldMinSpend(new BigDecimal("5000000")).goldMinTickets(15).goldMultiplier(new BigDecimal("1.25"))
                .platinumMinPoints(5000).platinumMinSpend(new BigDecimal("10000000")).platinumMinTickets(30).platinumMultiplier(new BigDecimal("1.50"))
                .build();
        user = User.builder().id(10L).fullName("Khách Thân Thiết").email("vip@test.com").build();
    }

    @Test
    void earnPointsForBooking_isIdempotentAndUpgradesTierByTicketsAndSpend() {
        Booking booking = Booking.builder()
                .id(77L)
                .bookingCode("BK77")
                .user(user)
                .finalAmount(new BigDecimal("250000"))
                .status(BookingStatus.PAID)
                .build();

        LoyaltyPoint profile = LoyaltyPoint.builder()
                .userId(10L).user(user)
                .currentPoints(40).totalEarned(40)
                .totalSpend(new BigDecimal("1800000"))
                .totalTickets(3)
                .tier(LoyaltyTier.BRONZE)
                .build();

        when(pointLogRepository.existsByBookingIdAndActionType(77L, PointActionType.EARN))
                .thenReturn(false)
                .thenReturn(true);
        when(loyaltyConfigRepository.findById(1L)).thenReturn(Optional.of(defaultCfg));
        when(loyaltyPointRepository.findWithLockByUserId(10L)).thenReturn(Optional.of(profile));
        when(bookingDetailRepository.findByBookingId(77L))
                .thenReturn(List.of(new BookingDetail(), new BookingDetail()));
        when(loyaltyPointRepository.save(any())).thenAnswer(inv -> inv.getArgument(0));

        membershipService.earnPointsForBooking(booking);

        // 250,000 / 10,000 * 1.0 = 25 points; totalSpend = 2,050,000 >= silverMinSpend -> SILVER!
        assertEquals(65, profile.getCurrentPoints());
        assertEquals(65, profile.getTotalEarned());
        assertEquals(5, profile.getTotalTickets());
        assertEquals(LoyaltyTier.SILVER, profile.getTier());
        verify(pointLogRepository).save(argThat(l -> l.getActionType() == PointActionType.EARN && l.getChangeAmount() == 25));
        verify(notificationService).createNotificationSafe(eq(10L), contains("SILVER"), anyString(), eq(NotificationType.PROMOTION), anyMap());

        // Second call must be idempotent no-op
        membershipService.earnPointsForBooking(booking);
        verify(loyaltyPointRepository, times(1)).save(any());
    }

    @Test
    void redeemPointsForBooking_enforcesMaxPercentCapIdorAndRestoresOnCancel() {
        Booking booking = Booking.builder()
                .id(88L).bookingCode("BK88").user(user)
                .subtotalTicket(new BigDecimal("200000")).subtotalFood(BigDecimal.ZERO)
                .discountAmount(BigDecimal.ZERO).finalAmount(new BigDecimal("200000"))
                .pointsUsed(0).pointsDiscount(BigDecimal.ZERO)
                .status(BookingStatus.PENDING).expiresAt(LocalDateTime.now().plusMinutes(10))
                .build();

        LoyaltyPoint profile = LoyaltyPoint.builder()
                .userId(10L).user(user).currentPoints(300).totalEarned(300)
                .totalSpend(BigDecimal.ZERO).totalTickets(0).tier(LoyaltyTier.BRONZE).build();

        when(bookingRepository.findByIdWithLock(88L)).thenReturn(Optional.of(booking));
        when(loyaltyConfigRepository.findById(1L)).thenReturn(Optional.of(defaultCfg));
        when(loyaltyPointRepository.findWithLockByUserId(10L)).thenReturn(Optional.of(profile));

        // IDOR rejection
        assertThrows(ForbiddenException.class, () -> membershipService.redeemPointsForBooking(88L, 99L, 50));

        // Max 50% of 200,000 = 100,000đ -> max 100 points. Asking 120 must fail cleanly!
        assertThrows(BusinessException.class, () -> membershipService.redeemPointsForBooking(88L, 10L, 120));

        // Redeem 80 points = 80,000đ discount -> final 120,000đ, remaining 220
        LoyaltyRedeemResponse resp = membershipService.redeemPointsForBooking(88L, 10L, 80);
        assertEquals(80, resp.pointsUsed());
        assertEquals(new BigDecimal("80000"), resp.pointsDiscount());
        assertEquals(new BigDecimal("120000"), resp.finalAmount());
        assertEquals(220, resp.remainingPoints());

        // Cancel booking -> points restored to 300
        membershipService.refundSpentPointsForUnpaidBooking(88L);
        assertEquals(300, profile.getCurrentPoints());
        assertEquals(0, booking.getPointsUsed());
    }

    @Test
    void reversePointsForBooking_deductsEarnedAndRestoresSpentOnRefund() {
        Booking booking = Booking.builder()
                .id(99L).bookingCode("BK99").user(user)
                .finalAmount(new BigDecimal("100000")).pointsUsed(20).pointsDiscount(new BigDecimal("20000"))
                .status(BookingStatus.REFUNDED).build();

        LoyaltyPoint profile = LoyaltyPoint.builder()
                .userId(10L).user(user).currentPoints(10).totalEarned(510)
                .totalSpend(new BigDecimal("2100000")).totalTickets(6).tier(LoyaltyTier.SILVER).build();

        when(pointLogRepository.existsByBookingIdAndActionType(99L, PointActionType.REFUND)).thenReturn(false);
        when(loyaltyConfigRepository.findById(1L)).thenReturn(Optional.of(defaultCfg));
        when(loyaltyPointRepository.findWithLockByUserId(10L)).thenReturn(Optional.of(profile));
        when(pointLogRepository.findByBookingIdAndActionType(99L, PointActionType.EARN))
                .thenReturn(List.of(PointLog.builder().changeAmount(10).build()));
        when(bookingDetailRepository.findByBookingId(99L)).thenReturn(List.of(new BookingDetail()));

        membershipService.reversePointsForBooking(booking);

        // current = 10 - 10 (earned) + 20 (spent) = 20; totalEarned = 500 -> still SILVER
        assertEquals(20, profile.getCurrentPoints());
        assertEquals(500, profile.getTotalEarned());
        assertEquals(0, booking.getPointsUsed());
    }

    @Test
    void updateConfig_rejectsInvalidTierOrder_andGetProfileComputesProgress() {
        LoyaltyConfigRequest badOrder = new LoyaltyConfigRequest(
                new BigDecimal("10000"), new BigDecimal("1000"), 50,
                1000, new BigDecimal("2000000"), 5, new BigDecimal("1.1"),
                500, new BigDecimal("5000000"), 15, new BigDecimal("1.25"),
                5000, new BigDecimal("10000000"), 30, new BigDecimal("1.5")
        );
        assertThrows(BusinessException.class, () -> membershipService.updateConfig(badOrder));

        when(userRepository.findById(10L)).thenReturn(Optional.of(user));
        when(loyaltyConfigRepository.findById(1L)).thenReturn(Optional.of(defaultCfg));
        LoyaltyPoint p = LoyaltyPoint.builder()
                .userId(10L).user(user).currentPoints(250).totalEarned(250)
                .totalSpend(new BigDecimal("1000000")).totalTickets(2).tier(LoyaltyTier.BRONZE).build();
        when(loyaltyPointRepository.findByUserId(10L)).thenReturn(Optional.of(p));

        LoyaltyProfileResponse resp = membershipService.getMyProfile(10L);
        assertEquals(LoyaltyTier.BRONZE, resp.tier());
        assertEquals(LoyaltyTier.SILVER, resp.nextTier());
        assertEquals(50, resp.nextTierProgressPercent());
        assertEquals(250, resp.pointsToNextTier());
    }
}
