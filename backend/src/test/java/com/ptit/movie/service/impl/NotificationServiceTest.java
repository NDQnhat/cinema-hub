package com.ptit.movie.service.impl;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.ptit.movie.dto.response.NotificationResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.Cinema;
import com.ptit.movie.entity.Movie;
import com.ptit.movie.entity.Notification;
import com.ptit.movie.entity.Room;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.NotificationType;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.NotificationRepository;
import com.ptit.movie.repository.UserRepository;
import net.javacrumbs.shedlock.spring.annotation.SchedulerLock;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.data.domain.PageRequest;

import java.lang.reflect.Method;
import java.time.LocalDateTime;
import java.util.List;
import java.util.Map;
import java.util.Optional;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.*;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class NotificationServiceTest {

    @Mock
    private NotificationRepository notificationRepository;
    @Mock
    private UserRepository userRepository;
    @Mock
    private BookingRepository bookingRepository;

    private NotificationServiceImpl notificationService;

    @BeforeEach
    void setUp() {
        notificationService = new NotificationServiceImpl(
                notificationRepository,
                userRepository,
                bookingRepository,
                new ObjectMapper()
        );
    }

    @Test
    void markAsRead_andDelete_enforceOwnershipIdorCheck() {
        User owner = User.builder().id(10L).email("owner@test.com").build();
        Notification notif = Notification.builder()
                .id(55L)
                .user(owner)
                .title("Test")
                .message("Body")
                .type(NotificationType.BOOKING)
                .isRead(false)
                .createdAt(LocalDateTime.now())
                .build();

        when(notificationRepository.findById(55L)).thenReturn(Optional.of(notif));

        assertThrows(ForbiddenException.class, () -> notificationService.markAsRead(55L, 99L));
        assertThrows(ForbiddenException.class, () -> notificationService.deleteNotification(55L, 99L));

        when(notificationRepository.save(any(Notification.class))).thenAnswer(inv -> inv.getArgument(0));
        NotificationResponse marked = notificationService.markAsRead(55L, 10L);
        assertTrue(marked.isRead());

        notificationService.deleteNotification(55L, 10L);
        verify(notificationRepository).delete(notif);
    }

    @Test
    void unreadCount_andMarkAllAsRead_delegateToRepository() {
        User owner = User.builder().id(10L).email("owner@test.com").build();
        Notification n = Notification.builder()
                .id(1L).user(owner).title("Hi").message("Msg").type(NotificationType.SYSTEM)
                .isRead(false).createdAt(LocalDateTime.now()).build();

        when(notificationRepository.findByUserIdOrderByCreatedAtDesc(10L, PageRequest.of(0, 20)))
                .thenReturn(List.of(n));
        when(notificationRepository.countByUserIdAndIsReadFalse(10L)).thenReturn(3L);
        when(notificationRepository.markAllAsReadByUserId(10L)).thenReturn(3);

        assertEquals(1, notificationService.getMyNotifications(10L, 0, 20).size());
        assertEquals(3L, notificationService.getUnreadCount(10L));
        assertEquals(3, notificationService.markAllAsRead(10L));
    }

    @Test
    void sendUpcomingShowtimeReminders_sendsOnceAndSkipsDuplicate() {
        User user = User.builder().id(10L).email("u@test.com").fullName("User").build();
        Cinema cinema = Cinema.builder().id(1L).name("Cinema Hub").build();
        Room room = Room.builder().id(2L).name("P1").cinema(cinema).build();
        Movie movie = Movie.builder().id(3L).title("Dune 2").build();
        Showtime showtime = Showtime.builder().id(4L).movie(movie).room(room)
                .startTime(LocalDateTime.now().plusMinutes(90)).build();

        Booking firstBooking = Booking.builder().id(100L).bookingCode("BK100").user(user).showtime(showtime)
                .status(BookingStatus.PAID).build();
        Booking alreadyReminded = Booking.builder().id(101L).bookingCode("BK101").user(user).showtime(showtime)
                .status(BookingStatus.PAID).build();

        when(bookingRepository.findPaidBookingsWithShowtimeBetween(any(), any(), eq(List.of(BookingStatus.PAID))))
                .thenReturn(List.of(firstBooking, alreadyReminded));
        when(notificationRepository.existsByUserIdAndTypeAndMetadataContaining(10L, NotificationType.REMINDER, "\"bookingId\":100"))
                .thenReturn(false);
        when(notificationRepository.existsByUserIdAndTypeAndMetadataContaining(10L, NotificationType.REMINDER, "\"bookingId\":101"))
                .thenReturn(true);
        when(userRepository.findById(10L)).thenReturn(Optional.of(user));
        when(notificationRepository.save(any(Notification.class))).thenAnswer(inv -> inv.getArgument(0));

        int sent = notificationService.sendUpcomingShowtimeReminders();
        assertEquals(1, sent);
        verify(notificationRepository, times(1)).save(argThat(n ->
                n.getType() == NotificationType.REMINDER
                        && n.getMetadata() != null
                        && n.getMetadata().contains("\"bookingId\":100")
        ));
    }

    @Test
    void createNotification_storesSerializedJsonMetadata() {
        User user = User.builder().id(7L).email("u@test.com").build();
        when(userRepository.findById(7L)).thenReturn(Optional.of(user));
        when(notificationRepository.save(any(Notification.class))).thenAnswer(inv -> {
            Notification n = inv.getArgument(0);
            n.setId(88L);
            return n;
        });

        NotificationResponse resp = notificationService.createNotification(
                7L, "Đặt vé thành công", "Mã BK999", NotificationType.BOOKING, Map.of("bookingId", 999L));
        assertEquals(88L, resp.id());
        assertNotNull(resp.metadata());
        assertTrue(resp.metadata().contains("999"));
    }

    @Test
    void runUpcomingShowtimeRemindersJob_executesRemindersAndShedLockMethodsReturnNonPrimitive() {
        when(bookingRepository.findPaidBookingsWithShowtimeBetween(any(), any(), eq(List.of(BookingStatus.PAID))))
                .thenReturn(List.of());
        assertDoesNotThrow(() -> notificationService.runUpcomingShowtimeRemindersJob());

        List<Class<?>> scheduledClasses = List.of(
                NotificationServiceImpl.class,
                BookingServiceImpl.class,
                SeatServiceImpl.class,
                AuthServiceImpl.class,
                OtpServiceImpl.class
        );
        for (Class<?> clazz : scheduledClasses) {
            for (Method method : clazz.getDeclaredMethods()) {
                if (method.isAnnotationPresent(SchedulerLock.class)) {
                    Class<?> returnType = method.getReturnType();
                    assertFalse(
                            returnType.isPrimitive() && returnType != void.class,
                            () -> clazz.getSimpleName() + "." + method.getName()
                                    + " must not return primitive type " + returnType.getName()
                    );
                }
            }
        }
    }
}
