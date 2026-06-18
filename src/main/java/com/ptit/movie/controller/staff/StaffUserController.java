package com.ptit.movie.controller.staff;

import com.ptit.movie.dto.request.UserRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.UserResponse;
import com.ptit.movie.service.UserService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/staff/users")
@PreAuthorize("hasRole('STAFF') or hasRole('ADMIN')")
@RequiredArgsConstructor
@Tag(name = "Staff Users", description = "Quản lý khách hàng dành cho nhân viên")
public class StaffUserController {

    private final UserService userService;

    @Operation(summary = "Lấy danh sách tất cả người dùng (khách hàng)")
    @GetMapping
    public ResponseEntity<ApiResponse<List<UserResponse>>> getAllUsers() {
        return ResponseEntity.ok(ApiResponse.success(userService.getAllUsers(), "Success"));
    }

    @Operation(summary = "Lấy chi tiết người dùng theo ID")
    @GetMapping("/{id}")
    public ResponseEntity<ApiResponse<UserResponse>> getUserById(@PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(userService.getUserById(id), "Success"));
    }

    @Operation(summary = "Tạo nhanh tài khoản khách hàng mới tại quầy")
    @PostMapping
    public ResponseEntity<ApiResponse<UserResponse>> createUser(@Valid @RequestBody UserRequest request) {
        UserResponse response = userService.createUser(request);
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(response, "Created successfully"));
    }
}
