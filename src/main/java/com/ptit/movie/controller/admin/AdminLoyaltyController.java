package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.AdminPointAdjustRequest;
import com.ptit.movie.dto.request.LoyaltyConfigRequest;
import com.ptit.movie.dto.response.AdminLoyaltyMemberResponse;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.LoyaltyConfigResponse;
import com.ptit.movie.service.MembershipService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/admin/loyalty")
@PreAuthorize("hasRole('ADMIN')")
@RequiredArgsConstructor
@Tag(name = "Admin - Loyalty", description = "Cấu hình tích điểm, nâng hạng & quản lý thành viên")
public class AdminLoyaltyController {

    private final MembershipService membershipService;

    @Operation(summary = "Lấy cấu hình tích điểm & ngưỡng nâng hạng hiện tại")
    @GetMapping("/config")
    public ResponseEntity<ApiResponse<LoyaltyConfigResponse>> getConfig() {
        return ResponseEntity.ok(ApiResponse.success(membershipService.getConfig(), "Success"));
    }

    @Operation(summary = "Cập nhật cấu hình tích điểm & ngưỡng nâng hạng")
    @PutMapping("/config")
    public ResponseEntity<ApiResponse<LoyaltyConfigResponse>> updateConfig(
            @Valid @RequestBody LoyaltyConfigRequest request) {
        return ResponseEntity.ok(ApiResponse.success(
                membershipService.updateConfig(request),
                "Cập nhật cấu hình thành viên thành công"
        ));
    }

    @Operation(summary = "Danh sách hội viên & điểm tích lũy")
    @GetMapping("/members")
    public ResponseEntity<ApiResponse<List<AdminLoyaltyMemberResponse>>> getMembers() {
        return ResponseEntity.ok(ApiResponse.success(membershipService.getAllMembersAdmin(), "Success"));
    }

    @Operation(summary = "Điều chỉnh điểm thưởng thủ công cho thành viên")
    @PostMapping("/members/{userId}/adjust")
    public ResponseEntity<ApiResponse<AdminLoyaltyMemberResponse>> adjustPoints(
            @PathVariable Long userId,
            @Valid @RequestBody AdminPointAdjustRequest request) {
        return ResponseEntity.ok(ApiResponse.success(
                membershipService.adminAdjustPoints(userId, request.delta(), request.reason()),
                "Điều chỉnh điểm thành viên thành công"
        ));
    }
}
