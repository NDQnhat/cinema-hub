package com.ptit.movie.service.impl;

import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.Promotion;
import com.ptit.movie.entity.PromotionUsage;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.PromotionRepository;
import com.ptit.movie.repository.PromotionUsageRepository;
import com.ptit.movie.repository.UserPromotionRepository;
import com.ptit.movie.repository.UserRepository;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import java.util.List;

import static org.mockito.ArgumentMatchers.anyList;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class PromotionServiceImplTest {

    @Mock
    private BookingRepository bookingRepository;

    @Mock
    private PromotionRepository promotionRepository;

    @Mock
    private PromotionUsageRepository promotionUsageRepository;

    @Mock
    private UserPromotionRepository userPromotionRepository;

    @Mock
    private UserRepository userRepository;

    @InjectMocks
    private PromotionServiceImpl promotionService;

    @Test
    void rollbackPromotion_DecrementsCountAndDeletesUsage_WhenUsagesExist() {
        Long bookingId = 123L;
        Promotion promo = Promotion.builder().id(5L).code("SUMMER20").usedCount(1).build();
        PromotionUsage usage = PromotionUsage.builder().id(10L).promotion(promo).build();

        when(promotionUsageRepository.findByBookingId(bookingId)).thenReturn(List.of(usage));

        promotionService.rollbackPromotion(bookingId);

        verify(promotionRepository).decrementUsedCount(5L);
        verify(promotionUsageRepository).deleteAll(List.of(usage));
    }

    @Test
    void rollbackPromotion_DoesNothing_WhenNoUsagesExist() {
        Long bookingId = 999L;
        when(promotionUsageRepository.findByBookingId(bookingId)).thenReturn(List.of());

        promotionService.rollbackPromotion(bookingId);

        verify(promotionRepository, never()).decrementUsedCount(anyLong());
        verify(promotionUsageRepository, never()).deleteAll(anyList());
    }

    @Test
    void rollbackPromotion_DoesNothing_WhenBookingIdIsNull() {
        promotionService.rollbackPromotion(null);

        verifyNoInteractions(promotionUsageRepository);
        verifyNoInteractions(promotionRepository);
    }
}
