package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.PriceConfigRequest;
import com.ptit.movie.dto.response.PriceConfigResponse;
import com.ptit.movie.entity.PriceConfig;
import com.ptit.movie.entity.SeatType;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.PriceConfigRepository;
import com.ptit.movie.repository.SeatTypeRepository;
import com.ptit.movie.service.PriceConfigService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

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
        return mapToResponse(priceConfigRepository.save(config));
    }

    @Override
    @Transactional
    public PriceConfigResponse updatePriceConfig(Integer id, PriceConfigRequest request) {
        PriceConfig config = priceConfigRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Price config not found: " + id));
        applyRequest(config, request);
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
}

