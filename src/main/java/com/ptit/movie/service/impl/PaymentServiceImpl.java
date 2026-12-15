package com.ptit.movie.service.impl;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ArrayNode;
import com.fasterxml.jackson.databind.node.ObjectNode;
import com.ptit.movie.dto.request.PaymentRequest;
import com.ptit.movie.dto.response.CreateSePayQrResponse;
import com.ptit.movie.dto.response.PayOsPaymentLinkResponse;
import com.ptit.movie.dto.response.PaymentResponse;
import com.ptit.movie.dto.response.SePayTransaction;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.BookingDetail;
import com.ptit.movie.entity.Payment;
import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.Ticket;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.NotificationType;
import com.ptit.movie.entity.enums.PaymentProvider;
import com.ptit.movie.entity.enums.PaymentStatus;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.entity.enums.TicketStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ConflictException;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingDetailRepository;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.PaymentRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.repository.TicketRepository;
import com.ptit.movie.service.ComboService;
import com.ptit.movie.service.EmailService;
import com.ptit.movie.service.EmailTemplateService;
import com.ptit.movie.service.MembershipService;
import com.ptit.movie.service.NotificationService;
import com.ptit.movie.service.PaymentService;
import com.ptit.movie.service.PromotionService;
import com.ptit.movie.service.SeatEventPublisher;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.transaction.support.TransactionSynchronization;
import org.springframework.transaction.support.TransactionSynchronizationManager;
import org.springframework.util.StringUtils;
import org.springframework.web.util.UriComponentsBuilder;

import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;
import java.math.BigDecimal;
import java.net.URI;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.time.LocalDateTime;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.Set;
import java.util.UUID;
import java.util.stream.Collectors;

@Service
@RequiredArgsConstructor
@Slf4j
public class PaymentServiceImpl implements PaymentService {
    private static final int SEPAY_PAYMENT_WINDOW_MINUTES = 10;
    private static final List<BookingStatus> ACTIVE_SEAT_OWNER_STATUSES = List.of(
            BookingStatus.PENDING,
            BookingStatus.CONFIRMED,
            BookingStatus.PAID,
            BookingStatus.CHECKED_IN
    );
    private static final Set<String> LOCAL_DEV_HOSTS = Set.of("localhost", "127.0.0.1");

    private final BookingRepository bookingRepository;
    private final PaymentRepository paymentRepository;
    private final BookingDetailRepository bookingDetailRepository;
    private final TicketRepository ticketRepository;
    private final ShowtimeSeatRepository showtimeSeatRepository;
    private final SeatEventPublisher seatEventPublisher;
    private final EmailService emailService;
    private final SePayClient sePayClient;
    private final PayOsClient payOsClient;
    private final ObjectMapper objectMapper;
    private final PromotionService promotionService;
    private final ComboService comboService;

    @Autowired(required = false)
    private EmailTemplateService emailTemplateService;

    @Autowired(required = false)
    private NotificationService notificationService;

    @Autowired(required = false)
    private MembershipService membershipService;

    @Value("${app.payment.webhook-secret:}")
    private String webhookSecret;

    @Value("${app.payos.return-url:http://localhost:5173/payment/result}")
    private String payOsDefaultReturnUrl;

    @Value("${app.payos.cancel-url:http://localhost:5173/payment/result}")
    private String payOsDefaultCancelUrl;

    @Value("${app.ticket.qr-checkin-url:http://localhost:8080/api/v1/staff/checkin}")
    private String ticketQrCheckinUrl;

    @Override
    @Transactional
    public String initiatePayment(Long bookingId) {
        Booking booking = getBookingForPayment(bookingId);
        return initiatePayment(booking, null, null);
    }

    @Override
    @Transactional
    public String initiatePayment(Long bookingId, Long userId) {
        Booking booking = getBookingForPayment(bookingId);
        assertBookingOwnedBy(booking, userId);
        return initiatePayment(booking, null, null);
    }

    @Override
    @Transactional
    public String initiatePayment(Long bookingId, Long userId, String returnUrl, String cancelUrl) {
        Booking booking = getBookingForPayment(bookingId);
        assertBookingOwnedBy(booking, userId);
        return initiatePayment(booking, returnUrl, cancelUrl);
    }

    private String initiatePayment(Booking booking, String returnUrl, String cancelUrl) {
        if (booking.getStatus() != BookingStatus.CONFIRMED && booking.getStatus() != BookingStatus.PENDING) {
            throw new BusinessException("Invalid booking status for payment");
        }

        booking.setStatus(BookingStatus.PENDING);
        bookingRepository.save(booking);

        Long baseOrderCode = booking.getId();
        String baseTxCode = buildPayOsTransactionCode(baseOrderCode);
        Optional<Payment> existingPayment = paymentRepository.findByTransactionCode(baseTxCode);

        boolean sameAmountPending = existingPayment
                .filter(p -> p.getStatus() == PaymentStatus.PENDING)
                .filter(p -> p.getAmount() != null && booking.getFinalAmount() != null
                        && p.getAmount().compareTo(booking.getFinalAmount()) == 0)
                .isPresent();

        if (sameAmountPending) {
            String existingCheckoutUrl = existingPayment
                    .map(Payment::getRawResponse)
                    .map(this::extractPayOsCheckoutUrl)
                    .filter(StringUtils::hasText)
                    .orElse(null);
            if (StringUtils.hasText(existingCheckoutUrl)) {
                return existingCheckoutUrl;
            }
        }

        // Nếu giá thay đổi (thêm combo/voucher) sau khi đã tạo link cũ, sinh orderCode mới
        Long orderCode = existingPayment.isPresent() && !sameAmountPending
                ? buildUniquePayOsOrderCode(booking.getId())
                : baseOrderCode;
        String transactionCode = buildPayOsTransactionCode(orderCode);

        String safeReturnUrl = validateRedirectUrl(returnUrl, payOsDefaultReturnUrl);
        String safeCancelUrl = validateRedirectUrl(cancelUrl, payOsDefaultCancelUrl);
        String finalReturnUrl = appendBookingId(safeReturnUrl, booking.getId());
        String finalCancelUrl = appendBookingId(safeCancelUrl, booking.getId());

        PayOsPaymentLinkResponse payOsResponse = payOsClient.createPaymentLink(
                orderCode,
                booking.getFinalAmount(),
                "CH" + booking.getId(),
                booking.getUser() != null ? booking.getUser().getFullName() : null,
                booking.getUser() != null ? booking.getUser().getEmail() : null,
                booking.getUser() != null ? booking.getUser().getPhone() : null,
                finalReturnUrl,
                finalCancelUrl
        );

        Payment payment = (orderCode.equals(baseOrderCode) ? existingPayment : paymentRepository.findByTransactionCode(transactionCode))
                .orElseGet(() -> Payment.builder()
                        .booking(booking)
                        .provider(PaymentProvider.VNPAY)
                        .transactionCode(transactionCode)
                        .createdAt(LocalDateTime.now())
                        .build());
        payment.setBooking(booking);
        payment.setProvider(PaymentProvider.VNPAY);
        payment.setTransactionCode(transactionCode);
        payment.setAmount(booking.getFinalAmount());
        payment.setStatus(PaymentStatus.PENDING);
        payment.setPaidAt(null);
        payment.setRawResponse(toJson(Map.of("payOsPaymentLink", payOsResponse)));
        payment.setUpdatedAt(LocalDateTime.now());
        paymentRepository.save(payment);

        return payOsResponse.checkoutUrl();
    }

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

        Payment payment = paymentRepository.findWithLockByTransactionCode(transactionCode)
                .orElseThrow(() -> new ResourceNotFoundException("Payment not found for transactionCode: " + transactionCode));

        if (payment.getStatus() == PaymentStatus.SUCCESS || payment.getStatus() == PaymentStatus.REFUNDED) {
            return;
        }

        Booking booking = lockBooking(payment.getBooking().getId());
        payment.setBooking(booking);

        String rawAmount = payload.get("vnp_Amount");
        if (StringUtils.hasText(rawAmount)) {
            verifyWebhookAmount(parseAmount(rawAmount), booking.getFinalAmount());
        }

        if ("00".equals(vnpResponseCode)) {
            payment.setStatus(PaymentStatus.SUCCESS);
            payment.setPaidAt(LocalDateTime.now());
            finalizeSuccessfulPayment(payment);
        } else {
            payment.setStatus(PaymentStatus.FAILED);
            finalizeFailedPayment(payment);
        }

        paymentRepository.save(payment);
    }

    @Override
    @Transactional
    public void handlePayOsWebhook(Map<String, Object> payload) {
        Object dataValue = payload.get("data");
        String signature = payload.get("signature") != null ? String.valueOf(payload.get("signature")) : null;
        if (!(dataValue instanceof Map<?, ?>)) {
            throw new BusinessException("payOS webhook data is required");
        }

        Map<String, Object> data = payOsClient.toMap(dataValue);
        if (!payOsClient.isValidWebhookSignature(data, signature)) {
            throw new ForbiddenException("Invalid payOS webhook signature");
        }

        Long orderCode = payOsClient.extractOrderCode(data);
        Optional<Payment> paymentResult = paymentRepository.findWithLockByTransactionCode(buildPayOsTransactionCode(orderCode));
        if (paymentResult.isEmpty()) {
            log.warn("Received valid payOS webhook for unknown orderCode={}", orderCode);
            return;
        }
        Payment payment = paymentResult.get();
        if (payment.getStatus() == PaymentStatus.SUCCESS || payment.getStatus() == PaymentStatus.REFUNDED) {
            return;
        }

        Booking booking = lockBooking(payment.getBooking().getId());
        payment.setBooking(booking);

        boolean success = Boolean.TRUE.equals(payload.get("success"));
        String code = data.get("code") != null ? String.valueOf(data.get("code")) : null;
        String status = success && "00".equals(code) ? "PAID" : "FAILED";

        if ("PAID".equals(status)) {
            Object webhookAmount = data.get("amount");
            if (webhookAmount == null) {
                throw new BusinessException("payOS webhook amount is required");
            }
            verifyWebhookAmount(parseAmount(String.valueOf(webhookAmount)), booking.getFinalAmount());
        }

        applyPayOsStatus(payment, status, data);
    }

    @Override
    @Transactional
    public String checkPayOsPaymentStatus(Long orderCode) {
        Payment payment = paymentRepository.findWithLockByTransactionCode(buildPayOsTransactionCode(orderCode))
                .orElseThrow(() -> new ResourceNotFoundException("Payment not found for payOS orderCode: " + orderCode));
        return checkPayOsPaymentStatus(payment);
    }

    @Override
    @Transactional
    public String checkPayOsPaymentStatus(Long orderCode, Long userId) {
        Payment payment = paymentRepository.findWithLockByTransactionCode(buildPayOsTransactionCode(orderCode))
                .orElseThrow(() -> new ResourceNotFoundException("Payment not found for payOS orderCode: " + orderCode));
        assertBookingOwnedBy(payment.getBooking(), userId);
        return checkPayOsPaymentStatus(payment);
    }

    private String checkPayOsPaymentStatus(Payment payment) {
        if (payment.getStatus() == PaymentStatus.SUCCESS) return "SUCCESS";
        if (payment.getStatus() == PaymentStatus.FAILED || payment.getStatus() == PaymentStatus.REFUNDED) return "FAILED";

        Booking booking = lockBooking(payment.getBooking().getId());
        payment.setBooking(booking);

        Long orderCode = Long.parseLong(payment.getTransactionCode().substring("PAYOS_".length()));
        String status = payOsClient.getPaymentStatus(orderCode);
        applyPayOsStatus(payment, status, Map.of("payOsStatus", status));
        if (payment.getStatus() == PaymentStatus.SUCCESS) return "SUCCESS";
        if (payment.getStatus() == PaymentStatus.FAILED) return "FAILED";
        return "PENDING";
    }

    private void applyPayOsStatus(Payment payment, String status, Map<String, Object> rawData) {
        if (payment.getStatus() == PaymentStatus.SUCCESS || payment.getStatus() == PaymentStatus.REFUNDED) {
            return;
        }
        payment.setRawResponse(appendRawResponse(payment.getRawResponse(), toJson(Map.of("payOs", rawData))));
        if ("PAID".equalsIgnoreCase(status) || "SUCCESS".equalsIgnoreCase(status)) {
            payment.setStatus(PaymentStatus.SUCCESS);
            payment.setPaidAt(LocalDateTime.now());
            finalizeSuccessfulPayment(payment);
        } else if ("CANCELLED".equalsIgnoreCase(status) || "FAILED".equalsIgnoreCase(status) || "EXPIRED".equalsIgnoreCase(status)) {
            payment.setStatus(PaymentStatus.FAILED);
            finalizeFailedPayment(payment);
        } else {
            payment.setStatus(PaymentStatus.PENDING);
        }
        paymentRepository.save(payment);
    }

    @Override
    @Transactional
    public CreateSePayQrResponse createSePayQrPayment(Long bookingId) {
        Booking booking = getBookingForPayment(bookingId);
        return createSePayQrPayment(booking);
    }

    @Override
    @Transactional
    public CreateSePayQrResponse createSePayQrPayment(Long bookingId, Long userId) {
        Booking booking = getBookingForPayment(bookingId);
        assertBookingOwnedBy(booking, userId);
        return createSePayQrPayment(booking);
    }

    private CreateSePayQrResponse createSePayQrPayment(Booking booking) {
        if (booking.getStatus() != BookingStatus.CONFIRMED && booking.getStatus() != BookingStatus.PENDING) {
            throw new BusinessException("Invalid booking status for payment");
        }

        booking.setStatus(BookingStatus.PENDING);
        if (booking.getExpiresAt() == null) {
            booking.setExpiresAt(LocalDateTime.now().plusMinutes(SEPAY_PAYMENT_WINDOW_MINUTES));
        }
        bookingRepository.save(booking);

        String transactionCode = "SEPAY_" + booking.getBookingCode();
        String transferContent = sePayClient.buildTransferContent(booking.getBookingCode());
        String qrUrl = sePayClient.generateQrUrl(booking.getBookingCode(), booking.getFinalAmount());

        Payment payment = paymentRepository.findWithLockByTransactionCode(transactionCode)
                .orElseGet(() -> Payment.builder()
                        .booking(booking)
                        .provider(PaymentProvider.SEPAY)
                        .transactionCode(transactionCode)
                        .createdAt(LocalDateTime.now())
                        .build());

        if (payment.getStatus() == PaymentStatus.SUCCESS) {
            throw new BusinessException("Booking is already paid");
        }

        payment.setBooking(booking);
        payment.setProvider(PaymentProvider.SEPAY);
        payment.setTransactionCode(transactionCode);
        payment.setAmount(booking.getFinalAmount());
        payment.setStatus(PaymentStatus.PENDING);
        payment.setPaidAt(null);
        payment.setUpdatedAt(LocalDateTime.now());

        paymentRepository.save(payment);
        return new CreateSePayQrResponse(qrUrl, booking.getBookingCode(), booking.getFinalAmount(), transferContent);
    }

    @Override
    @Transactional
    public String checkSePayPaymentStatus(String orderCode) {
        Payment payment = findSePayPaymentByOrderCode(orderCode);
        return checkSePayPaymentStatus(payment);
    }

    @Override
    @Transactional
    public String checkSePayPaymentStatus(String orderCode, Long userId) {
        Payment payment = findSePayPaymentByOrderCode(orderCode);
        assertBookingOwnedBy(payment.getBooking(), userId);
        return checkSePayPaymentStatus(payment);
    }

    private Payment findSePayPaymentByOrderCode(String orderCode) {
        String cleanOrderCode = orderCode;
        if (orderCode != null && orderCode.startsWith("MOV_")) {
            cleanOrderCode = orderCode.substring(4);
        }
        List<Payment> sePayPayments = paymentRepository.findByBookingBookingCodeAndProvider(cleanOrderCode, PaymentProvider.SEPAY);
        if (!sePayPayments.isEmpty()) {
            return paymentRepository.findWithLockById(sePayPayments.get(0).getId()).orElse(sePayPayments.get(0));
        }
        Payment fallback = paymentRepository.findByBookingBookingCode(cleanOrderCode).stream()
                .findFirst()
                .orElseThrow(() -> new ResourceNotFoundException("Payment not found for orderCode: " + orderCode));
        return paymentRepository.findWithLockById(fallback.getId()).orElse(fallback);
    }

    private String checkSePayPaymentStatus(Payment payment) {
        if (payment.getStatus() == PaymentStatus.SUCCESS) {
            return "SUCCESS";
        }
        if (payment.getStatus() == PaymentStatus.FAILED || payment.getStatus() == PaymentStatus.REFUNDED) {
            return "FAILED";
        }
        Booking booking = lockBooking(payment.getBooking().getId());
        payment.setBooking(booking);
        if (booking.getStatus() == BookingStatus.EXPIRED || booking.getStatus() == BookingStatus.CANCELLED) {
            return "FAILED";
        }
        if (isRecentlyChecked(payment)) {
            return "PENDING";
        }

        BigDecimal requiredAmount = booking.getFinalAmount() != null ? booking.getFinalAmount() : payment.getAmount();
        Optional<SePayTransaction> matchedTransaction = sePayClient.findMatchingTransaction(
                booking.getBookingCode(),
                requiredAmount
        );
        payment.setUpdatedAt(LocalDateTime.now());

        if (matchedTransaction.isEmpty()) {
            paymentRepository.save(payment);
            return "PENDING";
        }

        SePayTransaction sePayTransaction = matchedTransaction.get();
        if (sePayTransaction.id() != null && paymentRepository.existsByStatusAndRawResponseContaining(
                PaymentStatus.SUCCESS, "\"id\":" + sePayTransaction.id())) {
            log.warn("Rejected duplicate SePay transaction id={} for booking={}", sePayTransaction.id(), booking.getBookingCode());
            paymentRepository.save(payment);
            return "PENDING";
        }

        payment.setAmount(requiredAmount);
        payment.setStatus(PaymentStatus.SUCCESS);
        payment.setPaidAt(LocalDateTime.now());
        payment.setRawResponse(toJson(Map.of("sepayTransaction", sePayTransaction)));
        finalizeSuccessfulPayment(payment);
        paymentRepository.save(payment);

        return "SUCCESS";
    }

    private void verifyWebhookSignatureIfConfigured(Map<String, String> payload) {
        if (!StringUtils.hasText(webhookSecret)) {
            throw new ForbiddenException("Payment webhook secret is not configured");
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
        boolean valid = MessageDigest.isEqual(
                providedHash.trim().toLowerCase().getBytes(StandardCharsets.UTF_8),
                expectedHash.toLowerCase().getBytes(StandardCharsets.UTF_8)
        );
        if (!valid) {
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
        return paymentRepository.findAllWithBookingAndUser().stream().map(this::mapToResponse).toList();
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
        Booking booking = lockBooking(request.bookingId());
        if (request.status() == PaymentStatus.REFUNDED) {
            throw new BusinessException("Use the refund endpoint to refund a payment");
        }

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
        applyPaymentStatus(payment, payment.getStatus(), "Payment created manually");
        return mapToResponse(payment);
    }

    @Override
    @Transactional
    public PaymentResponse updatePayment(Long id, PaymentRequest request) {
        Payment payment = paymentRepository.findWithLockById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Payment not found: " + id));
        if (request.status() == PaymentStatus.REFUNDED) {
            throw new BusinessException("Use the refund endpoint to refund a payment");
        }
        if (payment.getBooking() != null) {
            payment.setBooking(lockBooking(payment.getBooking().getId()));
        }

        if (request.provider() != null) {
            payment.setProvider(request.provider());
        }
        if (request.transactionCode() != null) {
            payment.setTransactionCode(request.transactionCode());
        }
        if (request.amount() != null) {
            payment.setAmount(request.amount());
        }
        PaymentStatus requestedStatus = request.status();
        if (request.paidAt() != null) {
            payment.setPaidAt(request.paidAt());
        }
        if (request.rawResponse() != null) {
            payment.setRawResponse(request.rawResponse());
        }

        if (requestedStatus != null) {
            applyPaymentStatus(payment, requestedStatus, "Payment status updated manually");
        } else {
            payment = paymentRepository.save(payment);
        }
        return mapToResponse(payment);
    }

    @Override
    @Transactional
    public PaymentResponse refundPayment(Long id) {
        return refundPayment(id, false, "Refunded manually");
    }

    @Override
    @Transactional
    public PaymentResponse refundPayment(Long id, boolean enforceShowtimeWindow, String auditMessage) {
        Payment payment = paymentRepository.findWithLockById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Payment not found: " + id));
        if (payment.getBooking() != null) {
            payment.setBooking(lockBooking(payment.getBooking().getId()));
        }

        if (payment.getStatus() == PaymentStatus.REFUNDED) {
            return mapToResponse(payment);
        }
        validateRefundAllowed(payment, enforceShowtimeWindow);
        applyPaymentStatus(payment, PaymentStatus.REFUNDED, auditMessage);
        payment = paymentRepository.save(payment);
        return mapToResponse(payment);
    }

    @Override
    @Transactional
    public void finalizeSuccessfulBooking(Long bookingId) {
        Booking booking = lockBooking(bookingId);
        Payment payment = paymentRepository.findByBookingId(bookingId).stream()
                .filter(item -> item.getStatus() == PaymentStatus.SUCCESS)
                .findFirst()
                .orElseThrow(() -> new BusinessException("Successful payment is required before marking booking as paid"));
        payment.setBooking(booking);
        finalizeSuccessfulPayment(payment);
        paymentRepository.save(payment);
    }

    @Override
    @Transactional
    public void mockPaymentSuccess(Long bookingId, Long userId) {
        Booking booking = getBookingForPayment(bookingId);
        assertBookingOwnedBy(booking, userId);
        if (booking.getStatus() == BookingStatus.PAID) {
            throw new BusinessException("Booking is already paid");
        }
        String transactionCode = "MOCK_" + booking.getBookingCode();
        Payment payment = paymentRepository.findWithLockByTransactionCode(transactionCode)
                .orElseGet(() -> Payment.builder()
                        .booking(booking)
                        .provider(PaymentProvider.SEPAY)
                        .transactionCode(transactionCode)
                        .amount(booking.getFinalAmount())
                        .status(PaymentStatus.SUCCESS)
                        .paidAt(LocalDateTime.now())
                        .createdAt(LocalDateTime.now())
                        .build());
        payment.setStatus(PaymentStatus.SUCCESS);
        payment.setPaidAt(LocalDateTime.now());
        payment.setTransactionCode(transactionCode);
        payment.setAmount(booking.getFinalAmount());
        finalizeSuccessfulPayment(payment);
        paymentRepository.save(payment);
    }

    @Override
    @Transactional
    public void deletePayment(Long id) {
        Payment payment = paymentRepository.findWithLockById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Payment not found: " + id));
        if (payment.getStatus() == PaymentStatus.SUCCESS || payment.getStatus() == PaymentStatus.REFUNDED) {
            throw new BusinessException("Cannot delete a successful or refunded payment record");
        }
        paymentRepository.delete(payment);
    }

    private void applyPaymentStatus(Payment payment, PaymentStatus status, String auditMessage) {
        if (payment == null || status == null) {
            return;
        }

        if (payment.getStatus() == PaymentStatus.SUCCESS && status == PaymentStatus.FAILED) {
            throw new BusinessException("Successful payments cannot be marked failed");
        }

        if (status == PaymentStatus.SUCCESS) {
            payment.setStatus(PaymentStatus.SUCCESS);
            if (payment.getPaidAt() == null) {
                payment.setPaidAt(LocalDateTime.now());
            }
            finalizeSuccessfulPayment(payment);
        } else if (status == PaymentStatus.FAILED || status == PaymentStatus.REFUNDED) {
            if (status == PaymentStatus.REFUNDED) {
                validateRefundAllowed(payment, false);
                payment.setRawResponse(appendRawResponse(payment.getRawResponse(), auditMessage));
                payment.setStatus(PaymentStatus.REFUNDED);
                finalizeRefundedPayment(payment);
            } else {
                payment.setStatus(PaymentStatus.FAILED);
                finalizeFailedPayment(payment);
            }
        } else {
            payment.setStatus(status);
        }
        paymentRepository.save(payment);
    }

    private void finalizeSuccessfulPayment(Payment payment) {
        Booking booking = payment.getBooking();
        if (booking == null) {
            throw new BusinessException("Payment is not linked to a booking");
        }
        if (booking.getStatus() == BookingStatus.PAID
                || booking.getStatus() == BookingStatus.CHECKED_IN
                || booking.getStatus() == BookingStatus.COMPLETED) {
            payment.setStatus(PaymentStatus.SUCCESS);
            if (payment.getPaidAt() == null) {
                payment.setPaidAt(LocalDateTime.now());
            }
            return;
        }
        if (booking.getStatus() == BookingStatus.CANCELLED
                || booking.getStatus() == BookingStatus.EXPIRED
                || booking.getStatus() == BookingStatus.REFUNDED) {
            throw new ConflictException("Booking " + booking.getBookingCode()
                    + " is already " + booking.getStatus() + " and cannot be finalized as PAID");
        }

        markSeatsBookedSafely(booking);
        payment.setStatus(PaymentStatus.SUCCESS);
        if (payment.getPaidAt() == null) {
            payment.setPaidAt(LocalDateTime.now());
        }
        booking.setStatus(BookingStatus.PAID);
        createTicketsIfMissing(booking);
        bookingRepository.save(booking);
        if (membershipService != null) {
            membershipService.earnPointsForBooking(booking);
        }
        sendPaymentSuccessEmail(booking);
        notifyBookingEvent(
                booking,
                "Đặt vé thành công #" + booking.getBookingCode(),
                "Thanh toán thành công cho đơn #" + booking.getBookingCode() + ". Vé điện tử đã sẵn sàng!"
        );
    }

    private void finalizeFailedPayment(Payment payment) {
        Booking booking = payment.getBooking();
        if (booking.getStatus() == BookingStatus.PAID
                || booking.getStatus() == BookingStatus.CHECKED_IN
                || booking.getStatus() == BookingStatus.COMPLETED) {
            throw new BusinessException("Paid bookings cannot be failed");
        }
        booking.setStatus(BookingStatus.CANCELLED);
        bookingRepository.save(booking);
        releaseSeatsSafely(booking);
        cancelTickets(booking);
        rollbackPromotionAndCombos(booking.getId());
        if (membershipService != null) {
            membershipService.refundSpentPointsForUnpaidBooking(booking.getId());
        }
        notifyBookingEvent(
                booking,
                "Thanh toán thất bại #" + booking.getBookingCode(),
                "Giao dịch cho đơn #" + booking.getBookingCode() + " không thành công. Ghế đã được giải phóng."
        );
    }

    private void finalizeRefundedPayment(Payment payment) {
        Booking booking = payment.getBooking();
        booking.setStatus(BookingStatus.REFUNDED);
        bookingRepository.save(booking);
        releaseSeatsSafely(booking);
        cancelTickets(booking);
        rollbackPromotionAndCombos(booking.getId());
        if (membershipService != null) {
            membershipService.reversePointsForBooking(booking);
        }
        notifyBookingEvent(
                booking,
                "Hoàn tiền thành công #" + booking.getBookingCode(),
                "Đơn đặt vé #" + booking.getBookingCode() + " đã được hoàn tiền thành công."
        );
    }

    private void notifyBookingEvent(Booking booking, String title, String message) {
        if (notificationService == null || booking == null || booking.getUser() == null) {
            return;
        }
        notificationService.createNotificationSafe(
                booking.getUser().getId(),
                title,
                message,
                NotificationType.BOOKING,
                Map.of("bookingId", booking.getId(), "bookingCode", booking.getBookingCode())
        );
    }

    private void rollbackPromotionAndCombos(Long bookingId) {
        if (promotionService != null) {
            promotionService.rollbackPromotion(bookingId);
        }
        if (comboService != null) {
            comboService.restoreConcessionStockForBooking(bookingId);
        }
    }

    private void createTicketsIfMissing(Booking booking) {
        List<BookingDetail> items = bookingDetailRepository.findByBookingId(booking.getId());
        for (BookingDetail item : items) {
            if (ticketRepository.existsByBookingDetailId(item.getId())) {
                continue;
            }
            Ticket ticket = Ticket.builder()
                    .bookingDetail(item)
                    .ticketCode("TCK_" + booking.getBookingCode() + "_" + item.getId())
                    .qrToken(UUID.randomUUID().toString())
                    .status(TicketStatus.VALID)
                    .checkedIn(false)
                    .createdAt(LocalDateTime.now())
                    .build();
            ticket.setQrUrl(buildTicketQrUrl(ticket));
            ticketRepository.save(ticket);
        }
    }

    private String buildTicketQrUrl(Ticket ticket) {
        if (!StringUtils.hasText(ticketQrCheckinUrl)) {
            return ticket.getTicketCode();
        }
        return UriComponentsBuilder.fromUriString(ticketQrCheckinUrl)
                .queryParam("ticketCode", ticket.getTicketCode())
                .queryParam("qrToken", ticket.getQrToken())
                .build()
                .toUriString();
    }

    private void cancelTickets(Booking booking) {
        List<Ticket> tickets = ticketRepository.findByBookingDetailBookingId(booking.getId());
        if (tickets.isEmpty()) {
            return;
        }
        for (Ticket ticket : tickets) {
            if (ticket.getStatus() != TicketStatus.USED) {
                ticket.setStatus(TicketStatus.CANCELLED);
            }
        }
        ticketRepository.saveAll(tickets);
    }

    private void validateRefundAllowed(Payment payment, boolean enforceShowtimeWindow) {
        Booking booking = payment.getBooking();
        if (payment.getStatus() != PaymentStatus.SUCCESS) {
            throw new BusinessException("Only successful payments can be refunded");
        }
        if (booking == null || booking.getStatus() != BookingStatus.PAID) {
            throw new BusinessException("Only paid bookings can be refunded");
        }
        assertNoUsedOrCheckedInTickets(booking);
        if (enforceShowtimeWindow) {
            LocalDateTime startTime = booking.getShowtime() != null ? booking.getShowtime().getStartTime() : null;
            if (startTime == null || startTime.isBefore(LocalDateTime.now().plusHours(12))) {
                throw new BusinessException("Paid tickets can only be cancelled at least 12 hours before showtime");
            }
        }
    }

    private void assertNoUsedOrCheckedInTickets(Booking booking) {
        boolean hasUsedTicket = ticketRepository.findByBookingDetailBookingId(booking.getId()).stream()
                .anyMatch(ticket -> ticket.getStatus() == TicketStatus.USED || Boolean.TRUE.equals(ticket.getCheckedIn()));
        if (hasUsedTicket) {
            throw new BusinessException("Cannot change booking because at least one ticket was used or checked in");
        }
    }

    private void sendPaymentSuccessEmail(Booking booking) {
        var user = booking.getUser();
        if (user == null || !StringUtils.hasText(user.getEmail())) {
            return;
        }
        String toEmail = user.getEmail();
        String bookingCode = booking.getBookingCode();
        String fullName = user.getFullName();
        String totalAmount = booking.getFinalAmount() != null ? booking.getFinalAmount() + " VND" : "0 VND";
        var showtime = booking.getShowtime();
        String movieTitle = showtime != null && showtime.getMovie() != null ? showtime.getMovie().getTitle() : "Cinema Hub";
        var room = showtime != null ? showtime.getRoom() : null;
        String roomName = room != null ? room.getName() : "-";
        String cinemaName = room != null && room.getCinema() != null ? room.getCinema().getName() : "-";
        String showtimeText = showtime != null && showtime.getStartTime() != null ? showtime.getStartTime().toString().replace('T', ' ') : "-";
        String seatCodes = bookingDetailRepository.findByBookingId(booking.getId()).stream()
                .map(d -> d.getShowtimeSeat() != null && d.getShowtimeSeat().getSeat() != null
                        ? d.getShowtimeSeat().getSeat().getRow() + d.getShowtimeSeat().getSeat().getSeatNumber() : "")
                .filter(s -> !s.isEmpty())
                .collect(java.util.stream.Collectors.joining(", "));
        String subject = "[Cinema Hub] Xác nhận đặt vé thành công - " + bookingCode;
        String body = "Xin chào " + fullName + ",\n\n"
                + "Đơn đặt vé " + bookingCode + " đã thanh toán thành công.\n"
                + "Số tiền: " + totalAmount + ".\n"
                + "Vé điện tử đã được tạo trong hệ thống.\n\n"
                + "Cảm ơn bạn đã sử dụng Cinema Hub.";
        Runnable task = () -> {
            try {
                if (emailTemplateService != null) {
                    String html = emailTemplateService.renderBookingSuccess(
                            fullName, bookingCode, movieTitle, cinemaName, roomName, showtimeText, seatCodes, totalAmount);
                    emailService.sendHtmlEmail(toEmail, subject, html, body);
                } else {
                    emailService.sendEmail(toEmail, "Thanh toán thành công - " + bookingCode, body);
                }
            } catch (Exception ex) {
                log.error("Failed to send success email for booking {}: {}", bookingCode, ex.getMessage(), ex);
            }
        };
        if (TransactionSynchronizationManager.isSynchronizationActive()) {
            TransactionSynchronizationManager.registerSynchronization(new TransactionSynchronization() {
                @Override
                public void afterCommit() {
                    task.run();
                }
            });
        } else {
            task.run();
        }
    }

    private String appendRawResponse(String rawResponse, String message) {
        ObjectNode auditEntry = objectMapper.createObjectNode();
        auditEntry.put("message", message);
        auditEntry.put("at", LocalDateTime.now().toString());

        try {
            if (!StringUtils.hasText(rawResponse)) {
                ObjectNode root = objectMapper.createObjectNode();
                ArrayNode audit = objectMapper.createArrayNode();
                audit.add(auditEntry);
                root.set("audit", audit);
                return objectMapper.writeValueAsString(root);
            }

            JsonNode existing = objectMapper.readTree(rawResponse);
            if (existing.isObject()) {
                ObjectNode root = (ObjectNode) existing;
                ArrayNode audit = root.withArray("audit");
                audit.add(auditEntry);
                return objectMapper.writeValueAsString(root);
            }

            ObjectNode root = objectMapper.createObjectNode();
            root.set("previousRawResponse", existing);
            ArrayNode audit = objectMapper.createArrayNode();
            audit.add(auditEntry);
            root.set("audit", audit);
            return objectMapper.writeValueAsString(root);
        } catch (JsonProcessingException ex) {
            ObjectNode root = objectMapper.createObjectNode();
            root.put("previousRawResponse", rawResponse);
            ArrayNode audit = objectMapper.createArrayNode();
            audit.add(auditEntry);
            root.set("audit", audit);
            try {
                return objectMapper.writeValueAsString(root);
            } catch (JsonProcessingException serializationEx) {
                throw new BusinessException("Cannot append payment audit info");
            }
        }
    }

    private String buildPayOsTransactionCode(Long orderCode) {
        return "PAYOS_" + orderCode;
    }

    private Long buildUniquePayOsOrderCode(Long bookingId) {
        long suffix = System.currentTimeMillis() % 100_000L;
        return bookingId * 100_000L + suffix;
    }

    private String validateRedirectUrl(String requestedUrl, String defaultUrl) {
        if (!StringUtils.hasText(requestedUrl)) {
            return defaultUrl;
        }
        try {
            URI candidate = URI.create(requestedUrl.trim());
            String scheme = candidate.getScheme();
            String host = candidate.getHost();
            if (scheme == null || host == null || (!"http".equalsIgnoreCase(scheme) && !"https".equalsIgnoreCase(scheme))) {
                throw new BusinessException("Invalid payment redirect URL");
            }
            URI configuredDefault = URI.create(defaultUrl);
            boolean matchesDefaultHost = configuredDefault.getHost() != null
                    && configuredDefault.getHost().equalsIgnoreCase(host);
            boolean isLocalDev = LOCAL_DEV_HOSTS.contains(host.toLowerCase());
            if (!matchesDefaultHost && !isLocalDev) {
                throw new ForbiddenException("Redirect URL domain is not allowed");
            }
            return candidate.toString();
        } catch (IllegalArgumentException ex) {
            throw new BusinessException("Invalid payment redirect URL");
        }
    }

    private BigDecimal parseAmount(String rawAmount) {
        try {
            return new BigDecimal(rawAmount.trim());
        } catch (NumberFormatException ex) {
            throw new BusinessException("Invalid payment amount format");
        }
    }

    private void verifyWebhookAmount(BigDecimal paidAmount, BigDecimal expectedAmount) {
        if (paidAmount == null || expectedAmount == null || paidAmount.compareTo(expectedAmount) < 0) {
            throw new BusinessException("Paid amount does not match booking final amount");
        }
    }

    private String appendBookingId(String url, Long bookingId) {
        if (!StringUtils.hasText(url) || bookingId == null || url.contains("bookingId=")) {
            return url;
        }
        String separator = url.contains("?") ? "&" : "?";
        return url + separator + "bookingId=" + bookingId;
    }

    private String extractPayOsCheckoutUrl(String rawResponse) {
        if (!StringUtils.hasText(rawResponse)) {
            return null;
        }
        try {
            JsonNode root = objectMapper.readTree(rawResponse);
            return root.path("payOsPaymentLink").path("checkoutUrl").asText(null);
        } catch (JsonProcessingException ex) {
            return null;
        }
    }

    private Booking lockBooking(Long bookingId) {
        return bookingRepository.findByIdWithLock(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));
    }

    private Booking getBookingForPayment(Long bookingId) {
        Booking booking = lockBooking(bookingId);
        if ((booking.getStatus() == BookingStatus.PENDING || booking.getStatus() == BookingStatus.CONFIRMED)
                && booking.getExpiresAt() != null
                && !booking.getExpiresAt().isAfter(LocalDateTime.now())) {
            throw new BusinessException("Booking has expired");
        }
        return booking;
    }

    private void assertBookingOwnedBy(Booking booking, Long userId) {
        if (booking == null || booking.getUser() == null || !booking.getUser().getId().equals(userId)) {
            throw new ForbiddenException("You do not own this booking");
        }
    }

    private void markSeatsBookedSafely(Booking booking) {
        List<BookingDetail> items = bookingDetailRepository.findByBookingId(booking.getId());
        List<Long> showtimeSeatIds = items.stream()
                .map(BookingDetail::getShowtimeSeat)
                .filter(s -> s != null && s.getId() != null)
                .map(ShowtimeSeat::getId)
                .distinct()
                .toList();
        if (showtimeSeatIds.isEmpty()) {
            return;
        }

        List<ShowtimeSeat> seats = showtimeSeatRepository.findWithLockByIdInOrderByIdAsc(showtimeSeatIds);
        for (ShowtimeSeat seat : seats) {
            boolean ownedByAnotherBooking = bookingDetailRepository.existsActiveBookingForSeatExcludingBooking(
                    seat.getId(), booking.getId(), ACTIVE_SEAT_OWNER_STATUSES);
            if (ownedByAnotherBooking || seat.getStatus() == ShowtimeSeatStatus.BOOKED) {
                throw new ConflictException("One or more seats in booking " + booking.getBookingCode()
                        + " are already held or booked by another booking");
            }
        }

        Long showtimeId = booking.getShowtime() != null ? booking.getShowtime().getId() : null;
        for (ShowtimeSeat seat : seats) {
            seat.setStatus(ShowtimeSeatStatus.BOOKED);
            seat.setBookedAt(LocalDateTime.now());
            seat.setHeldBy(null);
            seat.setHeldUntil(null);
        }
        showtimeSeatRepository.saveAll(seats);

        if (showtimeId != null && seatEventPublisher != null) {
            seats.forEach(seat -> {
                Long seatEntityId = seat.getSeat() != null ? seat.getSeat().getId() : seat.getId();
                seatEventPublisher.publish(showtimeId, seatEntityId, ShowtimeSeatStatus.BOOKED);
            });
        }
    }

    private void releaseSeatsSafely(Booking booking) {
        List<BookingDetail> items = bookingDetailRepository.findByBookingId(booking.getId());
        List<Long> showtimeSeatIds = items.stream()
                .map(BookingDetail::getShowtimeSeat)
                .filter(s -> s != null && s.getId() != null)
                .map(ShowtimeSeat::getId)
                .distinct()
                .toList();
        if (showtimeSeatIds.isEmpty()) {
            return;
        }

        List<ShowtimeSeat> seats = showtimeSeatRepository.findWithLockByIdInOrderByIdAsc(showtimeSeatIds);
        List<ShowtimeSeat> seatsToRelease = seats.stream()
                .filter(seat -> !bookingDetailRepository.existsActiveBookingForSeatExcludingBooking(
                        seat.getId(), booking.getId(), ACTIVE_SEAT_OWNER_STATUSES))
                .toList();
        if (seatsToRelease.isEmpty()) {
            return;
        }

        for (ShowtimeSeat seat : seatsToRelease) {
            seat.setStatus(ShowtimeSeatStatus.AVAILABLE);
            seat.setBookedAt(null);
            seat.setHeldBy(null);
            seat.setHeldUntil(null);
        }
        showtimeSeatRepository.saveAll(seatsToRelease);

        Long showtimeId = booking.getShowtime() != null ? booking.getShowtime().getId() : null;
        if (showtimeId != null && seatEventPublisher != null) {
            seatsToRelease.forEach(seat -> {
                Long seatEntityId = seat.getSeat() != null ? seat.getSeat().getId() : seat.getId();
                seatEventPublisher.publish(showtimeId, seatEntityId, ShowtimeSeatStatus.AVAILABLE);
            });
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
