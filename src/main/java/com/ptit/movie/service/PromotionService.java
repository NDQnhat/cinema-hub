package com.ptit.movie.service;

import com.ptit.movie.dto.request.PromotionRequest;
import com.ptit.movie.dto.response.PromotionResponse;

import java.util.List;

public interface PromotionService {
    void applyPromotion(Long bookingId, String code);
    void applyPromotion(Long bookingId, Long userId, String code);
    List<PromotionResponse> getAllPromotions();
    PromotionResponse getPromotionById(Long id);
    PromotionResponse createPromotion(PromotionRequest request);
    PromotionResponse updatePromotion(Long id, PromotionRequest request);
    void deletePromotion(Long id);
    void saveUserPromotion(Long userId, String promoCode);
    List<String> getUserPromotions(Long userId);
}
