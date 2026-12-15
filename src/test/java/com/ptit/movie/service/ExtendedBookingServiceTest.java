package com.ptit.movie.service;

import com.ptit.movie.dto.response.CinemaResponse;
import com.ptit.movie.entity.*;
import com.ptit.movie.entity.enums.*;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.repository.*;
import com.ptit.movie.service.impl.*;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.List;
import java.util.Optional;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
public class ExtendedBookingServiceTest {

    @Mock
    private CinemaRepository cinemaRepository;

    @Mock
    private ConcessionRepository concessionRepository;

    @Mock
    private BookingRepository bookingRepository;

    @Mock
    private BookingConcessionRepository bookingConcessionRepository;

    @Mock
    private RoomRepository roomRepository;

    @InjectMocks
    private CinemaServiceImpl cinemaService;

    @InjectMocks
    private ComboServiceImpl comboService;

    @Test
    void getNearbyCinemas_Success() {
        Cinema cinema = Cinema.builder()
                .id(1L)
                .name("CGV PTIT")
                .address("Km10 Nguyen Trai")
                .city("Ha Noi")
                .latitude(BigDecimal.valueOf(20.980))
                .longitude(BigDecimal.valueOf(105.789))
                .isActive(true)
                .build();

        Object[] row = new Object[]{cinema, 1.5};
        List<Object[]> rows = new java.util.ArrayList<>();
        rows.add(row);
        when(cinemaRepository.findNearbyCinemas(20.980, 105.789)).thenReturn(rows);
        List<Object[]> roomCountRows = new java.util.ArrayList<>();
        roomCountRows.add(new Object[]{1L, 2L});
        when(roomRepository.countActiveRoomsGroupedByCinema()).thenReturn(roomCountRows);

        List<CinemaResponse> response = cinemaService.getNearbyCinemas(20.980, 105.789, 5.0);

        assertNotNull(response);
        assertEquals(1, response.size());
        assertEquals("CGV PTIT", response.get(0).name());
        assertEquals(2, response.get(0).roomCount());
    }

    @Test
    void addComboToBooking_Success() {
        User owner = User.builder().id(10L).build();
        Booking booking = Booking.builder()
                .id(1L)
                .user(owner)
                .status(BookingStatus.PENDING)
                .expiresAt(LocalDateTime.now().plusMinutes(5))
                .subtotalTicket(BigDecimal.valueOf(100000))
                .subtotalFood(BigDecimal.ZERO)
                .finalAmount(BigDecimal.valueOf(100000))
                .build();

        Concession concession = Concession.builder()
                .id(1L)
                .name("Combo 1")
                .price(BigDecimal.valueOf(50000))
                .stock(10)
                .isActive(true)
                .build();

        when(bookingRepository.findByIdWithLock(1L)).thenReturn(Optional.of(booking));
        when(concessionRepository.findByIdWithLock(1L)).thenReturn(Optional.of(concession));
        when(concessionRepository.save(any(Concession.class))).thenReturn(concession);
        when(bookingConcessionRepository.save(any(BookingConcession.class))).thenReturn(null);
        when(bookingRepository.save(any(Booking.class))).thenReturn(booking);

        assertDoesNotThrow(() -> comboService.addComboToBooking(1L, 10L, 1L, 2));

        assertEquals(8, concession.getStock());
        assertEquals(BigDecimal.valueOf(100000), booking.getSubtotalFood());
        assertEquals(BigDecimal.valueOf(200000), booking.getFinalAmount());
    }

    @Test
    void addComboToBooking_OutOfStock() {
        Booking booking = Booking.builder()
                .id(1L)
                .status(BookingStatus.PENDING)
                .expiresAt(LocalDateTime.now().plusMinutes(5))
                .build();
        Concession concession = Concession.builder()
                .id(1L)
                .name("Combo 1")
                .price(BigDecimal.valueOf(50000))
                .stock(1)
                .isActive(true)
                .build();

        when(bookingRepository.findByIdWithLock(1L)).thenReturn(Optional.of(booking));
        when(concessionRepository.findByIdWithLock(1L)).thenReturn(Optional.of(concession));

        Exception exception = assertThrows(BusinessException.class, () -> comboService.addComboToBooking(1L, 1L, 2));
        assertTrue(exception.getMessage().contains("Combo hết hàng"));
    }

    @Test
    void addComboToBooking_RejectsNonOwner_IDOR() {
        User owner = User.builder().id(10L).build();
        Booking booking = Booking.builder()
                .id(1L)
                .user(owner)
                .status(BookingStatus.PENDING)
                .expiresAt(LocalDateTime.now().plusMinutes(5))
                .build();
        when(bookingRepository.findByIdWithLock(1L)).thenReturn(Optional.of(booking));

        assertThrows(ForbiddenException.class, () -> comboService.addComboToBooking(1L, 999L, 1L, 1));
        verify(concessionRepository, never()).findByIdWithLock(anyLong());
    }

    @Test
    void addComboToBooking_RejectsNegativeQuantity() {
        assertThrows(BusinessException.class, () -> comboService.addComboToBooking(1L, 10L, 1L, -5));
        verifyNoInteractions(bookingRepository);
    }

    @Test
    void addComboToBooking_RejectsPaidBooking() {
        User owner = User.builder().id(10L).build();
        Booking booking = Booking.builder()
                .id(1L)
                .user(owner)
                .status(BookingStatus.PAID)
                .build();
        when(bookingRepository.findByIdWithLock(1L)).thenReturn(Optional.of(booking));

        assertThrows(BusinessException.class, () -> comboService.addComboToBooking(1L, 10L, 1L, 1));
    }

    @Test
    void restoreConcessionStockForBooking_RestoresStockAndDeletesItems() {
        Concession concession = Concession.builder().id(5L).stock(3).build();
        BookingConcession item = BookingConcession.builder().id(1L).concession(concession).quantity(2).build();

        when(bookingConcessionRepository.findByBookingId(1L)).thenReturn(List.of(item));
        when(concessionRepository.findByIdWithLock(5L)).thenReturn(Optional.of(concession));

        comboService.restoreConcessionStockForBooking(1L);

        assertEquals(5, concession.getStock());
        verify(concessionRepository).save(concession);
        verify(bookingConcessionRepository).deleteAll(List.of(item));
    }
}
