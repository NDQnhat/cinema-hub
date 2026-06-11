package com.ptit.movie.service;

import com.ptit.movie.entity.*;
import com.ptit.movie.entity.enums.*;
import com.ptit.movie.repository.PriceConfigRepository;
import com.ptit.movie.service.impl.PriceConfigServiceImpl;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.Optional;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.mockito.Mockito.when;

@ExtendWith(MockitoExtension.class)
public class PriceConfigServiceTest {

    @Mock
    private PriceConfigRepository priceConfigRepository;

    @InjectMocks
    private PriceConfigServiceImpl priceConfigService;

    @Test
    void calculateSeatPrice_WeekdayMorning_StandardSeat() {
        // Monday 9:00 AM (Weekday)
        LocalDateTime startTime = LocalDateTime.of(2026, 6, 15, 9, 0);
        Showtime showtime = Showtime.builder()
                .startTime(startTime)
                .basePrice(BigDecimal.valueOf(80000))
                .room(Room.builder().roomType("2D").build())
                .build();

        SeatType seatType = SeatType.builder()
                .id(1L)
                .name("STANDARD")
                .extraPrice(BigDecimal.ZERO)
                .build();

        Seat seat = Seat.builder()
                .seatType(seatType)
                .build();

        when(priceConfigRepository.findByDayTypeAndTimeSlotAndSeatTypeAndHallType(
                PriceDayType.WEEKDAY, TimeSlot.MORNING, seatType, HallType.TWO_D
        )).thenReturn(Optional.empty()); // No surcharge configured

        BigDecimal price = priceConfigService.calculateSeatPrice(showtime, seat);

        assertEquals(BigDecimal.valueOf(80000), price);
    }

    @Test
    void calculateSeatPrice_WeekendEvening_VipSeat() {
        // Saturday 7:00 PM (Weekend, Evening)
        LocalDateTime startTime = LocalDateTime.of(2026, 6, 20, 19, 0);
        Showtime showtime = Showtime.builder()
                .startTime(startTime)
                .basePrice(BigDecimal.valueOf(80000))
                .room(Room.builder().roomType("IMAX").build())
                .build();

        SeatType seatType = SeatType.builder()
                .id(2L)
                .name("VIP")
                .extraPrice(BigDecimal.valueOf(15000))
                .build();

        Seat seat = Seat.builder()
                .seatType(seatType)
                .build();

        PriceConfig priceConfig = PriceConfig.builder()
                .surchargeAmount(BigDecimal.valueOf(25000))
                .build();

        when(priceConfigRepository.findByDayTypeAndTimeSlotAndSeatTypeAndHallType(
                PriceDayType.WEEKEND, TimeSlot.EVENING, seatType, HallType.IMAX
        )).thenReturn(Optional.of(priceConfig));

        BigDecimal price = priceConfigService.calculateSeatPrice(showtime, seat);

        // 80,000 (base) + 25,000 (surcharge) + 15,000 (extra price) = 120,000
        assertEquals(BigDecimal.valueOf(120000), price);
    }
}
