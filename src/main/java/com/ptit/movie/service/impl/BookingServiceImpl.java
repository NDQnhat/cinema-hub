package com.ptit.movie.service.impl;

import com.ptit.movie.dto.response.BookingComboItemResponse;
import com.ptit.movie.dto.response.BookingResponse;
import com.ptit.movie.dto.response.TicketResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.BookingConcession;
import com.ptit.movie.entity.BookingDetail;
import com.ptit.movie.entity.Payment;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.Ticket;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.NotificationType;
import com.ptit.movie.entity.enums.PaymentStatus;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.entity.enums.ShowtimeStatus;
import com.ptit.movie.entity.enums.TicketStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingConcessionRepository;
import com.ptit.movie.repository.BookingDetailRepository;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.PaymentRepository;
import com.ptit.movie.repository.ShowtimeRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.repository.TicketRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.BookingService;
import com.ptit.movie.service.ComboService;
import com.ptit.movie.service.EmailService;
import com.ptit.movie.service.EmailTemplateService;
import com.ptit.movie.service.MembershipService;
import com.ptit.movie.service.NotificationService;
import com.ptit.movie.service.PaymentService;
import com.ptit.movie.service.PriceConfigService;
import com.ptit.movie.service.PromotionService;
import com.ptit.movie.service.SeatEventPublisher;
import com.ptit.movie.service.SeatService;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import net.javacrumbs.shedlock.spring.annotation.SchedulerLock;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.transaction.support.TransactionSynchronization;
import org.springframework.transaction.support.TransactionSynchronizationManager;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.Collections;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import java.util.stream.Collectors;

@Service
@RequiredArgsConstructor
@Slf4j
public class BookingServiceImpl implements BookingService {

    private static final int MAX_SEATS_PER_BOOKING = 20;
    private static final List<BookingStatus> ACTIVE_SEAT_OWNER_STATUSES = List.of(
            BookingStatus.PENDING,
            BookingStatus.CONFIRMED,
            BookingStatus.PAID,
            BookingStatus.CHECKED_IN
    );

    private final BookingRepository bookingRepository;
    private final BookingDetailRepository bookingDetailRepository;
    private final ShowtimeRepository showtimeRepository;
    private final UserRepository userRepository;
    private final ShowtimeSeatRepository showtimeSeatRepository;
    private final PaymentRepository paymentRepository;
    private final TicketRepository ticketRepository;
    private final SeatService seatService;
    private final PriceConfigService priceConfigService;
    private final EmailService emailService;
    private final PaymentService paymentService;
    private final SeatEventPublisher seatEventPublisher;
    private final PromotionService promotionService;
    private final ComboService comboService;

    @Autowired(required = false)
    private BookingConcessionRepository bookingConcessionRepository;

    @Autowired(required = false)
    private EmailTemplateService emailTemplateService;

    @Autowired(required = false)
    private NotificationService notificationService;

    @Autowired(required = false)
    private MembershipService membershipService;

    // Tạo đơn đặt vé — hold ghế, snapshot giá, đặt thời hạn thanh toán 10 phút
    @Override
    @Transactional
    public BookingResponse createBooking(Long userId, Long showtimeId, List<Long> seatIds) {
        if (seatIds == null || seatIds.isEmpty()) {
            throw new BusinessException("seatIds must not be empty");
        }
        if (seatIds.size() > MAX_SEATS_PER_BOOKING) {
            throw new BusinessException("Cannot book more than " + MAX_SEATS_PER_BOOKING + " seats per booking");
        }
        if (seatIds.stream().anyMatch(id -> id == null || id <= 0)) {
            throw new BusinessException("Invalid seat id");
        }
        if (new HashSet<>(seatIds).size() != seatIds.size()) {
            throw new BusinessException("Duplicate seats are not allowed");
        }

        User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("User not found: " + userId));
        Showtime showtime = showtimeRepository.findById(showtimeId)
                .orElseThrow(() -> new ResourceNotFoundException("Showtime not found: " + showtimeId));

        if (showtime.getStatus() != ShowtimeStatus.SCHEDULED) {
            throw new BusinessException("Cannot book seats for this showtime status: " + showtime.getStatus());
        }
        if (showtime.getStartTime() == null || showtime.getStartTime().isBefore(LocalDateTime.now())) {
            throw new BusinessException("Cannot book seats for a past or ongoing showtime");
        }

        seatService.holdSeats(showtimeId, seatIds, userId);

        List<ShowtimeSeat> showtimeSeats = showtimeSeatRepository.findWithLockByShowtimeIdAndSeatIdIn(showtimeId, seatIds);
        if (showtimeSeats.size() != seatIds.size()) {
            throw new BusinessException("Some seats do not belong to this showtime");
        }

        Long showtimeRoomId = showtime.getRoom() != null ? showtime.getRoom().getId() : null;
        boolean hasSeatInWrongRoom = showtimeSeats.stream()
                .anyMatch(ss -> ss.getSeat() == null || ss.getSeat().getRoom() == null || !ss.getSeat().getRoom().getId().equals(showtimeRoomId));
        if (hasSeatInWrongRoom) {
            throw new BusinessException("Seat does not belong to showtime screen");
        }

        BigDecimal totalAmount = BigDecimal.ZERO;
        for (ShowtimeSeat ss : showtimeSeats) {
            BigDecimal ticketPrice = priceConfigService.calculateSeatPrice(showtime, ss.getSeat());
            ss.setPrice(ticketPrice);
            totalAmount = totalAmount.add(ticketPrice);
        }

        LocalDateTime now = LocalDateTime.now();
        Booking booking = Booking.builder()
                .bookingCode(UUID.randomUUID().toString().replace("-", "").substring(0, 12).toUpperCase())
                .user(user)
                .showtime(showtime)
                .subtotalTicket(totalAmount)
                .subtotalFood(BigDecimal.ZERO)
                .discountAmount(BigDecimal.ZERO)
                .finalAmount(totalAmount)
                .status(BookingStatus.PENDING)
                .expiresAt(now.plusMinutes(10))
                .createdAt(now)
                .build();

        booking = bookingRepository.save(booking);

        for (ShowtimeSeat ss : showtimeSeats) {
            ss.setHeldUntil(booking.getExpiresAt());
            BookingDetail item = BookingDetail.builder()
                    .booking(booking)
                    .showtimeSeat(ss)
                    .ticketPrice(ss.getPrice())
                    .createdAt(now)
                    .build();
            bookingDetailRepository.save(item);
        }
        showtimeSeatRepository.saveAll(showtimeSeats);

        emailService.sendBookingCreatedEmail(booking);
        notifyBookingLifecycle(
                booking,
                "Giữ ghế thành công #" + booking.getBookingCode(),
                "Đơn đặt vé #" + booking.getBookingCode() + " đã được tạo. Vui lòng hoàn tất thanh toán trước khi hết hạn."
        );

        return mapToResponse(booking);
    }

    @Override
    @Transactional
    public void confirmBooking(Long bookingId) {
        Booking booking = findBookingForUpdate(bookingId);
        if (booking.getStatus() != BookingStatus.PENDING) {
            throw new BusinessException("Booking cannot be confirmed");
        }
        if (booking.getExpiresAt() != null && !booking.getExpiresAt().isAfter(LocalDateTime.now())) {
            throw new BusinessException("Booking has expired");
        }
        booking.setStatus(BookingStatus.CONFIRMED);
        bookingRepository.save(booking);
    }

    @Override
    @Transactional
    public void confirmBooking(Long bookingId, Long userId) {
        Booking booking = findBookingForUpdate(bookingId);
        if (booking.getUser() == null || !booking.getUser().getId().equals(userId)) {
            throw new ForbiddenException("You do not own this booking");
        }
        if (booking.getStatus() != BookingStatus.PENDING) {
            throw new BusinessException("Booking cannot be confirmed");
        }
        if (booking.getExpiresAt() != null && !booking.getExpiresAt().isAfter(LocalDateTime.now())) {
            throw new BusinessException("Booking has expired");
        }
        booking.setStatus(BookingStatus.CONFIRMED);
        bookingRepository.save(booking);
    }

    @Override
    @Transactional
    public void cancelBooking(Long bookingId, Long userId) {
        Booking booking = findBookingForUpdate(bookingId);
        if (booking.getUser() == null || !booking.getUser().getId().equals(userId)) {
            throw new ForbiddenException("You do not own this booking");
        }
        if (booking.getStatus() == BookingStatus.PAID) {
            throw new BusinessException("Đơn đặt vé đã thanh toán cần gửi yêu cầu hoàn tiền qua /bookings/" + bookingId + "/refund-request để Quản trị viên xét duyệt");
        }
        if (booking.getStatus() != BookingStatus.PENDING && booking.getStatus() != BookingStatus.CONFIRMED) {
            throw new BusinessException("Booking cannot be cancelled");
        }

        assertNoUsedOrCheckedInTickets(bookingId);
        booking.setStatus(BookingStatus.CANCELLED);
        bookingRepository.save(booking);

        cancelTicketsForBooking(bookingId);
        failPendingPaymentsForBooking(bookingId);
        releaseSeatsForBooking(bookingId);
        promotionService.rollbackPromotion(bookingId);
        restoreCombosSafely(bookingId);
        refundPointsSafely(bookingId);
        notifyBookingLifecycle(
                booking,
                "Hủy đơn đặt vé #" + booking.getBookingCode(),
                "Đơn đặt vé #" + booking.getBookingCode() + " đã được hủy và ghế đã được giải phóng."
        );
    }

    @Override
    @Transactional
    public void expireBooking(Long bookingId, Long userId) {
        Booking booking = findBookingForUpdate(bookingId);
        if (booking.getUser() == null || !booking.getUser().getId().equals(userId)) {
            throw new ForbiddenException("You do not own this booking");
        }
        if (booking.getStatus() == BookingStatus.EXPIRED || booking.getStatus() == BookingStatus.CANCELLED) {
            return;
        }
        if (booking.getStatus() == BookingStatus.PAID || booking.getStatus() == BookingStatus.CHECKED_IN) {
            throw new BusinessException("Paid booking cannot be expired");
        }
        if (booking.getExpiresAt() == null || booking.getExpiresAt().isAfter(LocalDateTime.now())) {
            throw new BusinessException("Booking has not expired yet");
        }
        expireUnpaidBooking(booking);
        bookingRepository.save(booking);
    }

    @Override
    @Transactional
    public void cancelPaidBooking(Long bookingId, Long userId) {
        Booking booking = findBookingForUpdate(bookingId);
        if (booking.getUser() == null || !booking.getUser().getId().equals(userId)) {
            throw new ForbiddenException("You do not own this booking");
        }
        if (booking.getStatus() != BookingStatus.PAID) {
            throw new BusinessException("Only paid bookings can be refunded");
        }
        Payment payment = paymentRepository.findByBookingId(bookingId).stream()
                .filter(item -> item.getStatus() == PaymentStatus.SUCCESS)
                .findFirst()
                .orElseThrow(() -> new ResourceNotFoundException("Successful payment not found for booking: " + bookingId));

        paymentService.refundPayment(payment.getId(), true, "Refunded by customer cancellation");
        sendRefundEmail(booking);
    }

    // [BACKGROUND JOB] Quét mỗi 60s các đơn PENDING/CONFIRMED đã quá hạn expiresAt, giải phóng ghế an toàn
    @Override
    @Transactional
    @Scheduled(fixedRate = 60 * 1000)
    @SchedulerLock(name = "cancelExpiredBookings", lockAtMostFor = "50s", lockAtLeastFor = "10s")
    public void cancelExpiredBookings() {
        LocalDateTime now = LocalDateTime.now();
        List<Booking> expiredCandidates = bookingRepository.findByStatusInAndExpiresAtBefore(
                List.of(BookingStatus.PENDING, BookingStatus.CONFIRMED), now);
        for (Booking candidate : expiredCandidates) {
            Booking locked = bookingRepository.findByIdWithLock(candidate.getId()).orElse(null);
            if (locked == null) {
                continue;
            }
            if ((locked.getStatus() == BookingStatus.PENDING || locked.getStatus() == BookingStatus.CONFIRMED)
                    && locked.getExpiresAt() != null
                    && !locked.getExpiresAt().isAfter(now)) {
                expireUnpaidBooking(locked);
                bookingRepository.save(locked);
            }
        }
    }

    @Override
    @Transactional
    public void updateBookingStatus(Long bookingId, BookingStatus status) {
        if (status == null) {
            throw new BusinessException("Status is required");
        }
        Booking booking = findBookingForUpdate(bookingId);

        if (booking.getStatus() == status) {
            return;
        }

        if (status == BookingStatus.PAID) {
            paymentService.finalizeSuccessfulBooking(bookingId);
            return;
        }

        if (status == BookingStatus.REFUNDED) {
            Payment payment = paymentRepository.findByBookingId(bookingId).stream()
                    .filter(item -> item.getStatus() == PaymentStatus.SUCCESS)
                    .findFirst()
                    .orElseThrow(() -> new BusinessException("Successful payment is required before refunding booking"));
            paymentService.refundPayment(payment.getId(), false, "Refunded by booking status update");
            return;
        }

        if ((status == BookingStatus.CANCELLED || status == BookingStatus.EXPIRED)
                && (booking.getStatus() == BookingStatus.PAID || booking.getStatus() == BookingStatus.CHECKED_IN)) {
            throw new BusinessException("Paid bookings must be refunded instead of cancelled or expired");
        }

        if (status == BookingStatus.CANCELLED || status == BookingStatus.EXPIRED) {
            assertNoUsedOrCheckedInTickets(bookingId);
            booking.setStatus(status);
            bookingRepository.save(booking);
            cancelTicketsForBooking(bookingId);
            failPendingPaymentsForBooking(bookingId);
            releaseSeatsForBooking(bookingId);
            promotionService.rollbackPromotion(bookingId);
            restoreCombosSafely(bookingId);
            refundPointsSafely(bookingId);
            return;
        }

        booking.setStatus(status);
        bookingRepository.save(booking);
    }

    @Override
    @Transactional
    public void deleteBookingByAdmin(Long bookingId) {
        Booking booking = findBookingForUpdate(bookingId);
        if (booking.getStatus() == BookingStatus.PAID
                || booking.getStatus() == BookingStatus.CHECKED_IN
                || booking.getStatus() == BookingStatus.COMPLETED
                || booking.getStatus() == BookingStatus.REFUNDED) {
            throw new BusinessException("Cannot hard-delete a paid, checked-in, completed, or refunded booking");
        }

        booking.setStatus(BookingStatus.CANCELLED);
        bookingRepository.save(booking);
        releaseSeatsForBooking(bookingId);
        promotionService.rollbackPromotion(bookingId);
        restoreCombosSafely(bookingId);
        List<BookingDetail> items = bookingDetailRepository.findByBookingId(bookingId);
        bookingDetailRepository.deleteAll(items);
        bookingRepository.delete(booking);
    }

    @Override
    @Transactional(readOnly = true)
    public List<BookingResponse> getAllBookings() {
        List<Booking> bookings = bookingRepository.findAllWithDetails();
        return mapBookingsBatch(bookings);
    }

    @Override
    @Transactional(readOnly = true)
    public BookingResponse getBookingById(Long bookingId) {
        Booking booking = bookingRepository.findByIdWithDetails(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));
        return mapToResponse(booking);
    }

    @Override
    @Transactional(readOnly = true)
    public List<BookingResponse> getBookingsByUserId(Long userId) {
        List<Booking> bookings = bookingRepository.findByUserIdWithDetails(userId);
        return mapBookingsBatch(bookings);
    }

    private Booking findBookingForUpdate(Long bookingId) {
        return bookingRepository.findByIdWithLock(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));
    }

    private void releaseSeatsForBooking(Long bookingId) {
        List<BookingDetail> items = bookingDetailRepository.findByBookingId(bookingId);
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
        if (seats.isEmpty()) {
            return;
        }

        List<ShowtimeSeat> seatsToRelease = seats.stream()
                .filter(seat -> !bookingDetailRepository.existsActiveBookingForSeatExcludingBooking(
                        seat.getId(), bookingId, ACTIVE_SEAT_OWNER_STATUSES))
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

        if (seatEventPublisher != null) {
            seatsToRelease.forEach(seat -> {
                if (seat.getShowtime() != null) {
                    Long seatEntityId = seat.getSeat() != null ? seat.getSeat().getId() : seat.getId();
                    seatEventPublisher.publish(seat.getShowtime().getId(), seatEntityId, ShowtimeSeatStatus.AVAILABLE);
                }
            });
        }
    }

    private void expireUnpaidBooking(Booking booking) {
        if (booking.getStatus() != BookingStatus.PENDING && booking.getStatus() != BookingStatus.CONFIRMED) {
            return;
        }
        assertNoUsedOrCheckedInTickets(booking.getId());
        booking.setStatus(BookingStatus.EXPIRED);
        bookingRepository.save(booking);
        cancelTicketsForBooking(booking.getId());
        failPendingPaymentsForBooking(booking.getId());
        releaseSeatsForBooking(booking.getId());
        promotionService.rollbackPromotion(booking.getId());
        restoreCombosSafely(booking.getId());
        refundPointsSafely(booking.getId());
        notifyBookingLifecycle(
                booking,
                "Đơn đặt vé #" + booking.getBookingCode() + " đã hết hạn",
                "Thời gian giữ ghế cho đơn #" + booking.getBookingCode() + " đã kết thúc."
        );
    }

    private void notifyBookingLifecycle(Booking booking, String title, String message) {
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

    private void restoreCombosSafely(Long bookingId) {
        if (comboService != null) {
            comboService.restoreConcessionStockForBooking(bookingId);
        }
    }

    private void refundPointsSafely(Long bookingId) {
        if (membershipService != null) {
            membershipService.refundSpentPointsForUnpaidBooking(bookingId);
        }
    }

    private void failPendingPaymentsForBooking(Long bookingId) {
        if (paymentRepository == null) {
            return;
        }
        List<Payment> pendingPayments = paymentRepository.findByBookingId(bookingId).stream()
                .filter(payment -> payment.getStatus() == PaymentStatus.PENDING)
                .toList();
        if (pendingPayments.isEmpty()) {
            return;
        }
        for (Payment payment : pendingPayments) {
            payment.setStatus(PaymentStatus.FAILED);
            payment.setUpdatedAt(LocalDateTime.now());
        }
        paymentRepository.saveAll(pendingPayments);
    }

    private void assertNoUsedOrCheckedInTickets(Long bookingId) {
        boolean hasUsedTicket = ticketRepository.findByBookingDetailBookingId(bookingId).stream()
                .anyMatch(ticket -> ticket.getStatus() == TicketStatus.USED || Boolean.TRUE.equals(ticket.getCheckedIn()));
        if (hasUsedTicket) {
            throw new BusinessException("Cannot change booking because at least one ticket was used or checked in");
        }
    }

    private void cancelTicketsForBooking(Long bookingId) {
        assertNoUsedOrCheckedInTickets(bookingId);
        List<Ticket> tickets = ticketRepository.findByBookingDetailBookingId(bookingId);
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

    private void sendRefundEmail(Booking booking) {
        User user = booking.getUser();
        if (user == null || user.getEmail() == null || user.getEmail().isBlank()) {
            return;
        }
        String toEmail = user.getEmail();
        String bookingCode = booking.getBookingCode();
        String fullName = user.getFullName();
        String amountText = booking.getFinalAmount() != null ? booking.getFinalAmount() + " VND" : "0 VND";
        Runnable task = () -> {
            try {
                String subject = "[Cinema Hub] Xác nhận hủy vé và hoàn tiền - " + bookingCode;
                if (emailTemplateService != null) {
                    String html = emailTemplateService.renderRefundConfirmation(
                            fullName, bookingCode, amountText, "Đơn đặt vé đã được hủy và hoàn tiền.");
                    String plain = "Đơn đặt vé " + bookingCode + " đã được hủy và ghi nhận hoàn tiền.";
                    emailService.sendHtmlEmail(toEmail, subject, html, plain);
                } else {
                    emailService.sendEmail(
                            toEmail,
                            "Đã hủy vé và hoàn tiền - " + bookingCode,
                            "Đơn đặt vé " + bookingCode + " đã được hủy và ghi nhận hoàn tiền."
                    );
                }
            } catch (Exception ex) {
                log.warn("Cannot send refund email for booking {}", bookingCode, ex);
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

    private List<BookingResponse> mapBookingsBatch(List<Booking> bookings) {
        if (bookings.isEmpty()) {
            return List.of();
        }
        List<Long> bookingIds = bookings.stream().map(Booking::getId).toList();
        Map<Long, List<BookingDetail>> detailsByBooking = bookingDetailRepository
                .findByBookingIdInWithSeatDetails(bookingIds)
                .stream()
                .collect(Collectors.groupingBy(d -> d.getBooking().getId()));
        Map<Long, List<Ticket>> ticketsByBooking = ticketRepository
                .findByBookingDetailBookingIdIn(bookingIds)
                .stream()
                .collect(Collectors.groupingBy(t -> t.getBookingDetail().getBooking().getId()));
        Map<Long, List<BookingConcession>> concessionsByBooking = bookingConcessionRepository != null
                ? bookingConcessionRepository.findByBookingIdInWithConcession(bookingIds)
                        .stream()
                        .collect(Collectors.groupingBy(bc -> bc.getBooking().getId()))
                : Collections.emptyMap();

        return bookings.stream()
                .map(b -> mapToResponse(
                        b,
                        detailsByBooking.getOrDefault(b.getId(), Collections.emptyList()),
                        ticketsByBooking.getOrDefault(b.getId(), Collections.emptyList()),
                        concessionsByBooking.getOrDefault(b.getId(), Collections.emptyList())))
                .toList();
    }

    private BookingResponse mapToResponse(Booking booking) {
        List<BookingDetail> details = bookingDetailRepository.findByBookingId(booking.getId());
        List<Ticket> ticketList = ticketRepository.findByBookingDetailBookingId(booking.getId());
        List<BookingConcession> concessionList = bookingConcessionRepository != null
                ? bookingConcessionRepository.findByBookingId(booking.getId())
                : List.of();
        return mapToResponse(booking, details, ticketList, concessionList);
    }

    private BookingResponse mapToResponse(
            Booking booking,
            List<BookingDetail> details,
            List<Ticket> ticketList,
            List<BookingConcession> concessionList) {
        Showtime showtime = booking.getShowtime();
        var room = showtime != null ? showtime.getRoom() : null;
        var cinema = room != null ? room.getCinema() : null;
        var user = booking.getUser();
        var movie = showtime != null ? showtime.getMovie() : null;
        Long movieId = movie != null ? movie.getId() : null;
        String movieTitle = movie != null ? movie.getTitle() : "N/A";
        String moviePoster = movie != null ? movie.getPosterUrl() : null;

        String seatCodes = details.stream()
                .map(d -> d.getShowtimeSeat() != null && d.getShowtimeSeat().getSeat() != null
                        ? d.getShowtimeSeat().getSeat().getRow() + d.getShowtimeSeat().getSeat().getSeatNumber() : "")
                .filter(c -> !c.isEmpty())
                .collect(Collectors.joining(", "));

        int totalSeats = details.size();
        LocalDateTime refundDeadline = showtime != null && showtime.getStartTime() != null
                ? showtime.getStartTime().minusHours(12)
                : null;
        boolean refundable = booking.getStatus() == BookingStatus.PAID
                && refundDeadline != null
                && LocalDateTime.now().isBefore(refundDeadline)
                && ticketList.stream()
                .noneMatch(ticket -> ticket.getStatus() == TicketStatus.USED || Boolean.TRUE.equals(ticket.getCheckedIn()));
        List<TicketResponse> tickets = ticketList.stream()
                .map(this::mapTicketToResponse)
                .toList();
        List<BookingComboItemResponse> combos = concessionList.stream()
                .map(bc -> new BookingComboItemResponse(
                        bc.getConcession() != null ? bc.getConcession().getId() : null,
                        bc.getConcession() != null ? bc.getConcession().getName() : null,
                        bc.getQuantity(),
                        bc.getUnitPrice()))
                .toList();

        return new BookingResponse(
                booking.getId(),
                booking.getBookingCode(),
                user != null ? user.getId() : null,
                showtime != null ? showtime.getId() : null,
                booking.getSubtotalTicket(),
                booking.getSubtotalFood(),
                booking.getDiscountAmount(),
                booking.getFinalAmount(),
                booking.getStatus(),
                booking.getExpiresAt(),
                booking.getCreatedAt(),
                movieId,
                movieTitle,
                moviePoster,
                seatCodes,
                totalSeats,
                user != null ? user.getFullName() : null,
                user != null ? user.getEmail() : null,
                cinema != null ? cinema.getId() : null,
                cinema != null ? cinema.getName() : null,
                room != null ? room.getId() : null,
                room != null ? room.getName() : null,
                showtime != null ? showtime.getStartTime() : null,
                refundable,
                refundDeadline,
                tickets,
                combos,
                booking.getPointsUsed() != null ? booking.getPointsUsed() : 0,
                booking.getPointsDiscount() != null ? booking.getPointsDiscount() : BigDecimal.ZERO
        );
    }

    private TicketResponse mapTicketToResponse(Ticket ticket) {
        return new TicketResponse(
                ticket.getId(),
                ticket.getBookingDetail() != null ? ticket.getBookingDetail().getId() : null,
                ticket.getTicketCode(),
                ticket.getQrToken(),
                ticket.getQrUrl(),
                ticket.getStatus(),
                ticket.getCheckedIn(),
                ticket.getCheckedInAt(),
                ticket.getCreatedAt()
        );
    }
}
