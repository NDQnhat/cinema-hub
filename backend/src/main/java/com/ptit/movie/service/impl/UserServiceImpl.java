package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.UserRequest;
import com.ptit.movie.dto.response.UserResponse;
import com.ptit.movie.entity.Role;
import com.ptit.movie.entity.User;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ConflictException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.RefreshTokenRepository;
import com.ptit.movie.repository.RoleRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.UserService;
import lombok.RequiredArgsConstructor;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.Collections;
import java.util.List;
import java.util.Locale;
import java.util.UUID;

@Service
@RequiredArgsConstructor
public class UserServiceImpl implements UserService {

    private final UserRepository userRepository;
    private final RoleRepository roleRepository;
    private final RefreshTokenRepository refreshTokenRepository;
    private final PasswordEncoder passwordEncoder;

    @Override
    @Transactional(readOnly = true)
    public List<UserResponse> getAllUsers() {
        return userRepository.findAllWithRoles().stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional(readOnly = true)
    public UserResponse getUserById(Long id) {
        User user = userRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("User not found: " + id));
        return mapToResponse(user);
    }

    @Override
    @Transactional
    public UserResponse createUser(UserRequest request) {
        if (request.password() == null || request.password().isBlank()) {
            throw new BusinessException("Password is required");
        }
        String normalizedEmail = request.email() != null ? request.email().trim().toLowerCase() : null;
        if (normalizedEmail == null || normalizedEmail.isBlank()) {
            throw new BusinessException("Email is required");
        }
        if (userRepository.existsByEmail(normalizedEmail)) {
            throw new ConflictException("Email is already taken");
        }
        String normalizedPhone = request.phone() != null ? request.phone().replaceAll("\\s+", "") : null;
        if (normalizedPhone != null && !normalizedPhone.isBlank() && userRepository.existsByPhone(normalizedPhone)) {
            throw new ConflictException("Phone number is already taken");
        }

        Role userRole = roleRepository.findBySlug("ROLE_USER")
                .orElseGet(() -> roleRepository.save(Role.builder()
                        .name("Customer")
                        .slug("ROLE_USER")
                        .build()));

        User user = new User();
        applyRequest(user, request, true);
        user.setEmail(normalizedEmail);
        if (normalizedPhone != null && !normalizedPhone.isBlank()) {
            user.setPhone(normalizedPhone);
        }
        user.setRoles(Collections.singleton(userRole));
        user.setIsActive(request.isActive() != null ? request.isActive() : true);
        return mapToResponse(userRepository.save(user));
    }

    @Override
    @Transactional
    public UserResponse updateUser(Long id, UserRequest request) {
        User user = userRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("User not found: " + id));

        String normalizedEmail = request.email() != null ? request.email().trim().toLowerCase() : null;
        if (normalizedEmail != null && !normalizedEmail.equalsIgnoreCase(user.getEmail())
                && userRepository.existsByEmail(normalizedEmail)) {
            throw new ConflictException("Email is already taken");
        }

        boolean wasActive = Boolean.TRUE.equals(user.getIsActive());
        applyRequest(user, request, false);
        if (normalizedEmail != null) {
            user.setEmail(normalizedEmail);
        }
        User saved = userRepository.save(user);
        if (wasActive && !Boolean.TRUE.equals(saved.getIsActive())) {
            refreshTokenRepository.revokeAllByUserId(id);
        }
        return mapToResponse(saved);
    }

    @Override
    @Transactional
    public void deleteUser(Long id) {
        User user = userRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("User not found: " + id));
        refreshTokenRepository.revokeAllByUserId(id);
        userRepository.delete(user);
    }

    @Override
    @Transactional
    public UserResponse banUser(Long id) {
        User user = userRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("User not found: " + id));
        user.setIsActive(false);
        refreshTokenRepository.revokeAllByUserId(id);
        return mapToResponse(userRepository.save(user));
    }

    @Override
    @Transactional
    public UserResponse unbanUser(Long id) {
        User user = userRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("User not found: " + id));
        user.setIsActive(true);
        return mapToResponse(userRepository.save(user));
    }

    @Override
    @Transactional(readOnly = true)
    public List<UserResponse> searchCustomers(String query) {
        String normalized = query != null ? query.trim().toLowerCase(Locale.ROOT) : "";
        return userRepository.findAllWithRoles().stream()
                .filter(u -> u.getRoles() == null || u.getRoles().stream()
                        .noneMatch(r -> "ROLE_ADMIN".equalsIgnoreCase(r.getSlug()) || "ROLE_STAFF".equalsIgnoreCase(r.getSlug())))
                .filter(u -> {
                    if (normalized.isEmpty()) {
                        return true;
                    }
                    String name = u.getFullName() != null ? u.getFullName().toLowerCase(Locale.ROOT) : "";
                    String email = u.getEmail() != null ? u.getEmail().toLowerCase(Locale.ROOT) : "";
                    String phone = u.getPhone() != null ? u.getPhone().toLowerCase(Locale.ROOT) : "";
                    return name.contains(normalized) || email.contains(normalized) || phone.contains(normalized);
                })
                .map(this::mapToResponse)
                .toList();
    }

    @Override
    @Transactional
    public UserResponse getOrCreateWalkInCustomer() {
        final String walkInEmail = "walkin@cinemahub.local";
        return userRepository.findByEmailWithRoles(walkInEmail)
                .map(this::mapToResponse)
                .orElseGet(() -> {
                    Role userRole = roleRepository.findBySlug("ROLE_USER")
                            .orElseGet(() -> roleRepository.save(Role.builder()
                                    .name("Customer")
                                    .slug("ROLE_USER")
                                    .build()));
                    User walkIn = User.builder()
                            .email(walkInEmail)
                            .fullName("Khách vãng lai (Tại quầy)")
                            .passwordHash(passwordEncoder.encode(UUID.randomUUID().toString()))
                            .roles(Collections.singleton(userRole))
                            .isActive(true)
                            .authProvider("LOCAL")
                            .build();
                    return mapToResponse(userRepository.save(walkIn));
                });
    }

    private void applyRequest(User user, UserRequest request, boolean isCreate) {
        if (request.email() != null) {
            user.setEmail(request.email().trim().toLowerCase());
        }
        if (request.phone() != null) {
            user.setPhone(request.phone().replaceAll("\\s+", ""));
        }
        if (request.fullName() != null) {
            user.setFullName(request.fullName());
        }
        if (request.avatarUrl() != null) {
            user.setAvatarUrl(request.avatarUrl());
        }
        if (request.dateOfBirth() != null) {
            user.setDateOfBirth(request.dateOfBirth());
        }
        if (request.gender() != null) {
            user.setGender(request.gender());
        }
        if (request.isActive() != null) {
            user.setIsActive(request.isActive());
        }
        if (request.password() != null && !request.password().isBlank()) {
            user.setPasswordHash(passwordEncoder.encode(request.password()));
        } else if (isCreate) {
            throw new BusinessException("Password is required");
        }
    }

    private UserResponse mapToResponse(User user) {
        String primaryRoleSlug = (user.getRoles() == null || user.getRoles().isEmpty())
                ? null
                : user.getRoles().stream()
                        .map(Role::getSlug)
                        .filter(s -> "ROLE_ADMIN".equalsIgnoreCase(s))
                        .findFirst()
                        .or(() -> user.getRoles().stream()
                                .map(Role::getSlug)
                                .filter(s -> "ROLE_STAFF".equalsIgnoreCase(s))
                                .findFirst())
                        .orElseGet(() -> user.getRoles().iterator().next().getSlug());
        return new UserResponse(
                user.getId(),
                user.getEmail(),
                user.getPhone(),
                user.getFullName(),
                user.getAvatarUrl(),
                user.getDateOfBirth(),
                user.getGender(),
                user.getRoles() == null || user.getRoles().isEmpty() ? null : user.getRoles().iterator().next().getId(),
                user.getIsActive(),
                user.getEmailVerifiedAt(),
                user.getLastLoginAt(),
                user.getCreatedAt(),
                user.getUpdatedAt(),
                primaryRoleSlug
        );
    }
}
