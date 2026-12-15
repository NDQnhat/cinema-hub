package com.ptit.movie.service;

import com.ptit.movie.dto.request.LoginRequest;
import com.ptit.movie.dto.request.RefreshTokenRequest;
import com.ptit.movie.dto.request.RegisterRequest;
import com.ptit.movie.dto.request.UpdateProfileRequest;
import com.ptit.movie.dto.response.LoginResponse;
import com.ptit.movie.dto.response.UserResponse;

public interface AuthService {
    void register(RegisterRequest request);
    void registerStaff(RegisterRequest request);
    LoginResponse login(LoginRequest request);
    LoginResponse refreshToken(RefreshTokenRequest request);
    void logout(RefreshTokenRequest request);
    UserResponse getCurrentUser(Long userId);
    UserResponse updateProfile(Long userId, UpdateProfileRequest request);
    void changePassword(Long userId, String oldPassword, String newPassword);
}
