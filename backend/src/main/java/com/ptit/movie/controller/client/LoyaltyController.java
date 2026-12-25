package com.ptit.movie.controller.client;

import com.ptit.movie.dto.request.LoyaltyRedeemRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.LoyaltyConfigResponse;
import com.ptit.movie.dto.response.LoyaltyProfileResponse;
import com.ptit.movie.dto.response.LoyaltyRedeemResponse;
import com.ptit.movie.dto.response.PointLogResponse;
import com.ptit.movie.security.config.CustomUserDetails;
import com.ptit.movie.service.MembershipService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/loyalty")
@RequiredArgsConstructor
@PreAuthorize("isAuthenticated()")
@Tag(name = "Loyalty", description = "Tích điểm & Hạng thành viên")
public class LoyaltyController {

    private final MembershipService membershipService;

    @Operation(summary = "Xem thông tin điểm thưởng và hạng thành viên hiện tại")
    @GetMapping("/me")
    public ResponseEntity<ApiResponse<LoyaltyProfileResponse>> getMyLoyaltyProfile(
            @AuthenticationPrincipal CustomUserDetails principal) {
        return ResponseEntity.ok(ApiResponse.success(
                membershipService.getMyProfile(principal.getUser().getId()),
                "Success"
        ));
    }

    @Operation(summary = "Xem lịch sử biến động điểm thưởng")
    @GetMapping("/history")
    public ResponseEntity<ApiResponse<List<PointLogResponse>>> getMyPointHistory(
            @AuthenticationPrincipal CustomUserDetails principal,
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "20") int size) {
        return ResponseEntity.ok(ApiResponse.success(
                membershipService.getMyHistory(principal.getUser().getId(), page, size),
                "Success"
        ));
    }

    @Operation(summary = "Xem bảng quy đổi điểm và điều kiện thăng hạng")
    @GetMapping("/tiers")
    public ResponseEntity<ApiResponse<LoyaltyConfigResponse>> getTierRules() {
        return ResponseEntity.ok(ApiResponse.success(membershipService.getConfig(), "Success"));
    }

    @Operation(summary = "Quy đổi điểm thưởng để giảm giá đơn đặt vé")
    @PostMapping("/redeem/{bookingId}")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<LoyaltyRedeemResponse>> redeemPoints(
            @AuthenticationPrincipal CustomUserDetails principal,
            @PathVariable Long bookingId,
            @Valid @RequestBody LoyaltyRedeemRequest request) {
        LoyaltyRedeemResponse resp = membershipService.redeemPointsForBooking(
                bookingId,
                principal.getUser().getId(),
                request.points()
        );
        return ResponseEntity.ok(ApiResponse.success(resp, "Áp dụng đổi điểm thành công"));
    }
}
