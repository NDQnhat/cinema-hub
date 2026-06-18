package com.ptit.movie.controller.client;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.ShowtimeSeatResponse;
import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import java.util.List;
import java.util.stream.Collectors;

@RestController
@RequestMapping("/seats")
@RequiredArgsConstructor
@Tag(name = "Seat", description = "Quản lý ghế ngồi theo suất chiếu")
public class SeatController {

    private final ShowtimeSeatRepository showtimeSeatRepository;

    // Lấy sơ đồ ghế cho một suất chiếu — hiển thị trạng thái realtime
    @Operation(summary = "Sơ đồ ghế theo suất chiếu")
    @GetMapping("/showtime/{showtimeId}")
    public ResponseEntity<ApiResponse<List<ShowtimeSeatResponse>>> getSeatsByShowtime(
            @PathVariable Long showtimeId) {
        List<ShowtimeSeat> seats = showtimeSeatRepository.findByShowtimeIdWithSeatDetails(showtimeId);
        List<ShowtimeSeatResponse> response = seats.stream()
                .map(s -> new ShowtimeSeatResponse(
                        s.getId(), s.getShowtime().getId(), s.getSeat().getId(),
                        s.getSeat().getRow(),
                        s.getSeat().getSeatNumber(),
                        s.getSeat().getRow() + s.getSeat().getSeatNumber(),
                        s.getSeat().getSeatType() != null ? s.getSeat().getSeatType().getId() : null,
                        s.getSeat().getSeatType() != null ? s.getSeat().getSeatType().getName() : null,
                        s.getStatus(), s.getPrice(), null))
                .collect(Collectors.toList());
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }
}
