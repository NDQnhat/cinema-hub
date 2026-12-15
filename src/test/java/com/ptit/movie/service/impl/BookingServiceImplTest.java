package com.ptit.movie.service.impl;

import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.BookingDetail;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.Seat;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.entity.enums.ShowtimeStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.repository.BookingDetailRepository;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.PaymentRepository;
import com.ptit.movie.repository.ShowtimeRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.repository.TicketRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.ComboService;
import com.ptit.movie.service.PromotionService;
import com.ptit.movie.service.SeatEventPublisher;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import java.time.LocalDateTime;
import java.util.List;
import java.util.Optional;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyCollection;
import static org.mockito.ArgumentMatchers.anyList;
import static org.mockito.ArgumentMatchers.argThat;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class BookingServiceImplTest {

    @Mock
    private BookingRepository bookingRepository;

    @Mock
    private BookingDetailRepository bookingDetailRepository;

    @Mock
    private ShowtimeRepository showtimeRepository;

    @Mock
    private ShowtimeSeatRepository showtimeSeatRepository;

    @Mock
    private UserRepository userRepository;

    @Mock
    private PaymentRepository paymentRepository;

    @Mock
    private PromotionService promotionService;

    @Mock
    private ComboService comboService;

    @Mock
    private TicketRepository ticketRepository;

    @Mock
    private SeatEventPublisher seatEventPublisher;

    @Test
    void createBooking_shouldThrowBusinessException_whenSeatIdsEmpty() {
        BookingServiceImpl service = buildMinimalService();
        assertThatThrownBy(() -> service.createBooking(1L, 1L, List.of()))
                .isInstanceOf(BusinessException.class)
                .hasMessageContaining("seatIds");
    }

    @Test
    void createBooking_shouldThrowBusinessException_whenSeatIdsNull() {
        BookingServiceImpl service = buildMinimalService();
        assertThatThrownBy(() -> service.createBooking(1L, 1L, null))
                .isInstanceOf(BusinessException.class);
    }

    @Test
    void createBooking_shouldThrowBusinessException_whenShowtimeCancelled() {
        User user = new User();
        user.setId(1L);

        Showtime cancelledShowtime = Showtime.builder()
                .id(1L)
                .status(ShowtimeStatus.CANCELLED)
                .startTime(LocalDateTime.now().plusDays(1))
                .build();

        when(userRepository.findById(1L)).thenReturn(Optional.of(user));
        when(showtimeRepository.findById(1L)).thenReturn(Optional.of(cancelledShowtime));

        BookingServiceImpl service = buildService();

        assertThatThrownBy(() -> service.createBooking(1L, 1L, List.of(10L)))
                .isInstanceOf(BusinessException.class)
                .hasMessageContaining("Cannot book seats for this showtime status");
    }

    @Test
    void createBooking_shouldThrowBusinessException_whenShowtimeInPast() {
        User user = new User();
        user.setId(1L);

        Showtime pastShowtime = Showtime.builder()
                .id(1L)
                .status(ShowtimeStatus.SCHEDULED)
                .startTime(LocalDateTime.now().minusHours(2))
                .build();

        when(userRepository.findById(1L)).thenReturn(Optional.of(user));
        when(showtimeRepository.findById(1L)).thenReturn(Optional.of(pastShowtime));

        BookingServiceImpl service = buildService();

        assertThatThrownBy(() -> service.createBooking(1L, 1L, List.of(10L)))
                .isInstanceOf(BusinessException.class)
                .hasMessageContaining("past or ongoing showtime");
    }

    @Test
    void cancelBooking_shouldRollbackPromotionAndRestoreCombos_andReleaseSeats() {
        User user = new User();
        user.setId(1L);

        Booking booking = Booking.builder()
                .id(99L)
                .user(user)
                .status(BookingStatus.PENDING)
                .build();

        when(bookingRepository.findByIdWithLock(99L)).thenReturn(Optional.of(booking));
        when(ticketRepository.findByBookingDetailBookingId(99L)).thenReturn(List.of());
        when(paymentRepository.findByBookingId(99L)).thenReturn(List.of());
        when(bookingDetailRepository.findByBookingId(99L)).thenReturn(List.of());

        BookingServiceImpl service = buildService();

        service.cancelBooking(99L, 1L);

        verify(promotionService).rollbackPromotion(99L);
        verify(comboService).restoreConcessionStockForBooking(99L);
        verify(bookingRepository).save(argThat(b -> b.getStatus() == BookingStatus.CANCELLED));
    }

    @Test
    void cancelBooking_shouldNotOverwriteSeatOwnedByAnotherActiveBooking() {
        User user = new User();
        user.setId(1L);

        Showtime showtime = Showtime.builder().id(10L).build();
        Seat seatEntity = Seat.builder().id(501L).build();
        ShowtimeSeat showtimeSeat = ShowtimeSeat.builder()
                .id(77L)
                .showtime(showtime)
                .seat(seatEntity)
                .status(ShowtimeSeatStatus.BOOKED)
                .build();
        Booking booking = Booking.builder()
                .id(99L)
                .user(user)
                .status(BookingStatus.PENDING)
                .build();
        BookingDetail detail = BookingDetail.builder()
                .id(1L)
                .booking(booking)
                .showtimeSeat(showtimeSeat)
                .build();

        when(bookingRepository.findByIdWithLock(99L)).thenReturn(Optional.of(booking));
        when(ticketRepository.findByBookingDetailBookingId(99L)).thenReturn(List.of());
        when(paymentRepository.findByBookingId(99L)).thenReturn(List.of());
        when(bookingDetailRepository.findByBookingId(99L)).thenReturn(List.of(detail));
        when(showtimeSeatRepository.findWithLockByIdInOrderByIdAsc(List.of(77L))).thenReturn(List.of(showtimeSeat));
        when(bookingDetailRepository.existsActiveBookingForSeatExcludingBooking(eq(77L), eq(99L), anyCollection()))
                .thenReturn(true);

        BookingServiceImpl service = buildService();

        service.cancelBooking(99L, 1L);

        assertThat(showtimeSeat.getStatus()).isEqualTo(ShowtimeSeatStatus.BOOKED);
        verify(showtimeSeatRepository, never()).saveAll(anyList());
        verify(seatEventPublisher, never()).publish(anyLong(), anyLong(), any());
    }

    @Test
    void cancelBooking_shouldThrowForbiddenException_whenNotOwner() {
        User owner = new User();
        owner.setId(1L);

        Booking booking = Booking.builder()
                .id(99L)
                .user(owner)
                .status(BookingStatus.PENDING)
                .build();

        when(bookingRepository.findByIdWithLock(99L)).thenReturn(Optional.of(booking));

        BookingServiceImpl service = buildService();

        assertThatThrownBy(() -> service.cancelBooking(99L, 2L))
                .isInstanceOf(ForbiddenException.class);
    }

    @Test
    void cancelExpiredBookings_shouldExpireConfirmedBookingsByExpiresAt() {
        Booking confirmedExpired = Booking.builder()
                .id(50L)
                .status(BookingStatus.CONFIRMED)
                .expiresAt(LocalDateTime.now().minusMinutes(1))
                .build();

        when(bookingRepository.findByStatusInAndExpiresAtBefore(
                eq(List.of(BookingStatus.PENDING, BookingStatus.CONFIRMED)), any(LocalDateTime.class)))
                .thenReturn(List.of(confirmedExpired));
        when(bookingRepository.findByIdWithLock(50L)).thenReturn(Optional.of(confirmedExpired));
        when(ticketRepository.findByBookingDetailBookingId(50L)).thenReturn(List.of());
        when(paymentRepository.findByBookingId(50L)).thenReturn(List.of());
        when(bookingDetailRepository.findByBookingId(50L)).thenReturn(List.of());

        BookingServiceImpl service = buildService();
        service.cancelExpiredBookings();

        assertThat(confirmedExpired.getStatus()).isEqualTo(BookingStatus.EXPIRED);
        verify(promotionService).rollbackPromotion(50L);
        verify(comboService).restoreConcessionStockForBooking(50L);
    }

    private BookingServiceImpl buildService() {
        return new BookingServiceImpl(
                bookingRepository, bookingDetailRepository, showtimeRepository, userRepository,
                showtimeSeatRepository, paymentRepository, ticketRepository, null, null, null, null,
                seatEventPublisher, promotionService, comboService
        );
    }

    private BookingServiceImpl buildMinimalService() {
        return new BookingServiceImpl(
                null, null, null, null, null, null, null, null, null, null, null, null, null, null
        );
    }
}
