package com.ptit.movie.service.impl;

import com.ptit.movie.dto.response.BookingResponse;
import com.ptit.movie.dto.response.TicketResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.BookingDetail;
import com.ptit.movie.entity.Payment;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.Ticket;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.PaymentStatus;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.entity.enums.TicketStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.BookingDetailRepository;
import com.ptit.movie.repository.PaymentRepository;
import com.ptit.movie.repository.ShowtimeRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.repository.TicketRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.BookingService;
import com.ptit.movie.service.EmailService;
import com.ptit.movie.service.PaymentService;
import com.ptit.movie.service.PriceConfigService;
import com.ptit.movie.service.SeatService;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.List;
import java.util.UUID;
import java.util.HashSet;
import java.util.stream.Collectors;

@Service
@RequiredArgsConstructor
@Slf4j
public class BookingServiceImpl implements BookingService {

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

    // Tạo đơn đặt vé — hold ghế, snapshot giá, đặt thời hạn thanh toán 10 phút
    @Override
    @Transactional
    public Object createBooking(Long userId, Long showtimeId, List<Long> seatIds) {
        if (seatIds == null || seatIds.isEmpty()) {
            throw new BusinessException("seatIds must not be empty");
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

        // hold seats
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

        Booking booking = Booking.builder()
                .bookingCode(UUID.randomUUID().toString().substring(0, 8).toUpperCase())
                .user(user)
                .showtime(showtime)
                .subtotalTicket(totalAmount)
                .subtotalFood(BigDecimal.ZERO)
                .discountAmount(BigDecimal.ZERO)
                .finalAmount(totalAmount)
                .status(BookingStatus.PENDING)
                .expiresAt(LocalDateTime.now().plusMinutes(10))
                .createdAt(LocalDateTime.now())
                .build();

        booking = bookingRepository.save(booking);

        for (ShowtimeSeat ss : showtimeSeats) {
            ss.setHeldUntil(booking.getExpiresAt());
            BookingDetail item = BookingDetail.builder()
                    .booking(booking)
                    .showtimeSeat(ss)
                    .ticketPrice(ss.getPrice())
                    .createdAt(LocalDateTime.now())
                    .build();
            bookingDetailRepository.save(item);
        }
        showtimeSeatRepository.saveAll(showtimeSeats);

        emailService.sendBookingCreatedEmail(booking);

        return booking;
    }

    // Xác nhận đơn đặt vé — chuyển trạng thái PENDING sang CONFIRMED
    @Override
    @Transactional
    public void confirmBooking(Long bookingId) {
        Booking booking = bookingRepository.findById(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));
        if (booking.getStatus() != BookingStatus.PENDING) {
            throw new BusinessException("Booking cannot be confirmed");
        }
        booking.setStatus(BookingStatus.CONFIRMED);
        bookingRepository.save(booking);
    }

    @Override
    @Transactional
    public void confirmBooking(Long bookingId, Long userId) {
        Booking booking = bookingRepository.findById(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));
        if (!booking.getUser().getId().equals(userId)) {
            throw new BusinessException("You do not own this booking");
        }
        if (booking.getStatus() != BookingStatus.PENDING) {
            throw new BusinessException("Booking cannot be confirmed");
        }
        booking.setStatus(BookingStatus.CONFIRMED);
        bookingRepository.save(booking);
    }

    // Hủy đơn đặt vé — kiểm tra quyền sở hữu, giải phóng ghế về trạng thái trống
    @Override
    @Transactional
    public void cancelBooking(Long bookingId, Long userId) {
        Booking booking = bookingRepository.findById(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));
        if (!booking.getUser().getId().equals(userId)) {
            throw new BusinessException("You do not own this booking");
        }
        if (booking.getStatus() == BookingStatus.PAID) {
            cancelPaidBooking(bookingId, userId);
            return;
        }
        if (booking.getStatus() != BookingStatus.PENDING && booking.getStatus() != BookingStatus.CONFIRMED) {
            throw new BusinessException("Booking cannot be cancelled");
        }

        assertNoUsedOrCheckedInTickets(bookingId);
        booking.setStatus(BookingStatus.CANCELLED);
        bookingRepository.save(booking);

        cancelTicketsForBooking(bookingId);
        releaseSeatsForBooking(bookingId);
    }

    @Override
    @Transactional
    public void expireBooking(Long bookingId, Long userId) {
        Booking booking = bookingRepository.findById(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));
        if (!booking.getUser().getId().equals(userId)) {
            throw new BusinessException("You do not own this booking");
        }
        if (booking.getStatus() == BookingStatus.EXPIRED || booking.getStatus() == BookingStatus.CANCELLED) {
            return;
        }
        if (booking.getStatus() == BookingStatus.PAID) {
            throw new BusinessException("Paid booking cannot be expired");
        }
        if (booking.getExpiresAt() == null || booking.getExpiresAt().isAfter(LocalDateTime.now())) {
            throw new BusinessException("Booking has not expired yet");
        }
        expirePendingBooking(booking);
        bookingRepository.save(booking);
    }

    @Override
    @Transactional
    public void cancelPaidBooking(Long bookingId, Long userId) {
        Booking booking = bookingRepository.findById(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));
        if (!booking.getUser().getId().equals(userId)) {
            throw new BusinessException("You do not own this booking");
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

    // [BACKGROUND JOB] Quét và hủy các đơn PENDING đã quá hạn 10 phút, giải phóng ghế
    @Override
    @Transactional
    @Scheduled(fixedRate = 10 * 60 * 1000)
    public void cancelExpiredBookings() {
        LocalDateTime cutoff = LocalDateTime.now().minusMinutes(10);
        List<Booking> expiredBookings = bookingRepository.findByStatusAndCreatedAtBefore(BookingStatus.PENDING, cutoff);
        for (Booking booking : expiredBookings) {
            expirePendingBooking(booking);
        }
        bookingRepository.saveAll(expiredBookings);
    }

    @Override
    @Transactional
    public void updateBookingStatus(Long bookingId, BookingStatus status) {
        if (status == null) {
            throw new BusinessException("Status is required");
        }
        Booking booking = bookingRepository.findById(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));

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

        if ((status == BookingStatus.CANCELLED || status == BookingStatus.EXPIRED) && booking.getStatus() == BookingStatus.PAID) {
            throw new BusinessException("Paid bookings must be refunded instead of cancelled or expired");
        }

        if (status == BookingStatus.CANCELLED || status == BookingStatus.EXPIRED) {
            assertNoUsedOrCheckedInTickets(bookingId);
            releaseSeatsForBooking(bookingId);
            cancelTicketsForBooking(bookingId);
        }

        booking.setStatus(status);
        bookingRepository.save(booking);
    }

    @Override
    @Transactional
    public void deleteBookingByAdmin(Long bookingId) {
        Booking booking = bookingRepository.findById(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));

        releaseSeatsForBooking(bookingId);
        List<BookingDetail> items = bookingDetailRepository.findByBookingId(bookingId);
        bookingDetailRepository.deleteAll(items);
        bookingRepository.delete(booking);
    }

    @Override
    @Transactional(readOnly = true)
    public List<BookingResponse> getAllBookings() {
        return bookingRepository.findAll().stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional(readOnly = true)
    public BookingResponse getBookingById(Long bookingId) {
        Booking booking = bookingRepository.findById(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));
        return mapToResponse(booking);
    }

    @Override
    @Transactional(readOnly = true)
    public List<BookingResponse> getBookingsByUserId(Long userId) {
        return bookingRepository.findByUserIdOrderByCreatedAtDesc(userId)
                .stream().map(this::mapToResponse).toList();
    }

    private void releaseSeatsForBooking(Long bookingId) {
        List<BookingDetail> items = bookingDetailRepository.findByBookingId(bookingId);
        List<ShowtimeSeat> seats = items.stream().map(BookingDetail::getShowtimeSeat).collect(Collectors.toList());
        if (seats.isEmpty()) {
            return;
        }

        for (ShowtimeSeat seat : seats) {
            seat.setStatus(ShowtimeSeatStatus.AVAILABLE);
            seat.setBookedAt(null);
            seat.setHeldBy(null);
            seat.setHeldUntil(null);
        }
        showtimeSeatRepository.saveAll(seats);
    }

    private void expirePendingBooking(Booking booking) {
        if (booking.getStatus() != BookingStatus.PENDING) {
            return;
        }
        assertNoUsedOrCheckedInTickets(booking.getId());
        booking.setStatus(BookingStatus.EXPIRED);
        releaseSeatsForBooking(booking.getId());
        cancelTicketsForBooking(booking.getId());
        failPendingPaymentsForBooking(booking.getId());
    }

    private void failPendingPaymentsForBooking(Long bookingId) {
        List<Payment> pendingPayments = paymentRepository.findByBookingId(bookingId).stream()
                .filter(payment -> payment.getStatus() == PaymentStatus.PENDING)
                .toList();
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
        try {
            emailService.sendEmail(
                    user.getEmail(),
                    "Đã hủy vé và hoàn tiền - " + booking.getBookingCode(),
                    "Đơn đặt vé " + booking.getBookingCode() + " đã được hủy và ghi nhận hoàn tiền."
            );
        } catch (Exception ex) {
            log.warn("Cannot send refund email for booking {}", booking.getBookingCode(), ex);
        }
    }

    private BookingResponse mapToResponse(Booking booking) {
        Showtime showtime = booking.getShowtime();
        var room = showtime != null ? showtime.getRoom() : null;
        var cinema = room != null ? room.getCinema() : null;
        var user = booking.getUser();
        String movieTitle = showtime != null && showtime.getMovie() != null
                ? showtime.getMovie().getTitle() : "N/A";
        String moviePoster = showtime != null && showtime.getMovie() != null
                ? showtime.getMovie().getPosterUrl() : null;
        
        List<BookingDetail> details = bookingDetailRepository.findByBookingId(booking.getId());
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
                && ticketRepository.findByBookingDetailBookingId(booking.getId()).stream()
                .noneMatch(ticket -> ticket.getStatus() == TicketStatus.USED || Boolean.TRUE.equals(ticket.getCheckedIn()));
        List<TicketResponse> tickets = ticketRepository.findByBookingDetailBookingId(booking.getId()).stream()
                .map(this::mapTicketToResponse)
                .toList();

        return new BookingResponse(
                booking.getId(),
                booking.getBookingCode(),
                booking.getUser() != null ? booking.getUser().getId() : null,
                booking.getShowtime() != null ? booking.getShowtime().getId() : null,
                booking.getSubtotalTicket(),
                booking.getSubtotalFood(),
                booking.getDiscountAmount(),
                booking.getFinalAmount(),
                booking.getStatus(),
                booking.getExpiresAt(),
                booking.getCreatedAt(),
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
                tickets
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
