package com.ptit.movie.service;

import com.ptit.movie.dto.request.PriceConfigRequest;
import com.ptit.movie.dto.response.PriceConfigResponse;

import java.util.List;

public interface PriceConfigService {
    List<PriceConfigResponse> getAllPriceConfigs();
    PriceConfigResponse getPriceConfigById(Integer id);
    PriceConfigResponse createPriceConfig(PriceConfigRequest request);
    PriceConfigResponse updatePriceConfig(Integer id, PriceConfigRequest request);
    void deletePriceConfig(Integer id);
    java.math.BigDecimal calculateSeatPrice(com.ptit.movie.entity.Showtime showtime, com.ptit.movie.entity.Seat seat);
}

