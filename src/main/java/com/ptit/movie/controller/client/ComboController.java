package com.ptit.movie.controller.client;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.ConcessionResponse;
import com.ptit.movie.security.config.CustomUserDetails;
import com.ptit.movie.service.ComboService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotNull;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/combos")
@RequiredArgsConstructor
@Tag(name = "Combo", description = "Quản lý combo bắp nước")
public class ComboController {

    private final ComboService comboService;

    @Operation(summary = "Danh sách combo bắp nước")
    @GetMapping
    public ResponseEntity<ApiResponse<List<ConcessionResponse>>> getCombos() {
        List<ConcessionResponse> combos = comboService.getCombos();
        return ResponseEntity.ok(ApiResponse.success(combos, "Success"));
    }

    @Operation(summary = "Thêm combo bắp nước vào booking")
    @PostMapping("/add-to-booking")
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<Void>> addComboToBooking(
            @AuthenticationPrincipal CustomUserDetails principal,
            @RequestParam @NotNull Long bookingId,
            @RequestParam @NotNull Long concessionId,
            @RequestParam @NotNull @Min(1) Integer quantity) {
        comboService.addComboToBooking(bookingId, principal.getUser().getId(), concessionId, quantity);
        return ResponseEntity.ok(ApiResponse.success(null, "Thêm combo thành công"));
    }
}
