package com.ptit.movie.service;

import com.ptit.movie.dto.request.ConcessionRequest;
import com.ptit.movie.dto.request.ConcessionStockUpdateRequest;
import com.ptit.movie.dto.response.ConcessionResponse;

import java.util.List;

public interface ComboService {
    List<ConcessionResponse> getCombos();
    List<ConcessionResponse> getAllCombosAdmin();
    ConcessionResponse createCombo(ConcessionRequest request);
    ConcessionResponse updateCombo(Long id, ConcessionRequest request);
    ConcessionResponse updateComboStock(Long id, ConcessionStockUpdateRequest request);
    /**
     * Deletes an unused combo, or soft-deactivates it when referenced by existing bookings.
     *
     * @return {@code true} if hard-deleted, {@code false} if soft-deactivated
     */
    boolean deleteCombo(Long id);
    void addComboToBooking(Long bookingId, Long concessionId, Integer quantity);
    void addComboToBooking(Long bookingId, Long userId, Long concessionId, Integer quantity);
    void restoreConcessionStockForBooking(Long bookingId);
}
