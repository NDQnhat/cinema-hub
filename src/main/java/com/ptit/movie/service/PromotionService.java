package com.ptit.movie.service;

import com.ptit.movie.dto.request.PromotionRequest;
import com.ptit.movie.dto.response.PromotionApplyResponse;
import com.ptit.movie.dto.response.PromotionResponse;

import java.util.List;

public interface PromotionService {
    void applyPromotion(Long bookingId, String code);
    void applyPromotion(Long bookingId, Long userId, String code);
    PromotionApplyResponse applyPromotionWithDetails(Long bookingId, Long userId, String code);
    void rollbackPromotion(Long bookingId);
    List<PromotionResponse> getAllPromotions();
    List<PromotionResponse> getPublicPromotions();
    PromotionResponse getPromotionById(Long id);
    PromotionResponse createPromotion(PromotionRequest request);
    PromotionResponse updatePromotion(Long id, PromotionRequest request);
    void deletePromotion(Long id);
    void saveUserPromotion(Long userId, String promoCode);
    List<String> getUserPromotions(Long userId);
}
