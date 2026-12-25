package com.ptit.movie.controller.staff;

import com.ptit.movie.dto.request.BookingRequest;
import com.ptit.movie.dto.request.BookingStatusUpdateRequest;
import com.ptit.movie.dto.request.PaymentRequest;
import com.ptit.movie.dto.request.UserRequest;
import com.ptit.movie.dto.response.BookingResponse;
import com.ptit.movie.dto.response.UserResponse;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.PaymentStatus;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.service.BookingService;
import com.ptit.movie.service.ComboService;
import com.ptit.movie.service.PaymentService;
import com.ptit.movie.service.UserService;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.ArgumentCaptor;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.test.util.ReflectionTestUtils;
import org.springframework.web.bind.annotation.PostMapping;

import java.lang.reflect.Method;
import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.List;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class StaffPortalSecurityTest {

    @Mock
    private PaymentService paymentService;
    @Mock
    private BookingService bookingService;
    @Mock
    private UserService userService;
    @Mock
    private ComboService comboService;

    @InjectMocks
    private StaffPaymentController staffPaymentController;
    @InjectMocks
    private StaffBookingController staffBookingController;
    @InjectMocks
    private StaffUserController staffUserController;

    @Test
    void staffPaymentController_exposesNoRefundEndpointAndBlocksRefundStatus() {
        for (Method m : StaffPaymentController.class.getDeclaredMethods()) {
            PostMapping post = m.getAnnotation(PostMapping.class);
            if (post != null) {
                for (String path : post.value()) {
                    assertFalse(path.contains("refund"), "StaffPaymentController must not expose refund route");
                }
            }
            assertNotEquals("refundPayment", m.getName());
        }

        PaymentRequest refundAttempt = new PaymentRequest(null, null, null, null, PaymentStatus.REFUNDED, null, null);
        assertThrows(ForbiddenException.class, () -> staffPaymentController.updatePayment(1L, refundAttempt));
        verifyNoInteractions(paymentService);
    }

    @Test
    void staffBookingController_blocksRefundStatusUpdate_andSupportsWalkInAndCombos() {
        assertThrows(ForbiddenException.class,
                () -> staffBookingController.updateBookingStatus(10L, new BookingStatusUpdateRequest(BookingStatus.REFUNDED)));

        ReflectionTestUtils.setField(staffBookingController, "userService", userService);
        ReflectionTestUtils.setField(staffBookingController, "comboService", comboService);

        UserResponse walkIn = new UserResponse(77L, "walkin@cinemahub.local", null, "Khách vãng lai",
                null, null, null, 2, true, null, null, LocalDateTime.now(), LocalDateTime.now());
        when(userService.getOrCreateWalkInCustomer()).thenReturn(walkIn);

        BookingResponse booking = new BookingResponse(
                500L, "BK500", 77L, 1L,
                new BigDecimal("90000"), BigDecimal.ZERO, BigDecimal.ZERO, new BigDecimal("90000"),
                BookingStatus.PENDING, LocalDateTime.now().plusMinutes(10), LocalDateTime.now(),
                10L, "Movie", null, "A1", 1,
                "Khách vãng lai", "walkin@cinemahub.local",
                1L, "Cinema", 1L, "Room", LocalDateTime.now().plusHours(3),
                false, null, List.of(), List.of()
        );
        when(bookingService.createBooking(77L, 1L, List.of(10L))).thenReturn(booking);
        when(bookingService.getBookingById(500L)).thenReturn(booking);

        var createdResp = staffBookingController.createBooking(new BookingRequest(null, 1L, List.of(10L)));
        assertEquals(500L, createdResp.getBody().getData().id());

        staffBookingController.addComboToBooking(500L, 3L, 2);
        verify(comboService).addComboToBooking(500L, 3L, 2);
    }

    @Test
    void staffUserController_sanitizesRoleIdToPreventPrivilegeEscalation() {
        UserRequest maliciousAdminReq = new UserRequest(
                "newcustomer@test.com", "0901112222", null, "Khách Mới", null, null, null, 1, false);
        UserResponse created = new UserResponse(88L, "newcustomer@test.com", "0901112222", "Khách Mới",
                null, null, null, 2, true, null, null, LocalDateTime.now(), LocalDateTime.now());
        when(userService.createUser(any(UserRequest.class))).thenReturn(created);

        staffUserController.createUser(maliciousAdminReq);

        ArgumentCaptor<UserRequest> captor = ArgumentCaptor.forClass(UserRequest.class);
        verify(userService).createUser(captor.capture());
        assertNull(captor.getValue().roleId(), "Staff cannot pass an elevated roleId");
        assertTrue(Boolean.TRUE.equals(captor.getValue().isActive()));
        assertNotNull(captor.getValue().password());
        assertFalse(captor.getValue().password().isBlank());
    }
}
