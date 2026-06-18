package com.ptit.movie.service.impl;

import com.ptit.movie.dto.response.BookingResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.BookingDetail;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.BookingDetailRepository;
import com.ptit.movie.repository.ShowtimeRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.BookingService;
import com.ptit.movie.service.EmailService;
import com.ptit.movie.service.SeatService;
import lombok.RequiredArgsConstructor;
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
public class BookingServiceImpl implements BookingService {

    private final BookingRepository bookingRepository;
    private final BookingDetailRepository bookingDetailRepository;
    private final ShowtimeRepository showtimeRepository;
    private final UserRepository userRepository;
    private final ShowtimeSeatRepository showtimeSeatRepository;
    private final SeatService seatService;
    private final EmailService emailService;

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
            totalAmount = totalAmount.add(ss.getPrice());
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
                    .ticketPrice(ss.getPrice()) // snapshot price
                    .createdAt(LocalDateTime.now())
                    .build();
            bookingDetailRepository.save(item);
        }
        showtimeSeatRepository.saveAll(showtimeSeats);

//        emailService.sendBookingCreatedEmail(booking);

        return booking;
    }

    // Xác nhận đơn đặt vé — chuyển trạng thái PENDING sang CONFIRMED
    @Override
    @Transactional
    public void confirmBooking(Long bookingId) {
        Booking booking = bookingRepository.findById(bookingId).orElseThrow(() -> new RuntimeException("Booking not found"));
        if (booking.getStatus() != BookingStatus.PENDING) {
            throw new RuntimeException("Booking cannot be confirmed");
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
        Booking booking = bookingRepository.findById(bookingId).orElseThrow(() -> new RuntimeException("Booking not found"));
        if (!booking.getUser().getId().equals(userId)) {
            throw new RuntimeException("You do not own this booking");
        }
        
        booking.setStatus(BookingStatus.CANCELLED);
        bookingRepository.save(booking);

        releaseSeatsForBooking(bookingId);
    }

    // [BACKGROUND JOB] Quét và hủy các đơn PENDING đã quá hạn 10 phút, giải phóng ghế
    @Override
    @Transactional
    @Scheduled(fixedDelay = 60000)
    public void cancelExpiredBookings() {
        List<Booking> expiredBookings = bookingRepository.findByStatusAndExpiresAtBefore(BookingStatus.PENDING, LocalDateTime.now());
        for (Booking booking : expiredBookings) {
            booking.setStatus(BookingStatus.EXPIRED);
            releaseSeatsForBooking(booking.getId());
        }
        bookingRepository.saveAll(expiredBookings);
    }

    @Override
    @Transactional
    public void updateBookingStatus(Long bookingId, BookingStatus status) {
        if (status == null) {
            throw new RuntimeException("Status is required");
        }
        Booking booking = bookingRepository.findById(bookingId)
                .orElseThrow(() -> new ResourceNotFoundException("Booking not found: " + bookingId));

        if (booking.getStatus() == status) {
            return;
        }

        booking.setStatus(status);
        bookingRepository.save(booking);

        if (status == BookingStatus.CANCELLED || status == BookingStatus.EXPIRED) {
            releaseSeatsForBooking(bookingId);
        }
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
            seat.setHeldBy(null);
            seat.setHeldUntil(null);
        }
        showtimeSeatRepository.saveAll(seats);
    }

    private BookingResponse mapToResponse(Booking booking) {
        Showtime showtime = booking.getShowtime();
        var room = showtime != null ? showtime.getRoom() : null;
        var cinema = room != null ? room.getCinema() : null;
        var user = booking.getUser();
        String movieTitle = showtime != null && showtime.getMovie() != null
                ? showtime.getMovie().getTitle() : "N/A";
        
        List<BookingDetail> details = bookingDetailRepository.findByBookingId(booking.getId());
        String seatCodes = details.stream()
                .map(d -> d.getShowtimeSeat() != null && d.getShowtimeSeat().getSeat() != null 
                        ? d.getShowtimeSeat().getSeat().getRow() + d.getShowtimeSeat().getSeat().getSeatNumber() : "")
                .filter(c -> !c.isEmpty())
                .collect(Collectors.joining(", "));
        
        int totalSeats = details.size();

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
                seatCodes,
                totalSeats,
                user != null ? user.getFullName() : null,
                user != null ? user.getEmail() : null,
                cinema != null ? cinema.getId() : null,
                cinema != null ? cinema.getName() : null,
                room != null ? room.getId() : null,
                room != null ? room.getName() : null,
                showtime != null ? showtime.getStartTime() : null
        );
    }
}
