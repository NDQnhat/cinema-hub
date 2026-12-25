package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.PriceConfigRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.PriceConfigResponse;
import com.ptit.movie.service.PriceConfigService;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@PreAuthorize("hasRole('ADMIN')")
@RequiredArgsConstructor
@Tag(name = "Price Ticket", description = "Quản lý cấu hình giá vé")
public class AdminPriceTicketController extends BaseAdminController {

    private final PriceConfigService priceConfigService;

    @GetMapping("/price-tickets")
    public ResponseEntity<ApiResponse<List<PriceConfigResponse>>> getAllPriceConfigs() {
        return ResponseEntity.ok(ApiResponse.success(priceConfigService.getAllPriceConfigs(), "Success"));
    }

    @GetMapping("/price-tickets/{id}")
    public ResponseEntity<ApiResponse<PriceConfigResponse>> getPriceConfigById(@PathVariable Integer id) {
        return ResponseEntity.ok(ApiResponse.success(priceConfigService.getPriceConfigById(id), "Success"));
    }

    @PostMapping("/price-tickets")
    public ResponseEntity<ApiResponse<PriceConfigResponse>> createPriceConfig(@Valid @RequestBody PriceConfigRequest request) {
        PriceConfigResponse response = priceConfigService.createPriceConfig(request);
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(response, "Created successfully"));
    }

    @PutMapping("/price-tickets/{id}")
    public ResponseEntity<ApiResponse<PriceConfigResponse>> updatePriceConfig(
            @PathVariable Integer id,
            @Valid @RequestBody PriceConfigRequest request) {
        PriceConfigResponse response = priceConfigService.updatePriceConfig(id, request);
        return ResponseEntity.ok(ApiResponse.success(response, "Updated successfully"));
    }

    @DeleteMapping("/price-tickets/{id}")
    public ResponseEntity<ApiResponse<Void>> deletePriceConfig(@PathVariable Integer id) {
        priceConfigService.deletePriceConfig(id);
        return ResponseEntity.ok(ApiResponse.success(null, "Deleted successfully"));
    }
}

