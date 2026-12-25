package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.RefundReviewRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.RefundRequestResponse;
import com.ptit.movie.entity.enums.RefundRequestStatus;
import com.ptit.movie.security.config.CustomUserDetails;
import com.ptit.movie.service.RefundService;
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
@RequestMapping("/admin/refunds")
@PreAuthorize("hasRole('ADMIN')")
@RequiredArgsConstructor
@Tag(name = "Admin - Refunds", description = "Quản lý yêu cầu hoàn tiền (Chỉ ADMIN)")
public class AdminRefundController {

    private final RefundService refundService;

    @Operation(summary = "Danh sách yêu cầu hoàn tiền")
    @GetMapping
    public ResponseEntity<ApiResponse<List<RefundRequestResponse>>> getRefundRequests(
            @RequestParam(required = false) RefundRequestStatus status) {
        return ResponseEntity.ok(ApiResponse.success(
                refundService.getAllRefundRequests(status),
                "Lấy danh sách yêu cầu hoàn tiền thành công"
        ));
    }

    @Operation(summary = "Duyệt yêu cầu hoàn tiền (Admin)")
    @PostMapping("/{id}/approve")
    public ResponseEntity<ApiResponse<RefundRequestResponse>> approveRefund(
            @AuthenticationPrincipal CustomUserDetails principal,
            @PathVariable Long id,
            @RequestBody(required = false) @Valid RefundReviewRequest request) {
        String note = request != null ? request.adminNote() : null;
        return ResponseEntity.ok(ApiResponse.success(
                refundService.approveRefundRequest(id, principal.getUser().getId(), note),
                "Đã duyệt hoàn tiền thành công"
        ));
    }

    @Operation(summary = "Từ chối yêu cầu hoàn tiền (Admin)")
    @PostMapping("/{id}/reject")
    public ResponseEntity<ApiResponse<RefundRequestResponse>> rejectRefund(
            @AuthenticationPrincipal CustomUserDetails principal,
            @PathVariable Long id,
            @RequestBody(required = false) @Valid RefundReviewRequest request) {
        String note = request != null ? request.adminNote() : null;
        return ResponseEntity.ok(ApiResponse.success(
                refundService.rejectRefundRequest(id, principal.getUser().getId(), note),
                "Đã từ chối yêu cầu hoàn tiền"
        ));
    }
}
