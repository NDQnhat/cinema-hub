package com.ptit.movie.controller.staff;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.service.StaffService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/staff")
@RequiredArgsConstructor
@Tag(name = "Staff", description = "Module nhân viên rạp")
public class StaffController {

    private final StaffService staffService;

    // Check-in vé bằng QR code — nhân viên quét vé khách hàng
    @Operation(summary = "Quét QR check-in vé")
    @PostMapping("/checkin")
    @PreAuthorize("hasRole('STAFF') or hasRole('ADMIN')")
    public ResponseEntity<ApiResponse<Void>> checkInTicket(
            @RequestParam @NotBlank String qrCode,
            @RequestParam @NotNull Long staffId) {
        staffService.checkInTicket(qrCode, staffId);
        return ResponseEntity.ok(ApiResponse.success(null, "Check-in thành công"));
    }
}
