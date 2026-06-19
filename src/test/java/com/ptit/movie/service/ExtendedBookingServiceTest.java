package com.ptit.movie.service;

import com.ptit.movie.dto.response.CinemaResponse;
import com.ptit.movie.entity.*;
import com.ptit.movie.entity.enums.*;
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

        Object[] row = new Object[]{cinema, 1.5}; // cinema and distance
        List<Object[]> rows = new java.util.ArrayList<>();
        rows.add(row);
        when(cinemaRepository.findNearbyCinemas(20.980, 105.789)).thenReturn(rows);
        when(roomRepository.countByCinemaIdAndIsDeletedFalse(1L)).thenReturn(2L);

        List<CinemaResponse> response = cinemaService.getNearbyCinemas(20.980, 105.789, 5.0);

        assertNotNull(response);
        assertEquals(1, response.size());
        assertEquals("CGV PTIT", response.get(0).name());
    }

    @Test
    void addComboToBooking_Success() {
        Booking booking = Booking.builder()
                .id(1L)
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

        when(bookingRepository.findById(1L)).thenReturn(Optional.of(booking));
        when(concessionRepository.findByIdWithLock(1L)).thenReturn(Optional.of(concession));
        when(concessionRepository.save(any(Concession.class))).thenReturn(concession);
        when(bookingConcessionRepository.save(any(BookingConcession.class))).thenReturn(null);
        when(bookingRepository.save(any(Booking.class))).thenReturn(booking);

        assertDoesNotThrow(() -> comboService.addComboToBooking(1L, 1L, 2));

        assertEquals(8, concession.getStock());
        assertEquals(BigDecimal.valueOf(100000), booking.getSubtotalFood());
        assertEquals(BigDecimal.valueOf(200000), booking.getFinalAmount());
    }

    @Test
    void addComboToBooking_OutOfStock() {
        Concession concession = Concession.builder()
                .id(1L)
                .name("Combo 1")
                .price(BigDecimal.valueOf(50000))
                .stock(1)
                .isActive(true)
                .build();

        when(bookingRepository.findById(1L)).thenReturn(Optional.of(new Booking()));
        when(concessionRepository.findByIdWithLock(1L)).thenReturn(Optional.of(concession));

        Exception exception = assertThrows(RuntimeException.class, () -> comboService.addComboToBooking(1L, 1L, 2));
        assertTrue(exception.getMessage().contains("Combo hết hàng"));
    }
}
