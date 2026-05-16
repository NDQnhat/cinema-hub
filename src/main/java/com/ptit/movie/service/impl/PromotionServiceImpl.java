package com.ptit.movie.service.impl;

import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.Promotion;
import com.ptit.movie.entity.enums.DiscountType;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.PromotionRepository;
import com.ptit.movie.service.PromotionService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.time.LocalDateTime;

@Service
@RequiredArgsConstructor
public class PromotionServiceImpl implements PromotionService {

    private final BookingRepository bookingRepository;
    private final PromotionRepository promotionRepository;

    // Áp dụng mã giảm giá vào đơn đặt vé — Optimistic Lock chống race condition trên usedCount
    @Override
    @Transactional
    public void applyPromotion(Long bookingId, String code) {
        Booking booking = bookingRepository.findById(bookingId)
                .orElseThrow(() -> new RuntimeException("Booking not found"));
        Promotion promotion = promotionRepository.findByCode(code)
                .orElseThrow(() -> new RuntimeException("Promotion not found"));

        if (!promotion.getIsActive() || LocalDateTime.now().isBefore(promotion.getStartTime()) || LocalDateTime.now().isAfter(promotion.getEndTime())) {
            throw new RuntimeException("Promotion is not valid");
        }

        if (promotion.getUsedCount() >= promotion.getUsageLimit()) {
            throw new RuntimeException("Promotion usage limit reached");
        }

        if (booking.getFinalAmount().compareTo(promotion.getMinOrderValue()) < 0) {
            throw new RuntimeException("Order value does not meet the minimum requirement");
        }

        BigDecimal discount = BigDecimal.ZERO;
        if (promotion.getDiscountType() == DiscountType.PERCENT) {
            discount = booking.getFinalAmount().multiply(promotion.getDiscountValue()).divide(BigDecimal.valueOf(100));
            if (promotion.getMaxDiscount() != null && discount.compareTo(promotion.getMaxDiscount()) > 0) {
                discount = promotion.getMaxDiscount();
            }
        } else {
            discount = promotion.getDiscountValue();
        }

        // Apply discount
        booking.setDiscountAmount(discount);
        booking.setFinalAmount(booking.getFinalAmount().subtract(discount));
        bookingRepository.save(booking);

        // Update used count (optimistic lock is triggered by @Version in entity)
        promotion.setUsedCount(promotion.getUsedCount() + 1);
        promotionRepository.save(promotion);
    }
}
