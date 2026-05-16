package com.ptit.movie.service.impl;

import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.BookingDetail;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.BookingDetailRepository;
import com.ptit.movie.repository.ShowtimeRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.BookingService;
import com.ptit.movie.service.SeatService;
import lombok.RequiredArgsConstructor;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.List;
import java.util.UUID;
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

    // Tạo đơn đặt vé — hold ghế, snapshot giá, đặt thời hạn thanh toán 10 phút
    @Override
    @Transactional
    public Object createBooking(Long userId, Long showtimeId, List<Long> seatIds) {
        User user = userRepository.findById(userId).orElseThrow(() -> new RuntimeException("User not found"));
        Showtime showtime = showtimeRepository.findById(showtimeId).orElseThrow(() -> new RuntimeException("Showtime not found"));

        // hold seats
        seatService.holdSeats(showtimeId, seatIds, userId);

        List<ShowtimeSeat> showtimeSeats = showtimeSeatRepository.findWithLockByShowtimeIdAndSeatIdIn(showtimeId, seatIds);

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
            BookingDetail item = BookingDetail.builder()
                    .booking(booking)
                    .showtimeSeat(ss)
                    .ticketPrice(ss.getPrice()) // snapshot price
                    .createdAt(LocalDateTime.now())
                    .build();
            bookingDetailRepository.save(item);
        }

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

        List<BookingDetail> items = bookingDetailRepository.findByBookingId(bookingId);
        List<ShowtimeSeat> seats = items.stream().map(BookingDetail::getShowtimeSeat).collect(Collectors.toList());
        for (ShowtimeSeat seat : seats) {
            seat.setStatus(ShowtimeSeatStatus.AVAILABLE);
            seat.setHeldBy(null);
            seat.setHeldUntil(null);
        }
        showtimeSeatRepository.saveAll(seats);
    }

    // [BACKGROUND JOB] Quét và hủy các đơn PENDING đã quá hạn 10 phút, giải phóng ghế
    @Override
    @Transactional
    @Scheduled(fixedDelay = 60000)
    public void cancelExpiredBookings() {
        List<Booking> expiredBookings = bookingRepository.findByStatusAndExpiresAtBefore(BookingStatus.PENDING, LocalDateTime.now());
        for (Booking booking : expiredBookings) {
            booking.setStatus(BookingStatus.EXPIRED);
            
            List<BookingDetail> items = bookingDetailRepository.findByBookingId(booking.getId());
            List<ShowtimeSeat> seats = items.stream().map(BookingDetail::getShowtimeSeat).collect(Collectors.toList());
            for (ShowtimeSeat seat : seats) {
                seat.setStatus(ShowtimeSeatStatus.AVAILABLE);
                seat.setHeldBy(null);
                seat.setHeldUntil(null);
            }
            showtimeSeatRepository.saveAll(seats);
        }
        bookingRepository.saveAll(expiredBookings);
    }
}
