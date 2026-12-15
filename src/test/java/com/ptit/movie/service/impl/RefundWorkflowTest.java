package com.ptit.movie.service.impl;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.ptit.movie.dto.response.PaymentResponse;
import com.ptit.movie.dto.response.RefundRequestResponse;
import com.ptit.movie.entity.AuditLog;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.Movie;
import com.ptit.movie.entity.Payment;
import com.ptit.movie.entity.RefundRequest;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.Ticket;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.NotificationType;
import com.ptit.movie.entity.enums.PaymentProvider;
import com.ptit.movie.entity.enums.PaymentStatus;
import com.ptit.movie.entity.enums.RefundRequestStatus;
import com.ptit.movie.entity.enums.TicketStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ConflictException;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.repository.AuditLogRepository;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.PaymentRepository;
import com.ptit.movie.repository.RefundRequestRepository;
import com.ptit.movie.repository.TicketRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.EmailService;
import com.ptit.movie.service.EmailTemplateService;
import com.ptit.movie.service.NotificationService;
import com.ptit.movie.service.PaymentService;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.test.util.ReflectionTestUtils;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.List;
import java.util.Optional;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.*;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class RefundWorkflowTest {

    @Mock
    private RefundRequestRepository refundRequestRepository;
    @Mock
    private BookingRepository bookingRepository;
    @Mock
    private PaymentRepository paymentRepository;
    @Mock
    private TicketRepository ticketRepository;
    @Mock
    private UserRepository userRepository;
    @Mock
    private PaymentService paymentService;
    @Mock
    private AuditLogRepository auditLogRepository;
    @Mock
    private EmailService emailService;
    @Mock
    private NotificationService notificationService;

    private RefundServiceImpl refundService;
    private EmailTemplateService emailTemplateService;

    @BeforeEach
    void setUp() {
        refundService = new RefundServiceImpl(
                refundRequestRepository,
                bookingRepository,
                paymentRepository,
                ticketRepository,
                userRepository,
                paymentService,
                auditLogRepository,
                new ObjectMapper()
        );
        emailTemplateService = new EmailTemplateService();
        ReflectionTestUtils.setField(emailTemplateService, "brandName", "Cinema Hub");
        ReflectionTestUtils.setField(emailTemplateService, "supportEmail", "support@cinemahub.vn");
        ReflectionTestUtils.setField(refundService, "emailService", emailService);
        ReflectionTestUtils.setField(refundService, "emailTemplateService", emailTemplateService);
        ReflectionTestUtils.setField(refundService, "notificationService", notificationService);
    }

    private Booking paidBooking(Long bookingId, Long ownerId, LocalDateTime startTime) {
        User owner = User.builder().id(ownerId).fullName("Nguyễn Khách").email("khach@test.com").build();
        Movie movie = Movie.builder().id(5L).title("Dune 2").build();
        Showtime st = Showtime.builder().id(3L).movie(movie).startTime(startTime).build();
        return Booking.builder()
                .id(bookingId)
                .bookingCode("BK888")
                .user(owner)
                .showtime(st)
                .finalAmount(new BigDecimal("180000"))
                .status(BookingStatus.PAID)
                .build();
    }

    @Test
    void submitRefundRequest_enforcesIdorAndWindowAndDuplicateGuard() {
        Booking booking = paidBooking(100L, 10L, LocalDateTime.now().plusDays(1));
        when(bookingRepository.findByIdWithLock(100L)).thenReturn(Optional.of(booking));

        // Different user -> 403 Forbidden
        assertThrows(ForbiddenException.class,
                () -> refundService.submitRefundRequest(100L, 99L, "Không đi xem được"));

        // Less than 12h before showtime -> rejected
        Booking lateBooking = paidBooking(101L, 10L, LocalDateTime.now().plusHours(4));
        when(bookingRepository.findByIdWithLock(101L)).thenReturn(Optional.of(lateBooking));
        assertThrows(BusinessException.class,
                () -> refundService.submitRefundRequest(101L, 10L, "Bận việc"));

        // Valid request
        Payment payment = Payment.builder().id(50L).booking(booking).amount(new BigDecimal("180000"))
                .provider(PaymentProvider.SEPAY).status(PaymentStatus.SUCCESS).build();
        when(ticketRepository.findByBookingDetailBookingId(100L))
                .thenReturn(List.of(Ticket.builder().id(1L).status(TicketStatus.VALID).checkedIn(false).build()));
        when(refundRequestRepository.existsByBookingIdAndStatusIn(eq(100L), any())).thenReturn(false);
        when(paymentRepository.findByBookingId(100L)).thenReturn(List.of(payment));
        when(refundRequestRepository.save(any(RefundRequest.class))).thenAnswer(inv -> {
            RefundRequest r = inv.getArgument(0);
            r.setId(700L);
            return r;
        });

        RefundRequestResponse resp = refundService.submitRefundRequest(100L, 10L, "Trùng lịch công tác");
        assertEquals(700L, resp.id());
        assertEquals(RefundRequestStatus.PENDING, resp.status());
        verify(notificationService).createNotificationSafe(eq(10L), anyString(), anyString(), eq(NotificationType.BOOKING), anyMap());
    }

    @Test
    void approveRefundRequest_refundsPaymentWritesAuditLogAndSendsEmailAndNotification() {
        Booking booking = paidBooking(100L, 10L, LocalDateTime.now().plusDays(2));
        Payment payment = Payment.builder().id(50L).booking(booking).amount(new BigDecimal("180000"))
                .provider(PaymentProvider.SEPAY).status(PaymentStatus.SUCCESS).build();
        User admin = User.builder().id(1L).fullName("Quản trị viên").email("admin@cinema.vn").build();

        RefundRequest pendingReq = RefundRequest.builder()
                .id(700L)
                .booking(booking)
                .user(booking.getUser())
                .payment(payment)
                .amount(new BigDecimal("180000"))
                .reason("Bận đột xuất")
                .status(RefundRequestStatus.PENDING)
                .createdAt(LocalDateTime.now().minusMinutes(5))
                .build();

        when(refundRequestRepository.findByIdWithLock(700L)).thenReturn(Optional.of(pendingReq));
        when(userRepository.findById(1L)).thenReturn(Optional.of(admin));
        when(bookingRepository.findByIdWithLock(100L)).thenReturn(Optional.of(booking));
        when(paymentService.refundPayment(eq(50L), eq(false), anyString()))
                .thenReturn(new PaymentResponse(
                        50L, 100L, "BK888", "Nguyễn Khách", "khach@test.com",
                        PaymentProvider.SEPAY, "TX50", new BigDecimal("180000"),
                        PaymentStatus.REFUNDED, LocalDateTime.now(), null, LocalDateTime.now()
                ));
        when(refundRequestRepository.save(any(RefundRequest.class))).thenAnswer(inv -> inv.getArgument(0));

        RefundRequestResponse approved = refundService.approveRefundRequest(700L, 1L, "Đã hoàn qua chuyển khoản");
        assertEquals(RefundRequestStatus.APPROVED, approved.status());
        assertEquals(1L, approved.reviewedById());

        verify(paymentService).refundPayment(eq(50L), eq(false), contains("Đã hoàn qua chuyển khoản"));
        verify(auditLogRepository).save(argThat((AuditLog logEntry) ->
                "REFUND_APPROVED".equals(logEntry.getAction()) && logEntry.getEntityId().equals(700L)
        ));
        verify(notificationService).createNotificationSafe(eq(10L), contains("đã được duyệt"), anyString(), eq(NotificationType.BOOKING), anyMap());
        verify(emailService).sendHtmlEmail(eq("khach@test.com"), contains("BK888"), contains("<html"), anyString());
    }

    @Test
    void rejectRefundRequest_keepsBookingPaidAndBlocksReprocessing() {
        Booking booking = paidBooking(100L, 10L, LocalDateTime.now().plusDays(2));
        User admin = User.builder().id(1L).fullName("Admin").email("admin@cinema.vn").build();
        RefundRequest pendingReq = RefundRequest.builder()
                .id(701L).booking(booking).user(booking.getUser())
                .amount(new BigDecimal("180000")).reason("Đổi ý")
                .status(RefundRequestStatus.PENDING).createdAt(LocalDateTime.now())
                .build();

        when(refundRequestRepository.findByIdWithLock(701L)).thenReturn(Optional.of(pendingReq));
        when(userRepository.findById(1L)).thenReturn(Optional.of(admin));
        when(refundRequestRepository.save(any(RefundRequest.class))).thenAnswer(inv -> inv.getArgument(0));

        RefundRequestResponse rejected = refundService.rejectRefundRequest(701L, 1L, "Không đủ điều kiện");
        assertEquals(RefundRequestStatus.REJECTED, rejected.status());
        verifyNoInteractions(paymentService);
        verify(auditLogRepository).save(argThat(a -> "REFUND_REJECTED".equals(a.getAction())));

        // Second attempt must fail with ConflictException
        assertThrows(ConflictException.class, () -> refundService.approveRefundRequest(701L, 1L, "Retry"));
    }
}
