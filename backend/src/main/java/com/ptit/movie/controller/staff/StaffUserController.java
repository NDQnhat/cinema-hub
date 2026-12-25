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
import java.util.UUID;

@RestController
@RequestMapping("/staff/users")
@PreAuthorize("hasRole('STAFF') or hasRole('ADMIN')")
@RequiredArgsConstructor
@Tag(name = "Staff Users", description = "Quản lý khách hàng dành cho nhân viên")
public class StaffUserController {

    private final UserService userService;

    @Operation(summary = "Tìm kiếm / lấy danh sách khách hàng (ROLE_USER)")
    @GetMapping
    public ResponseEntity<ApiResponse<List<UserResponse>>> getAllUsers(
            @RequestParam(required = false) String q) {
        return ResponseEntity.ok(ApiResponse.success(userService.searchCustomers(q), "Success"));
    }

    @Operation(summary = "Lấy chi tiết người dùng theo ID")
    @GetMapping("/{id}")
    public ResponseEntity<ApiResponse<UserResponse>> getUserById(@PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(userService.getUserById(id), "Success"));
    }

    @Operation(summary = "Tạo nhanh tài khoản khách hàng mới tại quầy (chỉ ROLE_USER)")
    @PostMapping
    public ResponseEntity<ApiResponse<UserResponse>> createUser(@Valid @RequestBody UserRequest request) {
        String effectivePassword = (request.password() == null || request.password().isBlank())
                ? UUID.randomUUID().toString()
                : request.password();
        UserRequest sanitized = new UserRequest(
                request.email(),
                request.phone(),
                effectivePassword,
                request.fullName(),
                request.avatarUrl(),
                request.dateOfBirth(),
                request.gender(),
                null,
                Boolean.TRUE
        );
        UserResponse response = userService.createUser(sanitized);
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(response, "Created successfully"));
    }
}
