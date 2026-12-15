package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.ConcessionRequest;
import com.ptit.movie.dto.request.ConcessionStockUpdateRequest;
import com.ptit.movie.dto.response.ConcessionResponse;
import com.ptit.movie.entity.Concession;
import com.ptit.movie.entity.enums.ConcessionCategory;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.repository.BookingConcessionRepository;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.ConcessionRepository;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import java.math.BigDecimal;
import java.util.List;
import java.util.Optional;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class AdminComboServiceTest {

    @Mock
    private ConcessionRepository concessionRepository;
    @Mock
    private BookingRepository bookingRepository;
    @Mock
    private BookingConcessionRepository bookingConcessionRepository;

    @InjectMocks
    private ComboServiceImpl comboService;

    @Test
    void createCombo_persistsInitialStockAndDefaults() {
        when(concessionRepository.save(any(Concession.class))).thenAnswer(inv -> {
            Concession c = inv.getArgument(0);
            c.setId(10L);
            return c;
        });

        ConcessionRequest req = new ConcessionRequest(
                "Combo Đôi VIP", "2 nước + 1 bắp lớn", new BigDecimal("149000"),
                null, ConcessionCategory.COMBO, true, 50
        );

        ConcessionResponse resp = comboService.createCombo(req);
        assertEquals(10L, resp.id());
        assertEquals(50, resp.stock());
        assertTrue(resp.isActive());
        assertEquals(ConcessionCategory.COMBO, resp.category());
    }

    @Test
    void updateComboStock_adjustsWithDeltaAndRejectsNegative() {
        Concession existing = Concession.builder()
                .id(1L).name("Bắp Caramen").price(new BigDecimal("65000"))
                .category(ConcessionCategory.POPCORN).isActive(true).stock(5).build();
        when(concessionRepository.findByIdWithLock(1L)).thenReturn(Optional.of(existing));
        when(concessionRepository.save(any(Concession.class))).thenAnswer(inv -> inv.getArgument(0));

        ConcessionResponse added = comboService.updateComboStock(1L, new ConcessionStockUpdateRequest(null, 20));
        assertEquals(25, added.stock());

        assertThrows(BusinessException.class,
                () -> comboService.updateComboStock(1L, new ConcessionStockUpdateRequest(null, -30)));
    }

    @Test
    void deleteCombo_softDeactivatesWhenReferencedByBookingsAndHardDeletesOtherwise() {
        Concession referenced = Concession.builder()
                .id(2L).name("Coca Lớn").price(new BigDecimal("35000"))
                .category(ConcessionCategory.DRINK).isActive(true).stock(12).build();
        when(concessionRepository.findByIdWithLock(2L)).thenReturn(Optional.of(referenced));
        when(bookingConcessionRepository.existsByConcessionId(2L)).thenReturn(true);

        boolean hardDeletedReferenced = comboService.deleteCombo(2L);
        assertFalse(hardDeletedReferenced);
        assertFalse(referenced.getIsActive());
        verify(concessionRepository, never()).delete(referenced);
        verify(concessionRepository).save(referenced);

        Concession unused = Concession.builder()
                .id(3L).name("Snack Mới").price(new BigDecimal("25000"))
                .category(ConcessionCategory.SNACK).isActive(true).stock(10).build();
        when(concessionRepository.findByIdWithLock(3L)).thenReturn(Optional.of(unused));
        when(bookingConcessionRepository.existsByConcessionId(3L)).thenReturn(false);

        boolean hardDeletedUnused = comboService.deleteCombo(3L);
        assertTrue(hardDeletedUnused);
        verify(concessionRepository).delete(unused);
    }

    @Test
    void getAllCombosAdmin_includesInactiveAndActiveItems() {
        Concession a = Concession.builder().id(1L).name("A").price(BigDecimal.TEN).category(ConcessionCategory.COMBO).isActive(true).stock(5).build();
        Concession b = Concession.builder().id(2L).name("B").price(BigDecimal.TEN).category(ConcessionCategory.DRINK).isActive(false).stock(0).build();
        when(concessionRepository.findAll()).thenReturn(List.of(b, a));

        List<ConcessionResponse> result = comboService.getAllCombosAdmin();
        assertEquals(2, result.size());
        assertEquals(1L, result.get(0).id());
        assertEquals(0, result.get(1).stock());
    }
}
