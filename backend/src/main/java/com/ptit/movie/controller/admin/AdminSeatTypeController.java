package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.SeatTypeResponse;
import com.ptit.movie.repository.SeatTypeRepository;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;

@RequiredArgsConstructor
@RestController
@Tag(name = "Seat Type", description = "Danh sach loai ghe")
public class AdminSeatTypeController extends BaseAdminController {

    private final SeatTypeRepository seatTypeRepository;

    @GetMapping("/seat-types")
    public ResponseEntity<ApiResponse<List<SeatTypeResponse>>> getAllSeatTypes() {
        List<SeatTypeResponse> seatTypes = seatTypeRepository.findAll()
                .stream()
                .map(seatType -> new SeatTypeResponse(
                        seatType.getId(),
                        seatType.getName(),
                        seatType.getExtraPrice()
                ))
                .toList();

        return ResponseEntity.ok(ApiResponse.success(seatTypes, "Success"));
    }
}
