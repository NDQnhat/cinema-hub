package com.ptit.movie.repository;

import com.ptit.movie.entity.PriceConfig;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import com.ptit.movie.entity.SeatType;
import com.ptit.movie.entity.enums.HallType;
import com.ptit.movie.entity.enums.PriceDayType;
import com.ptit.movie.entity.enums.TimeSlot;
import java.util.Optional;

@Repository
public interface PriceConfigRepository extends JpaRepository<PriceConfig, Integer> {
    Optional<PriceConfig> findByDayTypeAndTimeSlotAndSeatTypeAndHallType(
            PriceDayType dayType, TimeSlot timeSlot, SeatType seatType, HallType hallType
    );

    boolean existsByDayTypeAndTimeSlotAndSeatType_IdAndHallType(
            PriceDayType dayType, TimeSlot timeSlot, Long seatTypeId, HallType hallType
    );

    boolean existsByDayTypeAndTimeSlotAndSeatType_IdAndHallTypeAndIdNot(
            PriceDayType dayType, TimeSlot timeSlot, Long seatTypeId, HallType hallType, Integer id
    );
}

