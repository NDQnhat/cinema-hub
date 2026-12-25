package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.RoomRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.RoomResponse;
import com.ptit.movie.dto.response.SoftDeletePreviewResponse;
import com.ptit.movie.service.RoomService;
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
@Tag(name = "Screen", description = "Quản lý phòng chiếu")
public class AdminScreenController extends BaseAdminController {

    private final RoomService roomService;

    @GetMapping("/screens")
    public ResponseEntity<ApiResponse<List<RoomResponse>>> getAllScreens() {
        return ResponseEntity.ok(ApiResponse.success(roomService.getAllRooms(), "Success"));
    }

    @GetMapping("/screens/{id}")
    public ResponseEntity<ApiResponse<RoomResponse>> getScreenById(@PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(roomService.getRoomById(id), "Success"));
    }

    @PostMapping("/screens")
    public ResponseEntity<ApiResponse<RoomResponse>> createScreen(@Valid @RequestBody RoomRequest request) {
        RoomResponse response = roomService.createRoom(request);
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(response, "Created successfully"));
    }

    @PutMapping("/screens/{id}")
    public ResponseEntity<ApiResponse<RoomResponse>> updateScreen(
            @PathVariable Long id,
            @Valid @RequestBody RoomRequest request) {
        RoomResponse response = roomService.updateRoom(id, request);
        return ResponseEntity.ok(ApiResponse.success(response, "Updated successfully"));
    }

    @GetMapping("/screens/{id}/delete-preview")
    public ResponseEntity<ApiResponse<SoftDeletePreviewResponse>> previewDeleteScreen(@PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(roomService.previewDeleteRoom(id), "Delete preview"));
    }

    @DeleteMapping("/screens/{id}")
    public ResponseEntity<ApiResponse<Void>> deleteScreen(@PathVariable Long id) {
        roomService.deleteRoom(id);
        return ResponseEntity.ok(ApiResponse.success(null, "Deleted successfully"));
    }
}

