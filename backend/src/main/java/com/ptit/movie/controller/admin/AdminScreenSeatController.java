package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.SeatRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.SeatResponse;
import com.ptit.movie.service.SeatService;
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
@Tag(name = "Screen Seat", description = "Quản lý ghế trong phòng chiếu")
public class AdminScreenSeatController extends BaseAdminController {

    private final SeatService seatService;

    @GetMapping("/screen-seats")
    public ResponseEntity<ApiResponse<List<SeatResponse>>> getAllSeats() {
        return ResponseEntity.ok(ApiResponse.success(seatService.getAllSeats(), "Success"));
    }

    @GetMapping("/screen-seats/{id}")
    public ResponseEntity<ApiResponse<SeatResponse>> getSeatById(@PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(seatService.getSeatById(id), "Success"));
    }

    @GetMapping("/screen-seats/room/{roomId}")
    public ResponseEntity<ApiResponse<List<SeatResponse>>> getSeatsByRoom(@PathVariable Long roomId) {
        return ResponseEntity.ok(ApiResponse.success(seatService.getSeatsByRoomId(roomId), "Success"));
    }

    @PostMapping("/screen-seats")
    public ResponseEntity<ApiResponse<SeatResponse>> createSeat(@Valid @RequestBody SeatRequest request) {
        SeatResponse response = seatService.createSeat(request);
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(response, "Created successfully"));
    }

    @PutMapping("/screen-seats/{id}")
    public ResponseEntity<ApiResponse<SeatResponse>> updateSeat(
            @PathVariable Long id,
            @Valid @RequestBody SeatRequest request) {
        SeatResponse response = seatService.updateSeat(id, request);
        return ResponseEntity.ok(ApiResponse.success(response, "Updated successfully"));
    }

    @DeleteMapping("/screen-seats/{id}")
    public ResponseEntity<ApiResponse<Void>> deleteSeat(@PathVariable Long id) {
        seatService.deleteSeat(id);
        return ResponseEntity.ok(ApiResponse.success(null, "Deleted successfully"));
    }
}

