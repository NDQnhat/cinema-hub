package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.ConcessionRequest;
import com.ptit.movie.dto.request.ConcessionStockUpdateRequest;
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
    @Transactional(readOnly = true)
    public List<ConcessionResponse> getAllCombosAdmin() {
        return concessionRepository.findAll().stream()
                .sorted((a, b) -> Long.compare(a.getId(), b.getId()))
                .map(this::mapToResponse)
                .collect(Collectors.toList());
    }

    @Override
    @Transactional
    public ConcessionResponse createCombo(ConcessionRequest request) {
        if (request == null || request.name() == null || request.name().isBlank()) {
            throw new BusinessException("Tên combo không được để trống");
        }
        if (request.price() == null || request.price().compareTo(BigDecimal.ZERO) < 0) {
            throw new BusinessException("Giá combo không được âm");
        }
        if (request.category() == null) {
            throw new BusinessException("Danh mục combo không được để trống");
        }
        int initialStock = request.stock() != null ? request.stock() : 0;
        if (initialStock < 0) {
            throw new BusinessException("Số lượng tồn kho không thể âm");
        }

        Concession concession = Concession.builder()
                .name(request.name().trim())
                .description(request.description() != null ? request.description().trim() : null)
                .price(request.price())
                .imageUrl(request.imageUrl() != null && !request.imageUrl().isBlank() ? request.imageUrl().trim() : null)
                .category(request.category())
                .isActive(request.isActive() != null ? request.isActive() : Boolean.TRUE)
                .stock(initialStock)
                .build();

        return mapToResponse(concessionRepository.save(concession));
    }

    @Override
    @Transactional
    public ConcessionResponse updateCombo(Long id, ConcessionRequest request) {
        Concession concession = concessionRepository.findByIdWithLock(id)
                .orElseThrow(() -> new ResourceNotFoundException("Combo not found: " + id));

        if (request == null || request.name() == null || request.name().isBlank()) {
            throw new BusinessException("Tên combo không được để trống");
        }
        if (request.price() == null || request.price().compareTo(BigDecimal.ZERO) < 0) {
            throw new BusinessException("Giá combo không được âm");
        }
        if (request.category() == null) {
            throw new BusinessException("Danh mục combo không được để trống");
        }

        concession.setName(request.name().trim());
        concession.setDescription(request.description() != null ? request.description().trim() : null);
        concession.setPrice(request.price());
        concession.setImageUrl(request.imageUrl() != null && !request.imageUrl().isBlank() ? request.imageUrl().trim() : null);
        concession.setCategory(request.category());
        if (request.isActive() != null) {
            concession.setIsActive(request.isActive());
        }
        if (request.stock() != null) {
            if (request.stock() < 0) {
                throw new BusinessException("Số lượng tồn kho không thể âm");
            }
            concession.setStock(request.stock());
        }

        return mapToResponse(concessionRepository.save(concession));
    }

    @Override
    @Transactional
    public ConcessionResponse updateComboStock(Long id, ConcessionStockUpdateRequest request) {
        if (request == null || (request.stock() == null && request.delta() == null)) {
            throw new BusinessException("Cần cung cấp số lượng tồn kho mới hoặc mức điều chỉnh");
        }

        Concession concession = concessionRepository.findByIdWithLock(id)
                .orElseThrow(() -> new ResourceNotFoundException("Combo not found: " + id));

        int currentStock = concession.getStock() != null ? concession.getStock() : 0;
        int nextStock = request.stock() != null
                ? request.stock()
                : currentStock + request.delta();

        if (nextStock < 0) {
            throw new BusinessException("Số lượng tồn kho không thể nhỏ hơn 0");
        }

        concession.setStock(nextStock);
        return mapToResponse(concessionRepository.save(concession));
    }

    @Override
    @Transactional
    public boolean deleteCombo(Long id) {
        Concession concession = concessionRepository.findByIdWithLock(id)
                .orElseThrow(() -> new ResourceNotFoundException("Combo not found: " + id));

        if (bookingConcessionRepository.existsByConcessionId(id)) {
            concession.setIsActive(Boolean.FALSE);
            concessionRepository.save(concession);
            return false;
        }

        concessionRepository.delete(concession);
        return true;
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
                c.getPrice(), c.getImageUrl(), c.getCategory(), c.getIsActive(),
                c.getStock() != null ? c.getStock() : 0
        );
    }
}
