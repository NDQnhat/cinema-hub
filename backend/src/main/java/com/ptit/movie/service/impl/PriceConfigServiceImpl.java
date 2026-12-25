package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.PriceConfigRequest;
import com.ptit.movie.dto.response.PriceConfigResponse;
import com.ptit.movie.entity.PriceConfig;
import com.ptit.movie.entity.SeatType;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.PriceConfigRepository;
import com.ptit.movie.repository.SeatTypeRepository;
import com.ptit.movie.service.PriceConfigService;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.Seat;
import com.ptit.movie.entity.enums.PriceDayType;
import com.ptit.movie.entity.enums.TimeSlot;
import com.ptit.movie.entity.enums.HallType;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ConflictException;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.List;

@Service
@RequiredArgsConstructor
public class PriceConfigServiceImpl implements PriceConfigService {

    private final PriceConfigRepository priceConfigRepository;
    private final SeatTypeRepository seatTypeRepository;

    @Override
    @Transactional(readOnly = true)
    public List<PriceConfigResponse> getAllPriceConfigs() {
        return priceConfigRepository.findAll().stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional(readOnly = true)
    public PriceConfigResponse getPriceConfigById(Integer id) {
        PriceConfig config = priceConfigRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Price config not found: " + id));
        return mapToResponse(config);
    }

    @Override
    @Transactional
    public PriceConfigResponse createPriceConfig(PriceConfigRequest request) {
        PriceConfig config = new PriceConfig();
        applyRequest(config, request);
        validateConfig(config, null);
        return mapToResponse(priceConfigRepository.save(config));
    }

    @Override
    @Transactional
    public PriceConfigResponse updatePriceConfig(Integer id, PriceConfigRequest request) {
        PriceConfig config = priceConfigRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Price config not found: " + id));
        applyRequest(config, request);
        validateConfig(config, id);
        return mapToResponse(priceConfigRepository.save(config));
    }

    @Override
    @Transactional
    public void deletePriceConfig(Integer id) {
        PriceConfig config = priceConfigRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Price config not found: " + id));
        priceConfigRepository.delete(config);
    }

    private void applyRequest(PriceConfig config, PriceConfigRequest request) {
        if (request.dayType() != null) {
            config.setDayType(request.dayType());
        }
        if (request.timeSlot() != null) {
            config.setTimeSlot(request.timeSlot());
        }
        if (request.seatTypeId() != null) {
            SeatType seatType = seatTypeRepository.findById(request.seatTypeId())
                    .orElseThrow(() -> new ResourceNotFoundException("Seat type not found: " + request.seatTypeId()));
            config.setSeatType(seatType);
        }
        if (request.hallType() != null) {
            config.setHallType(request.hallType());
        }
        if (request.surchargeAmount() != null) {
            config.setSurchargeAmount(request.surchargeAmount());
        }
    }

    private void validateConfig(PriceConfig config, Integer currentId) {
        if (config.getDayType() == null || config.getTimeSlot() == null
                || config.getSeatType() == null || config.getHallType() == null) {
            throw new BusinessException("dayType, timeSlot, seatTypeId and hallType are required");
        }
        if (config.getSurchargeAmount() == null) {
            config.setSurchargeAmount(BigDecimal.ZERO);
        }
        if (config.getSurchargeAmount().compareTo(BigDecimal.ZERO) < 0) {
            throw new BusinessException("surchargeAmount must be greater than or equal to 0");
        }

        boolean duplicate = currentId == null
                ? priceConfigRepository.existsByDayTypeAndTimeSlotAndSeatType_IdAndHallType(
                        config.getDayType(), config.getTimeSlot(), config.getSeatType().getId(), config.getHallType())
                : priceConfigRepository.existsByDayTypeAndTimeSlotAndSeatType_IdAndHallTypeAndIdNot(
                        config.getDayType(), config.getTimeSlot(), config.getSeatType().getId(), config.getHallType(), currentId);
        if (duplicate) {
            throw new ConflictException("Price config already exists for this day type, time slot, seat type and hall type");
        }
    }

    private PriceConfigResponse mapToResponse(PriceConfig config) {
        return new PriceConfigResponse(
                config.getId(),
                config.getDayType(),
                config.getTimeSlot(),
                config.getSeatType() != null ? config.getSeatType().getId() : null,
                config.getHallType(),
                config.getSurchargeAmount()
        );
    }

    @Override
    @Transactional(readOnly = true)
    public BigDecimal calculateSeatPrice(Showtime showtime, Seat seat) {
        if (showtime == null || seat == null) {
            return BigDecimal.ZERO;
        }

        LocalDateTime startTime = showtime.getStartTime();
        PriceDayType dayType = PriceDayType.WEEKDAY;
        if (startTime.getDayOfWeek() == java.time.DayOfWeek.SATURDAY || startTime.getDayOfWeek() == java.time.DayOfWeek.SUNDAY) {
            dayType = PriceDayType.WEEKEND;
        }

        int hour = startTime.getHour();
        TimeSlot timeSlot = TimeSlot.MORNING;
        if (hour >= 12 && hour < 18) {
            timeSlot = TimeSlot.AFTERNOON;
        } else if (hour >= 18 && hour < 23) {
            timeSlot = TimeSlot.EVENING;
        } else if (hour >= 23 || hour < 6) {
            timeSlot = TimeSlot.NIGHT;
        }

        HallType hallType = HallType.TWO_D;
        if (showtime.getRoom() != null && showtime.getRoom().getRoomType() != null) {
            try {
                hallType = HallType.fromDbValue(showtime.getRoom().getRoomType());
            } catch (Exception e) {
                // Ignore conversion exception, default to TWO_D
            }
        }

        BigDecimal basePrice = showtime.getBasePrice() != null ? showtime.getBasePrice() : BigDecimal.ZERO;
        BigDecimal surcharge = priceConfigRepository.findByDayTypeAndTimeSlotAndSeatTypeAndHallType(
                dayType, timeSlot, seat.getSeatType(), hallType
        ).map(PriceConfig::getSurchargeAmount).orElse(BigDecimal.ZERO);
        if (surcharge == null) {
            surcharge = BigDecimal.ZERO;
        }

        BigDecimal seatExtra = (seat.getSeatType() != null && seat.getSeatType().getExtraPrice() != null) ?
                seat.getSeatType().getExtraPrice() : BigDecimal.ZERO;

        return basePrice.add(surcharge).add(seatExtra);
    }
}

