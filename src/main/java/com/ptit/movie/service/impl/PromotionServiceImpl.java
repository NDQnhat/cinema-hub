package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.PromotionRequest;
import com.ptit.movie.dto.response.PromotionResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.Promotion;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.DiscountType;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.PromotionRepository;
import com.ptit.movie.service.PromotionService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.math.RoundingMode;
import java.time.LocalDateTime;
import java.util.List;

@Service
@RequiredArgsConstructor
public class PromotionServiceImpl implements PromotionService {

    private final BookingRepository bookingRepository;
    private final PromotionRepository promotionRepository;

    // Áp dụng mã giảm giá vào đơn đặt vé — Optimistic Lock chống race condition trên usedCount
    @Override
    @Transactional
    public void applyPromotion(Long bookingId, String code) {
        applyPromotionInternal(bookingId, null, code);
    }

    @Override
    @Transactional
    public void applyPromotion(Long bookingId, Long userId, String code) {
        applyPromotionInternal(bookingId, userId, code);
    }

    private void applyPromotionInternal(Long bookingId, Long userId, String code) {
        Booking booking = bookingRepository.findById(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));
        Promotion promotion = promotionRepository.findByCode(code)
                .orElseThrow(() -> new ResourceNotFoundException("Promotion not found"));

        if (userId != null && !booking.getUser().getId().equals(userId)) {
            throw new BusinessException("You do not own this booking");
        }

        if (booking.getStatus() != BookingStatus.PENDING && booking.getStatus() != BookingStatus.CONFIRMED) {
            throw new BusinessException("Promotion can only be applied before payment");
        }

        if (booking.getDiscountAmount() != null && booking.getDiscountAmount().compareTo(BigDecimal.ZERO) > 0) {
            throw new BusinessException("Promotion has already been applied to this booking");
        }

        if (!promotion.getIsActive() || LocalDateTime.now().isBefore(promotion.getStartTime()) || LocalDateTime.now().isAfter(promotion.getEndTime())) {
            throw new BusinessException("Promotion is not valid");
        }

        if (promotion.getUsageLimit() != null && promotion.getUsedCount() != null
                && promotion.getUsedCount() >= promotion.getUsageLimit()) {
            throw new BusinessException("Promotion usage limit reached");
        }

        if (promotion.getMinOrderValue() != null
                && booking.getFinalAmount().compareTo(promotion.getMinOrderValue()) < 0) {
            throw new BusinessException("Order value does not meet the minimum requirement");
        }

        BigDecimal discount = BigDecimal.ZERO;
        if (promotion.getDiscountType() == DiscountType.PERCENT) {
            discount = booking.getFinalAmount()
                    .multiply(promotion.getDiscountValue())
                    .divide(BigDecimal.valueOf(100), 0, RoundingMode.HALF_UP);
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
        promotion.setUsedCount((promotion.getUsedCount() != null ? promotion.getUsedCount() : 0) + 1);
        promotionRepository.save(promotion);
    }

    @Override
    @Transactional(readOnly = true)
    public List<PromotionResponse> getAllPromotions() {
        return promotionRepository.findAll().stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional(readOnly = true)
    public PromotionResponse getPromotionById(Long id) {
        Promotion promotion = promotionRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Promotion not found: " + id));
        return mapToResponse(promotion);
    }

    @Override
    @Transactional
    public PromotionResponse createPromotion(PromotionRequest request) {
        Promotion promotion = new Promotion();
        applyRequest(promotion, request);
        if (promotion.getUsedCount() == null) {
            promotion.setUsedCount(0);
        }
        promotion.setCreatedAt(LocalDateTime.now());
        return mapToResponse(promotionRepository.save(promotion));
    }

    @Override
    @Transactional
    public PromotionResponse updatePromotion(Long id, PromotionRequest request) {
        Promotion promotion = promotionRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Promotion not found: " + id));
        applyRequest(promotion, request);
        return mapToResponse(promotionRepository.save(promotion));
    }

    @Override
    @Transactional
    public void deletePromotion(Long id) {
        Promotion promotion = promotionRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Promotion not found: " + id));
        promotionRepository.delete(promotion);
    }

    private void applyRequest(Promotion promotion, PromotionRequest request) {
        if (request.code() != null) {
            promotion.setCode(request.code());
        }
        if (request.description() != null) {
            promotion.setDescription(request.description());
        }
        if (request.discountType() != null) {
            promotion.setDiscountType(request.discountType());
        }
        if (request.discountValue() != null) {
            promotion.setDiscountValue(request.discountValue());
        }
        if (request.minOrderValue() != null) {
            promotion.setMinOrderValue(request.minOrderValue());
        }
        if (request.maxDiscount() != null) {
            promotion.setMaxDiscount(request.maxDiscount());
        }
        if (request.usageLimit() != null) {
            promotion.setUsageLimit(request.usageLimit());
        }
        if (request.usedCount() != null) {
            promotion.setUsedCount(request.usedCount());
        }
        if (request.startTime() != null) {
            promotion.setStartTime(request.startTime());
        }
        if (request.endTime() != null) {
            promotion.setEndTime(request.endTime());
        }
        if (request.isActive() != null) {
            promotion.setIsActive(request.isActive());
        }
    }

    private PromotionResponse mapToResponse(Promotion promotion) {
        return new PromotionResponse(
                promotion.getId(),
                promotion.getCode(),
                promotion.getDescription(),
                promotion.getDiscountType(),
                promotion.getDiscountValue(),
                promotion.getMinOrderValue(),
                promotion.getMaxDiscount(),
                promotion.getUsageLimit(),
                promotion.getUsedCount(),
                promotion.getStartTime(),
                promotion.getEndTime(),
                promotion.getIsActive(),
                promotion.getCreatedAt()
        );
    }
}
