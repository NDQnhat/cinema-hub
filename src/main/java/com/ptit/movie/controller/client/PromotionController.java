package com.ptit.movie.controller.client;

import com.ptit.movie.dto.response.ApiResponse;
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

    // Áp mã giảm giá vào đơn đặt vé
    @Operation(summary = "Áp mã voucher/promotion vào booking")
    @PostMapping("/apply")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<Void>> applyPromotion(
            @AuthenticationPrincipal CustomUserDetails principal,
            @RequestParam @NotNull Long bookingId,
            @RequestParam @NotBlank String code) {
        promotionService.applyPromotion(bookingId, principal.getUser().getId(), code);
        return ResponseEntity.ok(ApiResponse.success(null, "Áp mã giảm giá thành công"));
    }
}
