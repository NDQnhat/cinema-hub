package com.ptit.movie.service.impl;

import com.ptit.movie.dto.response.ConcessionResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.BookingConcession;
import com.ptit.movie.entity.Concession;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingConcessionRepository;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.ConcessionRepository;
import com.ptit.movie.service.ComboService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.List;
import java.util.stream.Collectors;

@Service
@RequiredArgsConstructor
public class ComboServiceImpl implements ComboService {

    private final ConcessionRepository concessionRepository;
    private final BookingRepository bookingRepository;
    private final BookingConcessionRepository bookingConcessionRepository;

    @Override
    @Transactional(readOnly = true)
    public List<ConcessionResponse> getCombos() {
        return concessionRepository.findAll().stream()
                .filter(c -> Boolean.TRUE.equals(c.getIsActive()))
                .map(this::mapToResponse)
                .collect(Collectors.toList());
    }

    @Override
    @Transactional
    public void addComboToBooking(Long bookingId, Long concessionId, Integer quantity) {
        addComboToBookingInternal(bookingId, null, concessionId, quantity);
    }

    @Override
    @Transactional
    public void addComboToBooking(Long bookingId, Long userId, Long concessionId, Integer quantity) {
        addComboToBookingInternal(bookingId, userId, concessionId, quantity);
    }

    private void addComboToBookingInternal(Long bookingId, Long userId, Long concessionId, Integer quantity) {
        if (quantity == null || quantity <= 0) {
            throw new BusinessException("Combo quantity must be greater than 0");
        }
        if (quantity > 50) {
            throw new BusinessException("Combo quantity exceeds maximum allowed per request");
        }

        Booking booking = bookingRepository.findByIdWithLock(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));

        if (userId != null && (booking.getUser() == null || !booking.getUser().getId().equals(userId))) {
            throw new ForbiddenException("You do not own this booking");
        }

        if (booking.getStatus() != BookingStatus.PENDING && booking.getStatus() != BookingStatus.CONFIRMED) {
            throw new BusinessException("Combos can only be added to pending or confirmed bookings");
        }

        if (booking.getExpiresAt() != null && !booking.getExpiresAt().isAfter(LocalDateTime.now())) {
            throw new BusinessException("Cannot add combo to an expired booking");
        }

        Concession concession = concessionRepository.findByIdWithLock(concessionId)
                .orElseThrow(() -> new ResourceNotFoundException("Combo not found: " + concessionId));

        if (!Boolean.TRUE.equals(concession.getIsActive())) {
            throw new BusinessException("Combo is no longer available: " + concession.getName());
        }

        if (concession.getStock() == null || concession.getStock() < quantity) {
            throw new BusinessException("Combo hết hàng: " + concession.getName());
        }

        concession.setStock(concession.getStock() - quantity);
        concessionRepository.save(concession);

        BookingConcession bc = BookingConcession.builder()
                .booking(booking)
                .concession(concession)
                .quantity(quantity)
                .unitPrice(concession.getPrice())
                .build();

        bookingConcessionRepository.save(bc);

        BigDecimal addedAmount = concession.getPrice().multiply(BigDecimal.valueOf(quantity));
        BigDecimal currentFood = booking.getSubtotalFood() != null ? booking.getSubtotalFood() : BigDecimal.ZERO;
        BigDecimal currentFinal = booking.getFinalAmount() != null ? booking.getFinalAmount() : BigDecimal.ZERO;
        booking.setSubtotalFood(currentFood.add(addedAmount));
        booking.setFinalAmount(currentFinal.add(addedAmount));
        bookingRepository.save(booking);
    }

    @Override
    @Transactional
    public void restoreConcessionStockForBooking(Long bookingId) {
        if (bookingId == null) {
            return;
        }
        List<BookingConcession> items = bookingConcessionRepository.findByBookingId(bookingId);
        if (items.isEmpty()) {
            return;
        }
        for (BookingConcession item : items) {
            if (item.getConcession() != null && item.getQuantity() != null && item.getQuantity() > 0) {
                concessionRepository.findByIdWithLock(item.getConcession().getId()).ifPresent(concession -> {
                    int currentStock = concession.getStock() != null ? concession.getStock() : 0;
                    concession.setStock(currentStock + item.getQuantity());
                    concessionRepository.save(concession);
                });
            }
        }
        bookingConcessionRepository.deleteAll(items);
    }

    private ConcessionResponse mapToResponse(Concession c) {
        return new ConcessionResponse(
                c.getId(), c.getName(), c.getDescription(),
                c.getPrice(), c.getImageUrl(), c.getCategory(), c.getIsActive()
        );
    }
}
