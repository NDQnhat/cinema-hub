package com.ptit.movie.controller.client;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.ShowtimeSeatResponse;
import com.ptit.movie.entity.Room;
import com.ptit.movie.entity.Seat;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.RoomRepository;
import com.ptit.movie.repository.SeatRepository;
import com.ptit.movie.repository.ShowtimeRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.service.PriceConfigService;
import com.ptit.movie.service.SeatEventPublisher;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.dao.DataIntegrityViolationException;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.web.bind.annotation.*;
import org.springframework.web.servlet.mvc.method.annotation.SseEmitter;

import java.math.BigDecimal;
import java.util.List;

@RestController
@RequestMapping("/seats")
@RequiredArgsConstructor
@Tag(name = "Seat", description = "Quản lý ghế ngồi theo suất chiếu")
public class SeatController {

    private final ShowtimeSeatRepository showtimeSeatRepository;
    private final ShowtimeRepository showtimeRepository;
    private final SeatRepository seatRepository;
    private final RoomRepository roomRepository;
    private final PriceConfigService priceConfigService;
    private final SeatEventPublisher seatEventPublisher;

    // SSE stream cho realtime seat map — thay thế polling 8s
    @Operation(summary = "SSE stream cập nhật trạng thái ghế theo thời gian thực")
    @GetMapping(value = "/showtime/{showtimeId}/stream", produces = MediaType.TEXT_EVENT_STREAM_VALUE)
    public SseEmitter streamSeatUpdates(@PathVariable Long showtimeId) {
        return seatEventPublisher.subscribe(showtimeId);
    }

    // Lấy sơ đồ ghế cho một suất chiếu — hiển thị trạng thái realtime
    @Operation(summary = "Sơ đồ ghế theo suất chiếu")
    @GetMapping("/showtime/{showtimeId}")
    @Transactional
    public ResponseEntity<ApiResponse<List<ShowtimeSeatResponse>>> getSeatsByShowtime(
            @PathVariable Long showtimeId) {
        List<ShowtimeSeat> seats = showtimeSeatRepository.findByShowtimeIdWithSeatDetails(showtimeId);

        if (seats.isEmpty()) {
            Showtime showtime = showtimeRepository.findByIdWithDetails(showtimeId)
                    .orElseThrow(() -> new ResourceNotFoundException("Showtime not found: " + showtimeId));
            if (showtime.getRoom() != null) {
                Room lockedRoom = roomRepository.findWithLockByIdAndIsDeletedFalse(showtime.getRoom().getId())
                        .orElse(showtime.getRoom());
                seats = showtimeSeatRepository.findByShowtimeIdWithSeatDetails(showtimeId);
                if (seats.isEmpty()) {
                    List<Seat> roomSeats = seatRepository.findByRoomIdAndIsDeletedFalse(lockedRoom.getId()).stream()
                            .filter(seat -> !Boolean.FALSE.equals(seat.getIsActive()))
                            .toList();
                    List<ShowtimeSeat> toCreate = roomSeats.stream()
                            .map(seat -> {
                                BigDecimal price = priceConfigService.calculateSeatPrice(showtime, seat);
                                return ShowtimeSeat.builder()
                                        .showtime(showtime)
                                        .seat(seat)
                                        .status(ShowtimeSeatStatus.AVAILABLE)
                                        .price(price)
                                        .build();
                            })
                            .toList();
                    try {
                        showtimeSeatRepository.saveAll(toCreate);
                        showtimeSeatRepository.flush();
                    } catch (DataIntegrityViolationException ignored) {
                        // Concurrent initialization succeeded in another transaction; re-read below.
                    }
                    seats = showtimeSeatRepository.findByShowtimeIdWithSeatDetails(showtimeId);
                }
            }
        }

        List<ShowtimeSeatResponse> response = seats.stream()
                .filter(s -> s.getSeat() != null
                        && !Boolean.TRUE.equals(s.getSeat().getIsDeleted())
                        && (!Boolean.FALSE.equals(s.getSeat().getIsActive())
                        || s.getStatus() != ShowtimeSeatStatus.AVAILABLE))
                .map(s -> new ShowtimeSeatResponse(
                        s.getId(), s.getShowtime().getId(), s.getSeat().getId(),
                        s.getSeat().getRow(),
                        s.getSeat().getSeatNumber(),
                        s.getSeat().getRow() + s.getSeat().getSeatNumber(),
                        s.getSeat().getSeatType() != null ? s.getSeat().getSeatType().getId() : null,
                        s.getSeat().getSeatType() != null ? s.getSeat().getSeatType().getName() : null,
                        s.getStatus(), s.getPrice(), null))
                .toList();
        return ResponseEntity.ok(ApiResponse.success(response, "Success"));
    }
}
