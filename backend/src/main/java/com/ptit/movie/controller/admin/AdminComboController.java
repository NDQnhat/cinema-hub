package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.ConcessionRequest;
import com.ptit.movie.dto.request.ConcessionStockUpdateRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.ConcessionResponse;
import com.ptit.movie.service.ComboService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

import java.util.List;
import java.util.Map;

@RestController
@RequestMapping("/admin/combos")
@RequiredArgsConstructor
@PreAuthorize("hasRole('ADMIN')")
@Tag(name = "Admin - Combos", description = "Quản lý combo bắp nước và tồn kho")
public class AdminComboController {

    private final ComboService comboService;

    @Operation(summary = "Danh sách toàn bộ combo bắp nước (Admin)")
    @GetMapping
    public ResponseEntity<ApiResponse<List<ConcessionResponse>>> getAllCombos() {
        return ResponseEntity.ok(ApiResponse.success(comboService.getAllCombosAdmin(), "Lấy danh sách combo thành công"));
    }

    @Operation(summary = "Tạo combo bắp nước mới")
    @PostMapping
    public ResponseEntity<ApiResponse<ConcessionResponse>> createCombo(@Valid @RequestBody ConcessionRequest request) {
        ConcessionResponse created = comboService.createCombo(request);
        return ResponseEntity.status(HttpStatus.CREATED)
                .body(ApiResponse.success(created, "Tạo combo thành công"));
    }

    @Operation(summary = "Cập nhật thông tin combo bắp nước")
    @PutMapping("/{id}")
    public ResponseEntity<ApiResponse<ConcessionResponse>> updateCombo(
            @PathVariable Long id,
            @Valid @RequestBody ConcessionRequest request) {
        return ResponseEntity.ok(ApiResponse.success(comboService.updateCombo(id, request), "Cập nhật combo thành công"));
    }

    @Operation(summary = "Cập nhật hoặc nhập thêm tồn kho combo bắp nước")
    @PatchMapping("/{id}/stock")
    public ResponseEntity<ApiResponse<ConcessionResponse>> updateComboStock(
            @PathVariable Long id,
            @Valid @RequestBody ConcessionStockUpdateRequest request) {
        return ResponseEntity.ok(ApiResponse.success(comboService.updateComboStock(id, request), "Cập nhật tồn kho thành công"));
    }

    @Operation(summary = "Xóa combo hoặc ngừng bán nếu đã phát sinh đơn hàng")
    @DeleteMapping("/{id}")
    public ResponseEntity<ApiResponse<Map<String, Object>>> deleteCombo(@PathVariable Long id) {
        boolean hardDeleted = comboService.deleteCombo(id);
        String msg = hardDeleted
                ? "Xóa combo thành công"
                : "Combo đã có lịch sử đặt vé nên đã chuyển sang trạng thái ngừng bán";
        return ResponseEntity.ok(ApiResponse.success(
                Map.of("deleted", hardDeleted, "deactivated", !hardDeleted),
                msg
        ));
    }
}
