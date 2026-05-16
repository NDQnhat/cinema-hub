package com.ptit.movie.service;

public interface PromotionService {
    void applyPromotion(Long bookingId, String code);
}
