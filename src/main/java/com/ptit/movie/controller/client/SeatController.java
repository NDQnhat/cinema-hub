package com.ptit.movie.controller.client;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.ShowtimeSeatResponse;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.Seat;
import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.repository.ShowtimeRepository;
import com.ptit.movie.repository.SeatRepository;
import com.ptit.movie.service.PriceConfigService;
import com.ptit.movie.exception.ResourceNotFoundException;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.util.List;
import java.util.stream.Collectors;

@RestController
@RequestMapping("/seats")
@RequiredArgsConstructor
@Tag(name = "Seat", description = "Quản lý ghế ngồi theo suất chiếu")
public class SeatController {

    private final ShowtimeSeatRepository showtimeSeatRepository;
    private final ShowtimeRepository showtimeRepository;
    private final SeatRepository seatRepository;
    private final PriceConfigService priceConfigService;

    // Lấy sơ đồ ghế cho một suất chiếu — hiển thị trạng thái realtime
    @Operation(summary = "Sơ đồ ghế theo suất chiếu")
    @GetMapping("/showtime/{showtimeId}")
    @Transactional
    public ResponseEntity<ApiResponse<List<ShowtimeSeatResponse>>> getSeatsByShowtime(
            @PathVariable Long showtimeId) {
        List<ShowtimeSeat> seats = showtimeSeatRepository.findByShowtimeIdWithSeatDetails(showtimeId);
        
        if (seats.isEmpty()) {
            Showtime showtime = showtimeRepository.findById(showtimeId)
                    .orElseThrow(() -> new ResourceNotFoundException("Showtime not found: " + showtimeId));
            if (showtime.getRoom() != null) {
                List<Seat> roomSeats = seatRepository.findByRoomIdAndIsDeletedFalse(showtime.getRoom().getId());
                for (Seat seat : roomSeats) {
                    BigDecimal price = priceConfigService.calculateSeatPrice(showtime, seat);
                    ShowtimeSeat showtimeSeat = ShowtimeSeat.builder()
                            .showtime(showtime)
                            .seat(seat)
                            .status(ShowtimeSeatStatus.AVAILABLE)
                            .price(price)
                            .build();
                    showtimeSeatRepository.save(showtimeSeat);
                }
                seats = showtimeSeatRepository.findByShowtimeIdWithSeatDetails(showtimeId);
            }
        }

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
