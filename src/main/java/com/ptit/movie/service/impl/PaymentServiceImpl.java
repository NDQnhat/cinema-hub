package com.ptit.movie.service.impl;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.ptit.movie.dto.request.PaymentRequest;
import com.ptit.movie.dto.response.CreateSePayQrResponse;
import com.ptit.movie.dto.response.PaymentResponse;
import com.ptit.movie.dto.response.SePayTransaction;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.BookingDetail;
import com.ptit.movie.entity.Payment;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.PaymentProvider;
import com.ptit.movie.entity.enums.PaymentStatus;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingDetailRepository;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.PaymentRepository;
import com.ptit.movie.service.PaymentService;
import com.ptit.movie.exception.BusinessException;
import lombok.RequiredArgsConstructor;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.util.StringUtils;

import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;
import java.nio.charset.StandardCharsets;
import java.time.LocalDateTime;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.UUID;
import java.util.stream.Collectors;

@Service
@RequiredArgsConstructor
public class PaymentServiceImpl implements PaymentService {

    private final BookingRepository bookingRepository;
    private final PaymentRepository paymentRepository;
    private final BookingDetailRepository bookingDetailRepository;
    private final SePayClient sePayClient;
    private final ObjectMapper objectMapper;

    @Value("${app.payment.webhook-secret:}")
    private String webhookSecret;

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
        verifyWebhookSignatureIfConfigured(payload);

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
            markSeatsBooked(booking);
            bookingRepository.save(booking);
        } else {
            payment.setStatus(PaymentStatus.FAILED);
            Booking booking = payment.getBooking();
            booking.setStatus(BookingStatus.CANCELLED);
            releaseSeats(booking);
            bookingRepository.save(booking);
        }

        paymentRepository.save(payment);
    }

    @Override
    @Transactional
    public CreateSePayQrResponse createSePayQrPayment(Long bookingId) {
        Booking booking = bookingRepository.findById(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));

        if (booking.getStatus() != BookingStatus.CONFIRMED && booking.getStatus() != BookingStatus.PENDING) {
            throw new BusinessException("Invalid booking status for payment");
        }

        booking.setStatus(BookingStatus.PENDING);
        bookingRepository.save(booking);

        String transactionCode = "SEPAY_" + booking.getBookingCode();
        String qrUrl = sePayClient.generateQrUrl(booking.getBookingCode(), booking.getFinalAmount());

        Payment payment = paymentRepository.findByTransactionCode(transactionCode)
                .orElseGet(() -> Payment.builder()
                        .booking(booking)
                        .provider(PaymentProvider.SEPAY)
                        .transactionCode(transactionCode)
                        .createdAt(LocalDateTime.now())
                        .build());

        payment.setBooking(booking);
        payment.setProvider(PaymentProvider.SEPAY);
        payment.setTransactionCode(transactionCode);
        payment.setAmount(booking.getFinalAmount());
        payment.setStatus(PaymentStatus.PENDING);
        payment.setPaidAt(null);
        payment.setRawResponse(null);
        payment.setUpdatedAt(LocalDateTime.now());

        paymentRepository.save(payment);
        return new CreateSePayQrResponse(qrUrl, booking.getBookingCode(), booking.getFinalAmount());
    }

    @Override
    @Transactional
    public String checkSePayPaymentStatus(String orderCode) {
        Payment payment = paymentRepository.findByBookingBookingCode(orderCode).stream()
                .findFirst()
                .orElseThrow(() -> new ResourceNotFoundException("Payment not found for orderCode: " + orderCode));

        if (payment.getStatus() == PaymentStatus.SUCCESS) {
            return "SUCCESS";
        }
        if (payment.getStatus() == PaymentStatus.FAILED || payment.getStatus() == PaymentStatus.REFUNDED) {
            return "FAILED";
        }
        if (isRecentlyChecked(payment)) {
            return "PENDING";
        }

        Optional<SePayTransaction> matchedTransaction = sePayClient.findMatchingTransaction(orderCode, payment.getAmount());
        payment.setUpdatedAt(LocalDateTime.now());

        if (matchedTransaction.isEmpty()) {
            paymentRepository.save(payment);
            return "PENDING";
        }

        SePayTransaction sePayTransaction = matchedTransaction.get();
        payment.setStatus(PaymentStatus.SUCCESS);
        payment.setTransactionCode(sePayTransaction.id().toString());
        payment.setPaidAt(LocalDateTime.now());
        payment.setRawResponse(toJson(sePayTransaction));

        Booking booking = payment.getBooking();
        booking.setStatus(BookingStatus.PAID);
        markSeatsBooked(booking);
        bookingRepository.save(booking);
        paymentRepository.save(payment);

        return "SUCCESS";
    }

    private void verifyWebhookSignatureIfConfigured(Map<String, String> payload) {
        if (!StringUtils.hasText(webhookSecret)) {
            return;
        }

        String providedHash = payload.get("vnp_SecureHash");
        if (!StringUtils.hasText(providedHash)) {
            throw new ForbiddenException("Missing payment signature");
        }

        String hashData = payload.entrySet().stream()
                .filter(entry -> !"vnp_SecureHash".equals(entry.getKey()))
                .filter(entry -> !"vnp_SecureHashType".equals(entry.getKey()))
                .filter(entry -> StringUtils.hasText(entry.getValue()))
                .sorted(Map.Entry.comparingByKey())
                .map(entry -> entry.getKey() + "=" + entry.getValue())
                .collect(Collectors.joining("&"));

        String expectedHash = hmacSha512(webhookSecret, hashData);
        if (!providedHash.equalsIgnoreCase(expectedHash)) {
            throw new ForbiddenException("Invalid payment signature");
        }
    }

    private String hmacSha512(String secret, String data) {
        try {
            Mac mac = Mac.getInstance("HmacSHA512");
            mac.init(new SecretKeySpec(secret.getBytes(StandardCharsets.UTF_8), "HmacSHA512"));
            byte[] bytes = mac.doFinal(data.getBytes(StandardCharsets.UTF_8));
            StringBuilder result = new StringBuilder(bytes.length * 2);
            for (byte b : bytes) {
                result.append(String.format("%02x", b));
            }
            return result.toString();
        } catch (Exception ex) {
            throw new BusinessException("Cannot verify payment signature");
        }
    }

    private boolean isRecentlyChecked(Payment payment) {
        LocalDateTime lastCheckedAt = payment.getUpdatedAt() != null ? payment.getUpdatedAt() : payment.getCreatedAt();
        return lastCheckedAt != null && lastCheckedAt.isAfter(LocalDateTime.now().minusSeconds(5));
    }

    private String toJson(Object value) {
        try {
            return objectMapper.writeValueAsString(value);
        } catch (JsonProcessingException ex) {
            throw new BusinessException("Cannot serialize payment response");
        }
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
        var user = payment.getBooking() != null ? payment.getBooking().getUser() : null;
        return new PaymentResponse(
                payment.getId(),
                payment.getBooking() != null ? payment.getBooking().getId() : null,
                payment.getBooking() != null ? payment.getBooking().getBookingCode() : null,
                user != null ? user.getFullName() : null,
                user != null ? user.getEmail() : null,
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
