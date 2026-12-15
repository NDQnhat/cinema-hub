package com.ptit.movie.service.impl;

import com.ptit.movie.controller.client.SeatController;
import com.ptit.movie.dto.request.UpdateProfileRequest;
import com.ptit.movie.dto.response.PromotionApplyResponse;
import com.ptit.movie.dto.response.ReviewResponse;
import com.ptit.movie.dto.response.ShowtimeResponse;
import com.ptit.movie.dto.response.UserResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.Cinema;
import com.ptit.movie.entity.Movie;
import com.ptit.movie.entity.Promotion;
import com.ptit.movie.entity.Review;
import com.ptit.movie.entity.Role;
import com.ptit.movie.entity.Room;
import com.ptit.movie.entity.Seat;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.DiscountType;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.entity.enums.ShowtimeStatus;
import com.ptit.movie.exception.ConflictException;
import com.ptit.movie.filter.AuthRateLimitFilter;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.MovieRepository;
import com.ptit.movie.repository.PromotionRepository;
import com.ptit.movie.repository.PromotionUsageRepository;
import com.ptit.movie.repository.RefreshTokenRepository;
import com.ptit.movie.repository.ReviewRepository;
import com.ptit.movie.repository.RoleRepository;
import com.ptit.movie.repository.RoomRepository;
import com.ptit.movie.repository.SeatRepository;
import com.ptit.movie.repository.ShowtimeRepository;
import com.ptit.movie.repository.ShowtimeSeatRepository;
import com.ptit.movie.repository.UserPromotionRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.security.jwt.JwtUtil;
import com.ptit.movie.service.PriceConfigService;
import com.ptit.movie.service.SeatEventPublisher;
import org.junit.jupiter.api.Test;
import org.springframework.mock.web.MockFilterChain;
import org.springframework.mock.web.MockHttpServletRequest;
import org.springframework.mock.web.MockHttpServletResponse;
import org.springframework.security.authentication.AuthenticationManager;
import org.springframework.security.crypto.password.PasswordEncoder;

import java.math.BigDecimal;
import java.time.LocalDateTime;
import java.util.List;
import java.util.Optional;
import java.util.Set;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyList;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

class AuditGapRemediationTest {

    @Test
    void reviewService_includesReviewerNameAndAvatar() {
        ReviewRepository reviewRepository = mock(ReviewRepository.class);
        BookingRepository bookingRepository = mock(BookingRepository.class);
        UserRepository userRepository = mock(UserRepository.class);
        MovieRepository movieRepository = mock(MovieRepository.class);

        User user = User.builder().id(7L).fullName("Nguyen Van A").avatarUrl("/img/a.png").build();
        Movie movie = Movie.builder().id(10L).title("Test Film").build();
        Review review = Review.builder()
                .id(1L).user(user).movie(movie).rating(5).comment("Hay").createdAt(LocalDateTime.now())
                .build();

        when(movieRepository.existsById(10L)).thenReturn(true);
        when(reviewRepository.findByMovieIdOrderByCreatedAtDesc(10L)).thenReturn(List.of(review));

        ReviewServiceImpl service = new ReviewServiceImpl(reviewRepository, bookingRepository, userRepository, movieRepository);
        List<ReviewResponse> result = service.getReviewsByMovie(10L);

        assertThat(result).hasSize(1);
        assertThat(result.get(0).userName()).isEqualTo("Nguyen Van A");
        assertThat(result.get(0).userAvatar()).isEqualTo("/img/a.png");
    }

    @Test
    void showtimeService_getAllShowtimes_populatesMovieTitleAndUsesJoinFetch() {
        ShowtimeRepository showtimeRepository = mock(ShowtimeRepository.class);
        Movie movie = Movie.builder().id(3L).title("Dune Part Two").build();
        Cinema cinema = Cinema.builder().id(1L).name("CGV").address("HN").build();
        Room room = Room.builder().id(2L).name("Room 1").cinema(cinema).build();
        Showtime showtime = Showtime.builder()
                .id(11L).movie(movie).room(room)
                .startTime(LocalDateTime.now().plusDays(1))
                .endTime(LocalDateTime.now().plusDays(1).plusHours(2))
                .basePrice(BigDecimal.valueOf(90000))
                .status(ShowtimeStatus.SCHEDULED)
                .build();

        when(showtimeRepository.findAllWithDetails()).thenReturn(List.of(showtime));

        ShowtimeServiceImpl service = new ShowtimeServiceImpl(
                showtimeRepository, mock(MovieRepository.class), mock(RoomRepository.class),
                mock(BookingRepository.class), mock(ShowtimeSeatRepository.class),
                mock(SeatRepository.class), mock(PriceConfigService.class));

        List<ShowtimeResponse> responses = service.getAllShowtimes();
        assertThat(responses).hasSize(1);
        assertThat(responses.get(0).movieTitle()).isEqualTo("Dune Part Two");
        verify(showtimeRepository).findAllWithDetails();
    }

    @Test
    void authService_updateProfile_rejectsDuplicatePhoneAndUpdatesUser() {
        UserRepository userRepository = mock(UserRepository.class);
        User user = User.builder()
                .id(5L).email("a@test.com").fullName("Old").phone("0901112223")
                .roles(Set.of(Role.builder().id(3).name("USER").build())).isActive(true).build();

        when(userRepository.findById(5L)).thenReturn(Optional.of(user));
        when(userRepository.existsByPhoneAndIdNot("0909998887", 5L)).thenReturn(true);

        AuthServiceImpl service = new AuthServiceImpl(
                userRepository, mock(RoleRepository.class), mock(RefreshTokenRepository.class),
                mock(PasswordEncoder.class), mock(AuthenticationManager.class), mock(JwtUtil.class));

        assertThatThrownBy(() -> service.updateProfile(5L, new UpdateProfileRequest("New Name", "0909998887")))
                .isInstanceOf(ConflictException.class);

        when(userRepository.existsByPhoneAndIdNot("0901234567", 5L)).thenReturn(false);
        when(userRepository.save(any(User.class))).thenAnswer(inv -> inv.getArgument(0));

        UserResponse updated = service.updateProfile(5L, new UpdateProfileRequest("  New Name  ", "0901 234 567"));
        assertThat(updated.fullName()).isEqualTo("New Name");
        assertThat(updated.phone()).isEqualTo("0901234567");
    }

    @Test
    void promotionService_applyPromotionWithDetails_returnsDiscountAndFinalAmount() {
        BookingRepository bookingRepository = mock(BookingRepository.class);
        PromotionRepository promotionRepository = mock(PromotionRepository.class);
        PromotionUsageRepository promotionUsageRepository = mock(PromotionUsageRepository.class);

        Booking booking = Booking.builder()
                .id(20L).status(BookingStatus.PENDING)
                .expiresAt(LocalDateTime.now().plusMinutes(5))
                .finalAmount(BigDecimal.valueOf(100000))
                .discountAmount(BigDecimal.ZERO)
                .build();
        Promotion promo = Promotion.builder()
                .id(3L).code("SAVE20").discountType(DiscountType.PERCENT)
                .discountValue(BigDecimal.valueOf(20)).isActive(true)
                .startTime(LocalDateTime.now().minusDays(1)).endTime(LocalDateTime.now().plusDays(1))
                .usedCount(0).version(0L).build();

        when(bookingRepository.findByIdWithLock(20L)).thenReturn(Optional.of(booking));
        when(promotionRepository.findByCodeIgnoreCase("save20")).thenReturn(Optional.of(promo));
        when(promotionUsageRepository.existsByBookingId(20L)).thenReturn(false);
        when(promotionRepository.incrementUsedCount(3L)).thenReturn(1);

        PromotionServiceImpl service = new PromotionServiceImpl(
                bookingRepository, promotionRepository, promotionUsageRepository,
                mock(UserPromotionRepository.class), mock(UserRepository.class));

        PromotionApplyResponse response = service.applyPromotionWithDetails(20L, null, "save20");
        assertThat(response.discountAmount()).isEqualByComparingTo("20000");
        assertThat(response.finalAmount()).isEqualByComparingTo("80000");
    }

    @Test
    void seatController_initializesShowtimeSeatsUnderRoomLockAndFiltersInactive() {
        ShowtimeSeatRepository showtimeSeatRepository = mock(ShowtimeSeatRepository.class);
        ShowtimeRepository showtimeRepository = mock(ShowtimeRepository.class);
        SeatRepository seatRepository = mock(SeatRepository.class);
        RoomRepository roomRepository = mock(RoomRepository.class);
        PriceConfigService priceConfigService = mock(PriceConfigService.class);

        Room room = Room.builder().id(2L).name("R1").build();
        Showtime showtime = Showtime.builder().id(15L).room(room).basePrice(BigDecimal.valueOf(80000)).build();
        Seat activeSeat = Seat.builder().id(1L).room(room).row("A").seatNumber(1).isActive(true).isDeleted(false).build();
        Seat inactiveSeat = Seat.builder().id(2L).room(room).row("A").seatNumber(2).isActive(false).isDeleted(false).build();
        ShowtimeSeat savedActive = ShowtimeSeat.builder()
                .id(100L).showtime(showtime).seat(activeSeat).status(ShowtimeSeatStatus.AVAILABLE)
                .price(BigDecimal.valueOf(80000)).build();

        when(showtimeSeatRepository.findByShowtimeIdWithSeatDetails(15L))
                .thenReturn(List.of())
                .thenReturn(List.of())
                .thenReturn(List.of(savedActive));
        when(showtimeRepository.findByIdWithDetails(15L)).thenReturn(Optional.of(showtime));
        when(roomRepository.findWithLockByIdAndIsDeletedFalse(2L)).thenReturn(Optional.of(room));
        when(seatRepository.findByRoomIdAndIsDeletedFalse(2L)).thenReturn(List.of(activeSeat, inactiveSeat));
        when(priceConfigService.calculateSeatPrice(showtime, activeSeat)).thenReturn(BigDecimal.valueOf(80000));

        SeatController controller = new SeatController(
                showtimeSeatRepository, showtimeRepository, seatRepository, roomRepository,
                priceConfigService, mock(SeatEventPublisher.class));

        var result = controller.getSeatsByShowtime(15L);
        assertThat(result.getBody()).isNotNull();
        assertThat(result.getBody().getData()).hasSize(1);
        assertThat(result.getBody().getData().get(0).seatId()).isEqualTo(1L);
        verify(roomRepository).findWithLockByIdAndIsDeletedFalse(2L);
        verify(showtimeSeatRepository).saveAll(anyList());
    }

    @Test
    void authRateLimitFilter_returns429AfterLimitExceeded() throws Exception {
        AuthRateLimitFilter filter = new AuthRateLimitFilter();
        for (int i = 0; i < 10; i++) {
            MockHttpServletRequest req = new MockHttpServletRequest("POST", "/api/v1/auth/register");
            req.setServletPath("/auth/register");
            req.setRemoteAddr("10.0.0.99");
            MockHttpServletResponse res = new MockHttpServletResponse();
            filter.doFilter(req, res, new MockFilterChain());
            assertThat(res.getStatus()).isEqualTo(200);
        }

        MockHttpServletRequest blockedReq = new MockHttpServletRequest("POST", "/api/v1/auth/register");
        blockedReq.setServletPath("/auth/register");
        blockedReq.setRemoteAddr("10.0.0.99");
        MockHttpServletResponse blockedRes = new MockHttpServletResponse();
        filter.doFilter(blockedReq, blockedRes, new MockFilterChain());
        assertThat(blockedRes.getStatus()).isEqualTo(429);
    }
}
