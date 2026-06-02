package com.ptit.movie.service.impl;

import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.Payment;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.PaymentProvider;
import com.ptit.movie.entity.enums.PaymentStatus;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.PaymentRepository;
import com.ptit.movie.service.PaymentService;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;
import java.util.Map;
import java.util.UUID;

@Service
@RequiredArgsConstructor
public class PaymentServiceImpl implements PaymentService {

    private final BookingRepository bookingRepository;
    private final PaymentRepository paymentRepository;

    // Khởi tạo giao dịch thanh toán — tạo URL redirect đến VNPay sandbox
    @Override
    @Transactional
    public String initiatePayment(Long bookingId) {
        Booking booking = bookingRepository.findById(bookingId).orElseThrow(() -> new RuntimeException("Booking not found"));
        
        if (booking.getStatus() != BookingStatus.CONFIRMED && booking.getStatus() != BookingStatus.PENDING) {
            throw new RuntimeException("Invalid booking status for payment");
        }

        String transactionCode = "VNP_" + UUID.randomUUID().toString().substring(0, 10).toUpperCase();

        Payment payment = Payment.builder()
                .booking(booking)
                .provider(PaymentProvider.VNPAY)
                .transactionCode(transactionCode)
                .amount(booking.getFinalAmount())
                .status(PaymentStatus.PENDING)
                .createdAt(LocalDateTime.now())
                .build();
        
        paymentRepository.save(payment);

        return "https://sandbox.vnpayment.vn/paymentv2/vpcpay.html?transactionCode=" + transactionCode;
    }

    // Xử lý webhook từ cổng thanh toán — đồng bộ trạng thái Payment + Booking (Atomic)
    @Override
    @Transactional
    public void handleWebhook(Map<String, String> payload) {
        String transactionCode = payload.get("transactionCode");
        String vnpResponseCode = payload.get("vnp_ResponseCode");

        if (transactionCode == null || transactionCode.isBlank()) {
            throw new BusinessException("transactionCode is required");
        }
        if (vnpResponseCode == null || vnpResponseCode.isBlank()) {
            throw new BusinessException("vnp_ResponseCode is required");
        }

        Payment payment = paymentRepository.findByTransactionCode(transactionCode)
                .orElseThrow(() -> new ResourceNotFoundException("Payment not found for transactionCode: " + transactionCode));

        if ("00".equals(vnpResponseCode)) {
            payment.setStatus(PaymentStatus.SUCCESS);
            payment.setPaidAt(LocalDateTime.now());

            Booking booking = payment.getBooking();
            booking.setStatus(BookingStatus.PAID);
            bookingRepository.save(booking);
        } else {
            payment.setStatus(PaymentStatus.FAILED);
            Booking booking = payment.getBooking();
            booking.setStatus(BookingStatus.CANCELLED);
            bookingRepository.save(booking);
        }

        paymentRepository.save(payment);
    }
}
