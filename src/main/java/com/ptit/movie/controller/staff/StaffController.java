package com.ptit.movie.controller.staff;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.TicketResponse;
import com.ptit.movie.security.config.CustomUserDetails;
import com.ptit.movie.service.StaffService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.constraints.NotBlank;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.http.MediaType;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.multipart.MultipartFile;

@RestController
@RequestMapping("/staff")
@RequiredArgsConstructor
@Tag(name = "Staff", description = "Cinema staff module")
public class StaffController {

    private final StaffService staffService;

    @Operation(summary = "Scan ticket QR and check in")
    @PostMapping("/checkin")
    @PreAuthorize("hasRole('STAFF') or hasRole('ADMIN')")
    public ResponseEntity<ApiResponse<TicketResponse>> checkInTicket(
            @AuthenticationPrincipal CustomUserDetails principal,
            @RequestParam @NotBlank String qrCode,
            @RequestParam(required = false) Long staffId) {
        Long effectiveStaffId = staffId != null ? staffId : principal.getUser().getId();
        TicketResponse response = staffService.checkInTicket(qrCode, effectiveStaffId);
        return ResponseEntity.ok(ApiResponse.success(response, "Check-in successfully"));
    }

    @Operation(summary = "Upload ticket QR image and check in")
    @PostMapping(value = "/checkin/upload", consumes = MediaType.MULTIPART_FORM_DATA_VALUE)
    @PreAuthorize("hasRole('STAFF') or hasRole('ADMIN')")
    public ResponseEntity<ApiResponse<TicketResponse>> checkInTicketImage(
            @AuthenticationPrincipal CustomUserDetails principal,
            @RequestParam("qrImage") MultipartFile qrImage,
            @RequestParam(required = false) Long staffId) {
        Long effectiveStaffId = staffId != null ? staffId : principal.getUser().getId();
        TicketResponse response = staffService.checkInTicketImage(qrImage, effectiveStaffId);
        return ResponseEntity.ok(ApiResponse.success(response, "Check-in successfully"));
    }
}
