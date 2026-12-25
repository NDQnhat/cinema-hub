package com.ptit.movie.service;

import com.ptit.movie.dto.request.UserRequest;
import com.ptit.movie.dto.response.UserResponse;

import java.util.List;

public interface UserService {
    List<UserResponse> getAllUsers();
    UserResponse getUserById(Long id);
    UserResponse createUser(UserRequest request);
    UserResponse updateUser(Long id, UserRequest request);
    void deleteUser(Long id);
    UserResponse banUser(Long id);
    UserResponse unbanUser(Long id);
    List<UserResponse> searchCustomers(String query);
    UserResponse getOrCreateWalkInCustomer();
}

