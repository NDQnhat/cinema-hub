package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.PaymentRequest;
import com.ptit.movie.dto.response.PaymentResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.BookingDetail;
import com.ptit.movie.entity.Payment;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.PaymentProvider;
import com.ptit.movie.entity.enums.PaymentStatus;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingDetailRepository;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.PaymentRepository;
import com.ptit.movie.service.PaymentService;
import com.ptit.movie.exception.BusinessException;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;
import java.util.List;
import java.util.Map;
import java.util.UUID;

@Service
@RequiredArgsConstructor
public class PaymentServiceImpl implements PaymentService {

    private final BookingRepository bookingRepository;
    private final PaymentRepository paymentRepository;
    private final BookingDetailRepository bookingDetailRepository;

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

    @Override
    @Transactional(readOnly = true)
    public List<PaymentResponse> getAllPayments() {
        return paymentRepository.findAll().stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional(readOnly = true)
    public PaymentResponse getPaymentById(Long id) {
        Payment payment = paymentRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Payment not found: " + id));
        return mapToResponse(payment);
    }

    @Override
    @Transactional(readOnly = true)
    public List<PaymentResponse> getPaymentsByBookingId(Long bookingId) {
        return paymentRepository.findByBookingId(bookingId).stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional
    public PaymentResponse createPayment(PaymentRequest request) {
        Booking booking = bookingRepository.findById(request.bookingId())
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + request.bookingId()));

        Payment payment = Payment.builder()
                .booking(booking)
                .provider(request.provider() != null ? request.provider() : PaymentProvider.VNPAY)
                .transactionCode(request.transactionCode())
                .amount(request.amount() != null ? request.amount() : booking.getFinalAmount())
                .status(request.status() != null ? request.status() : PaymentStatus.PENDING)
                .paidAt(request.paidAt())
                .rawResponse(request.rawResponse())
                .createdAt(LocalDateTime.now())
                .build();

        payment = paymentRepository.save(payment);
        syncBookingStatus(booking, payment.getStatus());
        return mapToResponse(payment);
    }

    @Override
    @Transactional
    public PaymentResponse updatePayment(Long id, PaymentRequest request) {
        Payment payment = paymentRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Payment not found: " + id));

        if (request.provider() != null) {
            payment.setProvider(request.provider());
        }
        if (request.transactionCode() != null) {
            payment.setTransactionCode(request.transactionCode());
        }
        if (request.amount() != null) {
            payment.setAmount(request.amount());
        }
        if (request.status() != null) {
            payment.setStatus(request.status());
        }
        if (request.paidAt() != null) {
            payment.setPaidAt(request.paidAt());
        }
        if (request.rawResponse() != null) {
            payment.setRawResponse(request.rawResponse());
        }

        payment = paymentRepository.save(payment);
        syncBookingStatus(payment.getBooking(), payment.getStatus());
        return mapToResponse(payment);
    }

    @Override
    @Transactional
    public void deletePayment(Long id) {
        Payment payment = paymentRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Payment not found: " + id));
        paymentRepository.delete(payment);
    }

    private void syncBookingStatus(Booking booking, PaymentStatus status) {
        if (booking == null || status == null) {
            return;
        }

        if (status == PaymentStatus.SUCCESS) {
            booking.setStatus(BookingStatus.PAID);
            markSeatsBooked(booking);
        } else if (status == PaymentStatus.FAILED || status == PaymentStatus.REFUNDED) {
            booking.setStatus(BookingStatus.CANCELLED);
            releaseSeats(booking);
        }
        bookingRepository.save(booking);
    }

    private void markSeatsBooked(Booking booking) {
        List<BookingDetail> items = bookingDetailRepository.findByBookingId(booking.getId());
        for (BookingDetail item : items) {
            var seat = item.getShowtimeSeat();
            seat.setStatus(ShowtimeSeatStatus.BOOKED);
            seat.setBookedAt(LocalDateTime.now());
            seat.setHeldBy(null);
            seat.setHeldUntil(null);
        }
    }

    private void releaseSeats(Booking booking) {
        List<BookingDetail> items = bookingDetailRepository.findByBookingId(booking.getId());
        for (BookingDetail item : items) {
            var seat = item.getShowtimeSeat();
            seat.setStatus(ShowtimeSeatStatus.AVAILABLE);
            seat.setBookedAt(null);
            seat.setHeldBy(null);
            seat.setHeldUntil(null);
        }
    }

    private PaymentResponse mapToResponse(Payment payment) {
        return new PaymentResponse(
                payment.getId(),
                payment.getBooking() != null ? payment.getBooking().getId() : null,
                payment.getBooking() != null ? payment.getBooking().getBookingCode() : null,
                payment.getBooking() != null && payment.getBooking().getUser() != null ? payment.getBooking().getUser().getEmail() : null,
                payment.getProvider(),
                payment.getTransactionCode(),
                payment.getAmount(),
                payment.getStatus(),
                payment.getPaidAt(),
                payment.getRawResponse(),
                payment.getCreatedAt()
        );
    }
}
