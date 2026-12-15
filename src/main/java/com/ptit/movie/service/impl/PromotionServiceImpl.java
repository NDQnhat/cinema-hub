package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.PromotionRequest;
import com.ptit.movie.dto.response.PromotionApplyResponse;
import com.ptit.movie.dto.response.PromotionResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.Promotion;
import com.ptit.movie.entity.PromotionUsage;
import com.ptit.movie.entity.UserPromotion;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.DiscountType;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ConflictException;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.PromotionRepository;
import com.ptit.movie.repository.PromotionUsageRepository;
import com.ptit.movie.repository.UserPromotionRepository;
import com.ptit.movie.repository.UserRepository;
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
    private final PromotionUsageRepository promotionUsageRepository;
    private final UserPromotionRepository userPromotionRepository;
    private final UserRepository userRepository;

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

    @Override
    @Transactional
    public PromotionApplyResponse applyPromotionWithDetails(Long bookingId, Long userId, String code) {
        return applyPromotionInternal(bookingId, userId, code);
    }

    private PromotionApplyResponse applyPromotionInternal(Long bookingId, Long userId, String code) {
        Booking booking = bookingRepository.findByIdWithLock(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));
        if (code == null || code.isBlank()) {
            throw new BusinessException("Promotion code is required");
        }

        Promotion promotion = promotionRepository.findByCodeIgnoreCase(code.trim())
                .orElseThrow(() -> new ResourceNotFoundException("Promotion not found"));
        initializeCountersIfMissing(promotion);

        if (userId != null && (booking.getUser() == null || !booking.getUser().getId().equals(userId))) {
            throw new ForbiddenException("You do not own this booking");
        }

        if (booking.getStatus() != BookingStatus.PENDING && booking.getStatus() != BookingStatus.CONFIRMED) {
            throw new BusinessException("Promotion can only be applied before payment");
        }

        if (booking.getExpiresAt() != null && !booking.getExpiresAt().isAfter(LocalDateTime.now())) {
            throw new BusinessException("Cannot apply promotion to an expired booking");
        }

        if (booking.getDiscountAmount() != null && booking.getDiscountAmount().compareTo(BigDecimal.ZERO) > 0) {
            throw new BusinessException("Promotion has already been applied to this booking");
        }

        if (promotionUsageRepository.existsByBookingId(bookingId)) {
            throw new BusinessException("Promotion has already been applied to this booking");
        }

        LocalDateTime now = LocalDateTime.now();
        if (!Boolean.TRUE.equals(promotion.getIsActive()) || now.isBefore(promotion.getStartTime()) || now.isAfter(promotion.getEndTime())) {
            throw new BusinessException("Promotion is not valid");
        }

        int usedCount = promotion.getUsedCount() == null ? 0 : promotion.getUsedCount();
        if (promotion.getUsageLimit() != null && usedCount >= promotion.getUsageLimit()) {
            throw new BusinessException("Promotion usage limit reached");
        }

        if (promotion.getMinOrderValue() != null
                && booking.getFinalAmount().compareTo(promotion.getMinOrderValue()) < 0) {
            throw new BusinessException("Order value does not meet the minimum requirement");
        }

        BigDecimal discount;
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
        if (discount.compareTo(BigDecimal.ZERO) < 0) {
            throw new BusinessException("Promotion discount is invalid");
        }
        if (discount.compareTo(booking.getFinalAmount()) > 0) {
            discount = booking.getFinalAmount();
        }

        booking.setDiscountAmount(discount);
        booking.setFinalAmount(booking.getFinalAmount().subtract(discount).max(BigDecimal.ZERO));
        bookingRepository.save(booking);

        int updated = promotionRepository.incrementUsedCount(promotion.getId());
        if (updated == 0) {
            throw new BusinessException("Promotion usage limit reached");
        }

        PromotionUsage usage = PromotionUsage.builder()
                .promotion(promotion)
                .user(booking.getUser())
                .booking(booking)
                .usedAt(LocalDateTime.now())
                .build();
        promotionUsageRepository.save(usage);
        return new PromotionApplyResponse(discount, booking.getFinalAmount(), "Áp mã giảm giá thành công");
    }

    @Override
    @Transactional
    public void rollbackPromotion(Long bookingId) {
        if (bookingId == null) {
            return;
        }
        List<PromotionUsage> usages = promotionUsageRepository.findByBookingId(bookingId);
        if (usages.isEmpty()) {
            return;
        }
        for (PromotionUsage usage : usages) {
            if (usage.getPromotion() != null) {
                promotionRepository.decrementUsedCount(usage.getPromotion().getId());
            }
        }
        promotionUsageRepository.deleteAll(usages);
    }

    @Override
    @Transactional(readOnly = true)
    public List<PromotionResponse> getAllPromotions() {
        return promotionRepository.findAll().stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional(readOnly = true)
    public List<PromotionResponse> getPublicPromotions() {
        return promotionRepository.findPublicActivePromotions(LocalDateTime.now())
                .stream()
                .map(this::mapToResponse)
                .toList();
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
        validatePromotion(promotion, null);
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
        initializeCountersIfMissing(promotion);
        applyRequest(promotion, request);
        validatePromotion(promotion, id);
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
            promotion.setCode(request.code().trim().toUpperCase());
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

    private void initializeCountersIfMissing(Promotion promotion) {
        if (promotion.getVersion() == null || promotion.getUsedCount() == null) {
            promotionRepository.initializeCountersIfNull(promotion.getId());
            if (promotion.getVersion() == null) {
                promotion.setVersion(0L);
            }
            if (promotion.getUsedCount() == null) {
                promotion.setUsedCount(0);
            }
        }
    }

    private void validatePromotion(Promotion promotion, Long currentId) {
        if (promotion.getCode() == null || promotion.getCode().isBlank()) {
            throw new BusinessException("Promotion code is required");
        }
        if (promotion.getDiscountType() == null) {
            throw new BusinessException("discountType is required");
        }
        if (promotion.getDiscountValue() == null) {
            throw new BusinessException("discountValue is required");
        }
        if (promotion.getDiscountValue().compareTo(BigDecimal.ZERO) < 0) {
            throw new BusinessException("discountValue must be greater than or equal to 0");
        }
        if (promotion.getDiscountType() == DiscountType.PERCENT
                && promotion.getDiscountValue().compareTo(BigDecimal.valueOf(100)) > 0) {
            throw new BusinessException("PERCENT discountValue must not exceed 100");
        }
        if (promotion.getMinOrderValue() != null && promotion.getMinOrderValue().compareTo(BigDecimal.ZERO) < 0) {
            throw new BusinessException("minOrderValue must be greater than or equal to 0");
        }
        if (promotion.getMaxDiscount() != null && promotion.getMaxDiscount().compareTo(BigDecimal.ZERO) < 0) {
            throw new BusinessException("maxDiscount must be greater than or equal to 0");
        }
        if (promotion.getStartTime() == null || promotion.getEndTime() == null) {
            throw new BusinessException("startTime and endTime are required");
        }
        if (!promotion.getEndTime().isAfter(promotion.getStartTime())) {
            throw new BusinessException("endTime must be after startTime");
        }
        if (promotion.getUsageLimit() != null && promotion.getUsageLimit() < 0) {
            throw new BusinessException("usageLimit must be greater than or equal to 0");
        }
        if (promotion.getUsedCount() != null && promotion.getUsedCount() < 0) {
            throw new BusinessException("usedCount must be greater than or equal to 0");
        }
        if (promotion.getUsedCount() == null) {
            promotion.setUsedCount(0);
        }
        if (promotion.getUsageLimit() != null && promotion.getUsedCount() != null
                && promotion.getUsedCount() > promotion.getUsageLimit()) {
            throw new BusinessException("usedCount must not exceed usageLimit");
        }
        if (promotion.getIsActive() == null) {
            promotion.setIsActive(true);
        }
        boolean duplicate = currentId == null
                ? promotionRepository.existsByCodeIgnoreCase(promotion.getCode())
                : promotionRepository.existsByCodeIgnoreCaseAndIdNot(promotion.getCode(), currentId);
        if (duplicate) {
            throw new ConflictException("Promotion code already exists");
        }
    }

    @Override
    @Transactional
    public void saveUserPromotion(Long userId, String promoCode) {
        com.ptit.movie.entity.User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("User not found: " + userId));

        String normalizedCode = promoCode == null ? "" : promoCode.trim().toUpperCase();
        if (normalizedCode.isBlank()) {
            throw new BusinessException("Promotion code is required");
        }
        if (userPromotionRepository.existsByUserIdAndPromoCodeIgnoreCase(userId, normalizedCode)) {
            return;
        }

        UserPromotion userPromotion = UserPromotion.builder()
                .user(user)
                .promoCode(normalizedCode)
                .savedAt(LocalDateTime.now())
                .build();
        userPromotionRepository.save(userPromotion);
    }

    @Override
    @Transactional(readOnly = true)
    public List<String> getUserPromotions(Long userId) {
        return userPromotionRepository.findByUserIdOrderBySavedAtDesc(userId)
                .stream()
                .map(UserPromotion::getPromoCode)
                .toList();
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
