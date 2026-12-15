package com.ptit.movie.service;

import com.ptit.movie.dto.response.ConcessionResponse;

import java.util.List;

public interface ComboService {
    List<ConcessionResponse> getCombos();
    void addComboToBooking(Long bookingId, Long concessionId, Integer quantity);
    void addComboToBooking(Long bookingId, Long userId, Long concessionId, Integer quantity);
    void restoreConcessionStockForBooking(Long bookingId);
}
