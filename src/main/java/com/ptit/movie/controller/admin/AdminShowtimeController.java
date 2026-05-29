package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.ShowtimeCreateRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.service.ShowtimeService;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;

@RestController
@PreAuthorize("hasRole('ADMIN')")
@RequiredArgsConstructor
@Tag(name = "Showtime", description = "Quản lý suất chiếu")
public class AdminShowtimeController extends BaseAdminController {
    private final ShowtimeService showtimeService;

    @PostMapping("/showtimes")
    public ResponseEntity<ApiResponse<Object>> createShowtime(@Valid @RequestBody ShowtimeCreateRequest request) {
        Object showtime = showtimeService.createShowtime(request);
        return ResponseEntity.status(HttpStatus.CREATED)
                .body(ApiResponse.success(showtime, "Tạo suất chiếu thành công"));
    }
}
