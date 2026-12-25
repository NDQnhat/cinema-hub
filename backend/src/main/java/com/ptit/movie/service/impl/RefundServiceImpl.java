package com.ptit.movie.service.impl;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.ptit.movie.dto.response.PaymentResponse;
import com.ptit.movie.dto.response.RefundRequestResponse;
import com.ptit.movie.entity.AuditLog;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.Payment;
import com.ptit.movie.entity.RefundRequest;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.NotificationType;
import com.ptit.movie.entity.enums.PaymentStatus;
import com.ptit.movie.entity.enums.RefundRequestStatus;
import com.ptit.movie.entity.enums.TicketStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ConflictException;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.AuditLogRepository;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.PaymentRepository;
import com.ptit.movie.repository.RefundRequestRepository;
import com.ptit.movie.repository.TicketRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.EmailService;
import com.ptit.movie.service.EmailTemplateService;
import com.ptit.movie.service.NotificationService;
import com.ptit.movie.service.PaymentService;
import com.ptit.movie.service.RefundService;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.transaction.support.TransactionSynchronization;
import org.springframework.transaction.support.TransactionSynchronizationManager;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

@Service
@RequiredArgsConstructor
@Slf4j
public class RefundServiceImpl implements RefundService {

    private final RefundRequestRepository refundRequestRepository;
    private final BookingRepository bookingRepository;
    private final PaymentRepository paymentRepository;
    private final TicketRepository ticketRepository;
    private final UserRepository userRepository;
    private final PaymentService paymentService;
    private final AuditLogRepository auditLogRepository;
    private final ObjectMapper objectMapper;

    @Autowired(required = false)
    private EmailService emailService;

    @Autowired(required = false)
    private EmailTemplateService emailTemplateService;

    @Autowired(required = false)
    private NotificationService notificationService;

    @Override
    @Transactional
    public RefundRequestResponse submitRefundRequest(Long bookingId, Long userId, String reason) {
        if (reason == null || reason.isBlank()) {
            throw new BusinessException("Vui lòng nhập lý do yêu cầu hoàn tiền");
        }
        Booking booking = bookingRepository.findByIdWithLock(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Không tìm thấy đơn đặt vé: " + bookingId));

        if (booking.getUser() == null || !booking.getUser().getId().equals(userId)) {
            throw new ForbiddenException("Bạn không có quyền gửi yêu cầu hoàn tiền cho đơn này");
        }
        if (booking.getStatus() != BookingStatus.PAID) {
            throw new BusinessException("Chỉ đơn đặt vé đã thanh toán (PAID) mới có thể gửi yêu cầu hoàn tiền");
        }

        boolean hasUsedTicket = ticketRepository.findByBookingDetailBookingId(bookingId).stream()
                .anyMatch(t -> t.getStatus() == TicketStatus.USED || Boolean.TRUE.equals(t.getCheckedIn()));
        if (hasUsedTicket) {
            throw new BusinessException("Không thể hoàn tiền vì vé đã được soát vào rạp");
        }

        LocalDateTime startTime = booking.getShowtime() != null ? booking.getShowtime().getStartTime() : null;
        if (startTime == null || LocalDateTime.now().isAfter(startTime.minusHours(12))) {
            throw new BusinessException("Chỉ có thể gửi yêu cầu hoàn tiền trước giờ chiếu tối thiểu 12 giờ");
        }

        if (refundRequestRepository.existsByBookingIdAndStatusIn(
                bookingId, List.of(RefundRequestStatus.PENDING, RefundRequestStatus.APPROVED))) {
            throw new ConflictException("Đơn đặt vé này đã có yêu cầu hoàn tiền đang chờ duyệt hoặc đã hoàn tất");
        }

        Payment successPayment = paymentRepository.findByBookingId(bookingId).stream()
                .filter(p -> p.getStatus() == PaymentStatus.SUCCESS)
                .findFirst()
                .orElseThrow(() -> new BusinessException("Không tìm thấy giao dịch thanh toán hợp lệ cho đơn đặt vé này"));

        BigDecimal amount = booking.getFinalAmount() != null ? booking.getFinalAmount() : successPayment.getAmount();

        RefundRequest saved = refundRequestRepository.save(RefundRequest.builder()
                .booking(booking)
                .user(booking.getUser())
                .payment(successPayment)
                .amount(amount != null ? amount : BigDecimal.ZERO)
                .reason(reason.trim())
                .status(RefundRequestStatus.PENDING)
                .createdAt(LocalDateTime.now())
                .build());

        if (notificationService != null) {
            notificationService.createNotificationSafe(
                    userId,
                    "Đã tiếp nhận yêu cầu hoàn tiền #" + booking.getBookingCode(),
                    "Yêu cầu hoàn tiền của bạn đang chờ Quản trị viên xét duyệt.",
                    NotificationType.BOOKING,
                    Map.of("bookingId", booking.getId(), "bookingCode", booking.getBookingCode(), "refundRequestId", saved.getId())
            );
        }

        return mapToResponse(saved);
    }

    @Override
    @Transactional(readOnly = true)
    public RefundRequestResponse getLatestRefundRequestForBooking(Long bookingId, Long userId, boolean isAdmin) {
        Booking booking = bookingRepository.findByIdWithDetails(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Không tìm thấy đơn đặt vé: " + bookingId));
        if (!isAdmin && (booking.getUser() == null || !booking.getUser().getId().equals(userId))) {
            throw new ForbiddenException("Bạn không có quyền xem thông tin hoàn tiền của đơn này");
        }
        return refundRequestRepository.findTopByBookingIdOrderByCreatedAtDesc(bookingId)
                .map(this::mapToResponse)
                .orElse(null);
    }

    @Override
    @Transactional(readOnly = true)
    public List<RefundRequestResponse> getMyRefundRequests(Long userId) {
        return refundRequestRepository.findByUserIdWithDetails(userId).stream()
                .map(this::mapToResponse)
                .toList();
    }

    @Override
    @Transactional(readOnly = true)
    public List<RefundRequestResponse> getAllRefundRequests(RefundRequestStatus status) {
        List<RefundRequest> list = status == null
                ? refundRequestRepository.findAllWithDetails()
                : refundRequestRepository.findByStatusWithDetails(status);
        return list.stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional
    public RefundRequestResponse approveRefundRequest(Long requestId, Long adminId, String adminNote) {
        RefundRequest req = refundRequestRepository.findByIdWithLock(requestId)
                .orElseThrow(() -> new ResourceNotFoundException("Không tìm thấy yêu cầu hoàn tiền: " + requestId));

        if (req.getStatus() != RefundRequestStatus.PENDING) {
            throw new ConflictException("Yêu cầu hoàn tiền này đã được xử lý trước đó (" + req.getStatus() + ")");
        }

        User admin = userRepository.findById(adminId)
                .orElseThrow(() -> new ResourceNotFoundException("Admin not found: " + adminId));

        Booking booking = bookingRepository.findByIdWithLock(req.getBooking().getId())
                .orElseThrow(() -> new ResourceNotFoundException("Không tìm thấy booking"));

        if (booking.getStatus() == BookingStatus.REFUNDED) {
            throw new ConflictException("Đơn đặt vé đã được hoàn tiền trước đó");
        }

        Payment payment = req.getPayment();
        if (payment == null) {
            payment = paymentRepository.findByBookingId(booking.getId()).stream()
                    .filter(p -> p.getStatus() == PaymentStatus.SUCCESS)
                    .findFirst()
                    .orElseThrow(() -> new BusinessException("Không tìm thấy giao dịch thanh toán thành công"));
        }

        String note = adminNote != null && !adminNote.isBlank()
                ? adminNote.trim()
                : "Admin approved refund request #" + requestId;

        paymentService.refundPayment(payment.getId(), false, note);

        String oldJson = toJson(Map.of("status", req.getStatus().name(), "bookingStatus", "PAID"));
        req.setStatus(RefundRequestStatus.APPROVED);
        req.setAdminNote(note);
        req.setReviewedBy(admin);
        req.setReviewedAt(LocalDateTime.now());
        RefundRequest saved = refundRequestRepository.save(req);

        String newJson = toJson(Map.of(
                "status", RefundRequestStatus.APPROVED.name(),
                "bookingStatus", BookingStatus.REFUNDED.name(),
                "amount", saved.getAmount()
        ));
        saveAuditLog(admin, "REFUND_APPROVED", "refund_requests", saved.getId(), oldJson, newJson);

        sendRefundOutcomeEmailAndNotification(booking, saved, true, note);
        return mapToResponse(saved);
    }

    @Override
    @Transactional
    public RefundRequestResponse rejectRefundRequest(Long requestId, Long adminId, String adminNote) {
        RefundRequest req = refundRequestRepository.findByIdWithLock(requestId)
                .orElseThrow(() -> new ResourceNotFoundException("Không tìm thấy yêu cầu hoàn tiền: " + requestId));

        if (req.getStatus() != RefundRequestStatus.PENDING) {
            throw new ConflictException("Yêu cầu hoàn tiền này đã được xử lý trước đó (" + req.getStatus() + ")");
        }

        User admin = userRepository.findById(adminId)
                .orElseThrow(() -> new ResourceNotFoundException("Admin not found: " + adminId));

        String note = adminNote != null && !adminNote.isBlank()
                ? adminNote.trim()
                : "Yêu cầu hoàn tiền không đáp ứng điều kiện chính sách rạp.";

        String oldJson = toJson(Map.of("status", req.getStatus().name()));
        req.setStatus(RefundRequestStatus.REJECTED);
        req.setAdminNote(note);
        req.setReviewedBy(admin);
        req.setReviewedAt(LocalDateTime.now());
        RefundRequest saved = refundRequestRepository.save(req);

        String newJson = toJson(Map.of("status", RefundRequestStatus.REJECTED.name(), "adminNote", note));
        saveAuditLog(admin, "REFUND_REJECTED", "refund_requests", saved.getId(), oldJson, newJson);

        sendRefundOutcomeEmailAndNotification(req.getBooking(), saved, false, note);
        return mapToResponse(saved);
    }

    @Override
    @Transactional
    public PaymentResponse refundDirectPaymentByAdmin(Long paymentId, Long adminId, String reason) {
        String auditMessage = reason != null && !reason.isBlank()
                ? reason.trim()
                : "Admin direct refund";
        PaymentResponse resp = paymentService.refundPayment(paymentId, false, auditMessage);

        User admin = adminId != null ? userRepository.findById(adminId).orElse(null) : null;
        saveAuditLog(
                admin,
                "DIRECT_PAYMENT_REFUND",
                "payments",
                paymentId,
                toJson(Map.of("paymentId", paymentId)),
                toJson(Map.of("status", "REFUNDED", "reason", auditMessage))
        );

        Payment payment = paymentRepository.findById(paymentId).orElse(null);
        if (payment != null && payment.getBooking() != null && payment.getBooking().getUser() != null) {
            Booking b = payment.getBooking();
            String amountText = b.getFinalAmount() != null ? String.format("%,.0fđ", b.getFinalAmount()) : "0đ";
            sendHtmlEmailAfterCommit(
                    b.getUser().getEmail(),
                    "[Cinema Hub] Xác nhận hoàn tiền đơn #" + b.getBookingCode(),
                    b.getUser().getFullName(),
                    b.getBookingCode(),
                    amountText,
                    auditMessage
            );
        }

        return resp;
    }

    private void saveAuditLog(User actor, String action, String entityName, Long entityId, String oldJson, String newJson) {
        if (auditLogRepository == null) {
            return;
        }
        try {
            auditLogRepository.save(AuditLog.builder()
                    .user(actor)
                    .action(action)
                    .entityName(entityName)
                    .entityId(entityId)
                    .oldData(oldJson)
                    .newData(newJson)
                    .createdAt(LocalDateTime.now())
                    .build());
        } catch (Exception ex) {
            log.warn("Could not write audit log action={} entityId={}", action, entityId, ex);
        }
    }

    private void sendRefundOutcomeEmailAndNotification(
            Booking booking,
            RefundRequest req,
            boolean approved,
            String note) {
        if (booking == null || booking.getUser() == null) {
            return;
        }
        User customer = booking.getUser();
        String code = booking.getBookingCode();
        String amountText = req.getAmount() != null ? String.format("%,.0fđ", req.getAmount()) : "0đ";

        if (notificationService != null) {
            notificationService.createNotificationSafe(
                    customer.getId(),
                    approved
                            ? "Yêu cầu hoàn tiền đã được duyệt #" + code
                            : "Yêu cầu hoàn tiền bị từ chối #" + code,
                    approved
                            ? "Đơn #" + code + " (" + amountText + ") đã được Admin duyệt hoàn tiền. " + note
                            : "Yêu cầu hoàn tiền cho đơn #" + code + " không được duyệt. Lý do: " + note,
                    NotificationType.BOOKING,
                    Map.of("bookingId", booking.getId(), "bookingCode", code, "refundRequestId", req.getId())
            );
        }

        String subject = approved
                ? "[Cinema Hub] Xác nhận duyệt hoàn tiền đơn #" + code
                : "[Cinema Hub] Kết quả yêu cầu hoàn tiền đơn #" + code;
        String detailText = approved
                ? "Yêu cầu hoàn tiền đã được Quản trị viên phê duyệt. Ghi chú: " + note
                : "Yêu cầu hoàn tiền đã bị từ chối. Lý do: " + note;

        sendHtmlEmailAfterCommit(customer.getEmail(), subject, customer.getFullName(), code, amountText, detailText);
    }

    private void sendHtmlEmailAfterCommit(
            String toEmail,
            String subject,
            String fullName,
            String bookingCode,
            String amountText,
            String detailText) {
        if (emailService == null || toEmail == null || toEmail.isBlank()) {
            return;
        }
        Runnable task = () -> {
            try {
                if (emailTemplateService != null) {
                    String html = emailTemplateService.renderRefundConfirmation(
                            fullName, bookingCode, amountText, detailText);
                    emailService.sendHtmlEmail(toEmail, subject, html, detailText);
                } else {
                    emailService.sendEmail(toEmail, subject, detailText);
                }
            } catch (Exception ex) {
                log.warn("Failed to send refund outcome email for booking {}", bookingCode, ex);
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

    private String toJson(Map<String, Object> data) {
        try {
            Map<String, Object> clean = new LinkedHashMap<>(data);
            return objectMapper.writeValueAsString(clean);
        } catch (JsonProcessingException ex) {
            return null;
        }
    }

    private RefundRequestResponse mapToResponse(RefundRequest r) {
        Booking b = r.getBooking();
        User u = r.getUser();
        User reviewer = r.getReviewedBy();
        return new RefundRequestResponse(
                r.getId(),
                b != null ? b.getId() : null,
                b != null ? b.getBookingCode() : null,
                b != null && b.getShowtime() != null && b.getShowtime().getMovie() != null
                        ? b.getShowtime().getMovie().getTitle()
                        : null,
                b != null && b.getShowtime() != null ? b.getShowtime().getStartTime() : null,
                u != null ? u.getId() : null,
                u != null ? u.getFullName() : null,
                u != null ? u.getEmail() : null,
                r.getPayment() != null ? r.getPayment().getId() : null,
                r.getAmount(),
                r.getReason(),
                r.getStatus(),
                r.getAdminNote(),
                reviewer != null ? reviewer.getId() : null,
                reviewer != null ? reviewer.getFullName() : null,
                r.getReviewedAt(),
                r.getCreatedAt()
        );
    }
}
