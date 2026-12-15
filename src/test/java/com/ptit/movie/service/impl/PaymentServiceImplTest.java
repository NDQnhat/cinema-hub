package com.ptit.movie.service.impl;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.Payment;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.PaymentProvider;
import com.ptit.movie.entity.enums.PaymentStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ConflictException;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.repository.BookingDetailRepository;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.PaymentRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.repository.TicketRepository;
import com.ptit.movie.service.ComboService;
import com.ptit.movie.service.EmailService;
import com.ptit.movie.service.PromotionService;
import com.ptit.movie.service.SeatEventPublisher;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.test.util.ReflectionTestUtils;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.List;
import java.util.Map;
import java.util.Optional;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class PaymentServiceImplTest {

    @Mock
    private BookingRepository bookingRepository;
    @Mock
    private PaymentRepository paymentRepository;
    @Mock
    private BookingDetailRepository bookingDetailRepository;
    @Mock
    private TicketRepository ticketRepository;
    @Mock
    private ShowtimeSeatRepository showtimeSeatRepository;
    @Mock
    private SeatEventPublisher seatEventPublisher;
    @Mock
    private EmailService emailService;
    @Mock
    private SePayClient sePayClient;
    @Mock
    private PayOsClient payOsClient;
    @Mock
    private PromotionService promotionService;
    @Mock
    private ComboService comboService;

    private PaymentServiceImpl paymentService;

    @BeforeEach
    void setUp() {
        paymentService = new PaymentServiceImpl(
                bookingRepository,
                paymentRepository,
                bookingDetailRepository,
                ticketRepository,
                showtimeSeatRepository,
                seatEventPublisher,
                emailService,
                sePayClient,
                payOsClient,
                new ObjectMapper(),
                promotionService,
                comboService
        );
        ReflectionTestUtils.setField(paymentService, "payOsDefaultReturnUrl", "http://localhost:5173/payment/result");
        ReflectionTestUtils.setField(paymentService, "payOsDefaultCancelUrl", "http://localhost:5173/payment/result");
        ReflectionTestUtils.setField(paymentService, "ticketQrCheckinUrl", "http://localhost:8080/api/v1/staff/checkin");
    }

    @Test
    void handlePayOsWebhook_rejectsLateCallbackForExpiredBooking() {
        Booking expiredBooking = Booking.builder()
                .id(10L)
                .bookingCode("BOOK10")
                .finalAmount(BigDecimal.valueOf(100_000))
                .status(BookingStatus.EXPIRED)
                .build();
        Payment payment = Payment.builder()
                .id(1L)
                .booking(expiredBooking)
                .provider(PaymentProvider.VNPAY)
                .transactionCode("PAYOS_10")
                .amount(BigDecimal.valueOf(100_000))
                .status(PaymentStatus.PENDING)
                .build();

        Map<String, Object> data = Map.of("orderCode", 10L, "code", "00", "amount", 100_000);
        Map<String, Object> payload = Map.of("success", true, "signature", "valid-sig", "data", data);

        when(payOsClient.toMap(data)).thenReturn(data);
        when(payOsClient.isValidWebhookSignature(data, "valid-sig")).thenReturn(true);
        when(payOsClient.extractOrderCode(data)).thenReturn(10L);
        when(paymentRepository.findWithLockByTransactionCode("PAYOS_10")).thenReturn(Optional.of(payment));
        when(bookingRepository.findByIdWithLock(10L)).thenReturn(Optional.of(expiredBooking));

        assertThatThrownBy(() -> paymentService.handlePayOsWebhook(payload))
                .isInstanceOf(ConflictException.class)
                .hasMessageContaining("EXPIRED");

        assertThat(expiredBooking.getStatus()).isEqualTo(BookingStatus.EXPIRED);
        verify(ticketRepository, never()).save(any());
    }

    @Test
    void handlePayOsWebhook_rejectsUnderpaidWebhookAmount() {
        Booking booking = Booking.builder()
                .id(11L)
                .bookingCode("BOOK11")
                .finalAmount(BigDecimal.valueOf(250_000))
                .status(BookingStatus.PENDING)
                .build();
        Payment payment = Payment.builder()
                .id(2L)
                .booking(booking)
                .provider(PaymentProvider.VNPAY)
                .transactionCode("PAYOS_11")
                .amount(BigDecimal.valueOf(100_000))
                .status(PaymentStatus.PENDING)
                .build();

        Map<String, Object> data = Map.of("orderCode", 11L, "code", "00", "amount", 100_000);
        Map<String, Object> payload = Map.of("success", true, "signature", "valid-sig", "data", data);

        when(payOsClient.toMap(data)).thenReturn(data);
        when(payOsClient.isValidWebhookSignature(data, "valid-sig")).thenReturn(true);
        when(payOsClient.extractOrderCode(data)).thenReturn(11L);
        when(paymentRepository.findWithLockByTransactionCode("PAYOS_11")).thenReturn(Optional.of(payment));
        when(bookingRepository.findByIdWithLock(11L)).thenReturn(Optional.of(booking));

        assertThatThrownBy(() -> paymentService.handlePayOsWebhook(payload))
                .isInstanceOf(BusinessException.class)
                .hasMessageContaining("amount");

        assertThat(booking.getStatus()).isEqualTo(BookingStatus.PENDING);
    }

    @Test
    void initiatePayment_rejectsExternalOpenRedirectUrl() {
        User owner = User.builder().id(5L).build();
        Booking booking = Booking.builder()
                .id(12L)
                .user(owner)
                .finalAmount(BigDecimal.valueOf(100_000))
                .status(BookingStatus.PENDING)
                .expiresAt(LocalDateTime.now().plusMinutes(5))
                .build();

        when(bookingRepository.findByIdWithLock(12L)).thenReturn(Optional.of(booking));
        when(paymentRepository.findByTransactionCode("PAYOS_12")).thenReturn(Optional.empty());

        assertThatThrownBy(() -> paymentService.initiatePayment(12L, 5L, "https://evil.example.com/steal", null))
                .isInstanceOf(ForbiddenException.class)
                .hasMessageContaining("not allowed");

        verifyNoInteractions(payOsClient);
    }

    @Test
    void refundPayment_rollsBackPromotionAndRestoresComboStock() {
        Showtime futureShowtime = Showtime.builder().id(3L).startTime(LocalDateTime.now().plusDays(2)).build();
        Booking paidBooking = Booking.builder()
                .id(15L)
                .bookingCode("BOOK15")
                .showtime(futureShowtime)
                .status(BookingStatus.PAID)
                .build();
        Payment payment = Payment.builder()
                .id(5L)
                .booking(paidBooking)
                .provider(PaymentProvider.VNPAY)
                .amount(BigDecimal.valueOf(120_000))
                .status(PaymentStatus.SUCCESS)
                .build();

        when(paymentRepository.findWithLockById(5L)).thenReturn(Optional.of(payment));
        when(bookingRepository.findByIdWithLock(15L)).thenReturn(Optional.of(paidBooking));
        when(ticketRepository.findByBookingDetailBookingId(15L)).thenReturn(List.of());
        when(bookingDetailRepository.findByBookingId(15L)).thenReturn(List.of());
        when(paymentRepository.save(any(Payment.class))).thenAnswer(inv -> inv.getArgument(0));

        paymentService.refundPayment(5L, true, "Customer refund");

        assertThat(payment.getStatus()).isEqualTo(PaymentStatus.REFUNDED);
        assertThat(paidBooking.getStatus()).isEqualTo(BookingStatus.REFUNDED);
        verify(promotionService).rollbackPromotion(15L);
        verify(comboService).restoreConcessionStockForBooking(15L);
    }
}
