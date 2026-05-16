package com.ptit.movie.service.impl;

import com.ptit.movie.dto.response.ConcessionResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.BookingConcession;
import com.ptit.movie.entity.Concession;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.ConcessionRepository;
import com.ptit.movie.repository.BookingConcessionRepository;
import com.ptit.movie.service.ComboService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.List;
import java.util.stream.Collectors;

@Service
@RequiredArgsConstructor
public class ComboServiceImpl implements ComboService {

    private final ConcessionRepository concessionRepository;
    private final BookingRepository bookingRepository;
    private final BookingConcessionRepository bookingConcessionRepository;

    // Lấy danh sách combo bắp nước đang hoạt động
    @Override
    @Transactional(readOnly = true)
    public List<ConcessionResponse> getCombos() {
        return concessionRepository.findAll().stream()
                .filter(c -> Boolean.TRUE.equals(c.getIsActive()))
                .map(this::mapToResponse)
                .collect(Collectors.toList());
    }

    // Thêm combo vào đơn đặt vé — kiểm tra tồn kho, Pessimistic Lock chống oversell
    @Override
    @Transactional
    public void addComboToBooking(Long bookingId, Long concessionId, Integer quantity) {
        Booking booking = bookingRepository.findById(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));

        Concession concession = concessionRepository.findByIdWithLock(concessionId)
                .orElseThrow(() -> new ResourceNotFoundException("Combo not found: " + concessionId));

        if (concession.getStock() < quantity) {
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

        // Update booking total amount
        booking.setSubtotalFood(booking.getSubtotalFood() != null ?
            booking.getSubtotalFood().add(concession.getPrice().multiply(java.math.BigDecimal.valueOf(quantity))) :
            concession.getPrice().multiply(java.math.BigDecimal.valueOf(quantity)));
        booking.setFinalAmount(booking.getFinalAmount().add(concession.getPrice().multiply(java.math.BigDecimal.valueOf(quantity))));
        bookingRepository.save(booking);
    }

    private ConcessionResponse mapToResponse(Concession c) {
        return new ConcessionResponse(
                c.getId(), c.getName(), c.getDescription(),
                c.getPrice(), c.getImageUrl(), c.getCategory(), c.getIsActive()
        );
    }
}
