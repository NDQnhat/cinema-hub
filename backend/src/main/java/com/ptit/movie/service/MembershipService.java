package com.ptit.movie.service;

import com.ptit.movie.dto.request.LoyaltyConfigRequest;
import com.ptit.movie.dto.response.AdminLoyaltyMemberResponse;
import com.ptit.movie.dto.response.LoyaltyConfigResponse;
import com.ptit.movie.dto.response.LoyaltyProfileResponse;
import com.ptit.movie.dto.response.LoyaltyRedeemResponse;
import com.ptit.movie.dto.response.PointLogResponse;
import com.ptit.movie.entity.Booking;

import java.util.List;

public interface MembershipService {
    void awardPoints(Long userId, Integer amount);

    LoyaltyConfigResponse getConfig();

    LoyaltyConfigResponse updateConfig(LoyaltyConfigRequest request);

    LoyaltyProfileResponse getMyProfile(Long userId);

    List<PointLogResponse> getMyHistory(Long userId, int page, int size);

    LoyaltyRedeemResponse redeemPointsForBooking(Long bookingId, Long userId, int pointsToUse);

    void earnPointsForBooking(Booking booking);

    void reversePointsForBooking(Booking booking);

    void refundSpentPointsForUnpaidBooking(Long bookingId);

    List<AdminLoyaltyMemberResponse> getAllMembersAdmin();

    AdminLoyaltyMemberResponse adminAdjustPoints(Long userId, int delta, String reason);
}
