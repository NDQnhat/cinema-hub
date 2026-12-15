package com.ptit.movie.controller.client;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.ptit.movie.dto.request.BookingRequest;
import com.ptit.movie.dto.response.BookingResponse;
import com.ptit.movie.entity.Role;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.security.config.CustomUserDetails;
import com.ptit.movie.service.BookingService;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.autoconfigure.web.servlet.WebMvcTest;
import org.springframework.boot.test.mock.mockito.MockBean;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.List;
import java.util.Set;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyList;
import static org.mockito.ArgumentMatchers.anyLong;
import static org.mockito.Mockito.when;
import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.csrf;
import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.user;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

/**
 * Integration slice tests cho BookingController — kiểm tra HTTP contract và response structure.
 */
@WebMvcTest(controllers = BookingController.class)
class BookingControllerTest {

    @Autowired
    private MockMvc mockMvc;

    @Autowired
    private ObjectMapper objectMapper;

    @MockBean
    private BookingService bookingService;

    @MockBean
    private com.ptit.movie.security.jwt.JwtUtil jwtUtil;

    @MockBean
    private com.ptit.movie.security.config.CustomUserDetailsService customUserDetailsService;

    private CustomUserDetails createMockUserDetails() {
        Role role = new Role();
        role.setName("USER");
        role.setSlug("ROLE_USER");

        User mockUser = new User();
        mockUser.setId(1L);
        mockUser.setEmail("test@example.com");
        mockUser.setPasswordHash("dummy");
        mockUser.setIsActive(true);
        mockUser.setRoles(Set.of(role));

        return new CustomUserDetails(mockUser);
    }

    @Test
    void createBooking_shouldReturn201_withBookingResponse() throws Exception {
        BookingResponse mockResponse = new BookingResponse(
                1L,
                "BC-TEST-001",
                1L,
                1L,
                BigDecimal.valueOf(100000),
                BigDecimal.ZERO,
                BigDecimal.ZERO,
                BigDecimal.valueOf(100000),
                BookingStatus.PENDING,
                LocalDateTime.now().plusMinutes(10),
                LocalDateTime.now(),
                "Test Movie",
                null,
                "A1, A2",
                2,
                "Test User",
                "test@example.com",
                1L,
                "Test Cinema",
                1L,
                "Room 1",
                LocalDateTime.now().plusHours(2),
                false,
                null,
                List.of()
        );

        when(bookingService.createBooking(anyLong(), anyLong(), anyList()))
                .thenReturn(mockResponse);

        BookingRequest request = new BookingRequest(1L, 1L, List.of(1L, 2L));

        mockMvc.perform(post("/bookings")
                        .with(user(createMockUserDetails()))
                        .with(csrf())
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(objectMapper.writeValueAsString(request)))
                .andExpect(status().isCreated())
                .andExpect(jsonPath("$.data.id").value(1L))
                .andExpect(jsonPath("$.data.booking_code").value("BC-TEST-001"));
    }

    @Test
    void createBooking_shouldReturn401_whenNotAuthenticated() throws Exception {
        BookingRequest request = new BookingRequest(1L, 1L, List.of(1L));

        mockMvc.perform(post("/bookings")
                        .with(csrf())
                        .contentType(MediaType.APPLICATION_JSON)
                        .content(objectMapper.writeValueAsString(request)))
                .andExpect(status().isUnauthorized());
    }
}
