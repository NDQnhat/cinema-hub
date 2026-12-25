package com.ptit.movie.controller.client;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.PromotionApplyResponse;
import com.ptit.movie.dto.response.PromotionResponse;
import com.ptit.movie.security.config.CustomUserDetails;
import com.ptit.movie.service.PromotionService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/promotions")
@RequiredArgsConstructor
@Tag(name = "Promotion", description = "Quản lý khuyến mãi & voucher")
public class PromotionController {

    private final PromotionService promotionService;

    @Operation(summary = "Lấy danh sách khuyến mãi công khai đang hiệu lực")
    @GetMapping("/public")
    public ResponseEntity<ApiResponse<java.util.List<PromotionResponse>>> getPublicPromotions() {
        return ResponseEntity.ok(ApiResponse.success(promotionService.getPublicPromotions(), "Success"));
    }

    // Áp mã giảm giá vào đơn đặt vé
    @Operation(summary = "Áp mã voucher/promotion vào booking")
    @PostMapping("/apply")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<PromotionApplyResponse>> applyPromotion(
            @AuthenticationPrincipal CustomUserDetails principal,
            @RequestParam @NotNull Long bookingId,
            @RequestParam @NotBlank String code) {
        PromotionApplyResponse result = promotionService.applyPromotionWithDetails(
                bookingId, principal.getUser().getId(), code);
        return ResponseEntity.ok(ApiResponse.success(result, "Áp mã giảm giá thành công"));
    }

    @Operation(summary = "Lưu mã ưu đãi vào ví của user")
    @PostMapping("/save")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<Void>> saveUserPromotion(
            @AuthenticationPrincipal CustomUserDetails principal,
            @RequestParam @NotBlank String promoTitle) {
        promotionService.saveUserPromotion(principal.getUser().getId(), promoTitle);
        return ResponseEntity.ok(ApiResponse.success(null, "Đã lưu ưu đãi thành công"));
    }

    @Operation(summary = "Lấy danh sách mã ưu đãi đã lưu của user")
    @GetMapping("/saved")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<java.util.List<String>>> getUserPromotions(
            @AuthenticationPrincipal CustomUserDetails principal) {
        java.util.List<String> promos = promotionService.getUserPromotions(principal.getUser().getId());
        return ResponseEntity.ok(ApiResponse.success(promos, "Success"));
    }
}
