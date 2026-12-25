package com.ptit.movie.service.impl;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.ptit.movie.dto.response.NotificationResponse;
import com.ptit.movie.entity.Booking;
import com.ptit.movie.entity.Notification;
import com.ptit.movie.entity.Showtime;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.entity.enums.NotificationType;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.NotificationRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.NotificationService;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import net.javacrumbs.shedlock.spring.annotation.SchedulerLock;
import org.springframework.data.domain.PageRequest;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;
import java.time.format.DateTimeFormatter;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

@Service
@RequiredArgsConstructor
@Slf4j
public class NotificationServiceImpl implements NotificationService {

    private static final DateTimeFormatter TIME_FMT = DateTimeFormatter.ofPattern("HH:mm dd/MM/yyyy");

    private final NotificationRepository notificationRepository;
    private final UserRepository userRepository;
    private final BookingRepository bookingRepository;
    private final ObjectMapper objectMapper;

    @Override
    @Transactional
    public NotificationResponse createNotification(
            Long userId,
            String title,
            String message,
            NotificationType type,
            Map<String, Object> metadata) {
        if (userId == null) {
            throw new BusinessException("User ID is required for notification");
        }
        User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("User not found: " + userId));

        Notification notification = Notification.builder()
                .user(user)
                .title(title != null && !title.isBlank() ? title.trim() : "Thông báo")
                .message(message != null ? message.trim() : "")
                .type(type != null ? type : NotificationType.SYSTEM)
                .metadata(serializeMetadata(metadata))
                .isRead(false)
                .createdAt(LocalDateTime.now())
                .build();

        return mapToResponse(notificationRepository.save(notification));
    }

    @Override
    @Transactional
    public void createNotificationSafe(
            Long userId,
            String title,
            String message,
            NotificationType type,
            Map<String, Object> metadata) {
        if (userId == null) {
            return;
        }
        try {
            createNotification(userId, title, message, type, metadata);
        } catch (Exception ex) {
            log.warn("Failed to persist notification for userId={} title='{}'", userId, title, ex);
        }
    }

    @Override
    @Transactional(readOnly = true)
    public List<NotificationResponse> getMyNotifications(Long userId, int page, int size) {
        int safePage = Math.max(0, page);
        int safeSize = Math.min(Math.max(1, size), 100);
        return notificationRepository
                .findByUserIdOrderByCreatedAtDesc(userId, PageRequest.of(safePage, safeSize))
                .stream()
                .map(this::mapToResponse)
                .toList();
    }

    @Override
    @Transactional(readOnly = true)
    public long getUnreadCount(Long userId) {
        return notificationRepository.countByUserIdAndIsReadFalse(userId);
    }

    @Override
    @Transactional
    public NotificationResponse markAsRead(Long notificationId, Long userId) {
        Notification notification = notificationRepository.findById(notificationId)
                .orElseThrow(() -> new ResourceNotFoundException("Không tìm thấy thông báo: " + notificationId));
        assertOwner(notification, userId);

        if (!Boolean.TRUE.equals(notification.getIsRead())) {
            notification.setIsRead(true);
            notification = notificationRepository.save(notification);
        }
        return mapToResponse(notification);
    }

    @Override
    @Transactional
    public int markAllAsRead(Long userId) {
        return notificationRepository.markAllAsReadByUserId(userId);
    }

    @Override
    @Transactional
    public void deleteNotification(Long notificationId, Long userId) {
        Notification notification = notificationRepository.findById(notificationId)
                .orElseThrow(() -> new ResourceNotFoundException("Không tìm thấy thông báo: " + notificationId));
        assertOwner(notification, userId);
        notificationRepository.delete(notification);
    }

    @Scheduled(fixedDelay = 300_000)
    @SchedulerLock(name = "sendUpcomingShowtimeReminders", lockAtMostFor = "240s", lockAtLeastFor = "30s")
    @Transactional
    public void runUpcomingShowtimeRemindersJob() {
        sendUpcomingShowtimeReminders();
    }

    @Override
    @Transactional
    public int sendUpcomingShowtimeReminders() {
        LocalDateTime now = LocalDateTime.now();
        LocalDateTime windowEnd = now.plusHours(2);
        List<Booking> upcomingBookings = bookingRepository.findPaidBookingsWithShowtimeBetween(
                now,
                windowEnd,
                List.of(BookingStatus.PAID)
        );
        int sent = 0;
        for (Booking booking : upcomingBookings) {
            if (booking.getUser() == null || booking.getShowtime() == null) {
                continue;
            }
            Long userId = booking.getUser().getId();
            String idempotencySnippet = "\"bookingId\":" + booking.getId();
            if (notificationRepository.existsByUserIdAndTypeAndMetadataContaining(
                    userId, NotificationType.REMINDER, idempotencySnippet)) {
                continue;
            }

            Showtime st = booking.getShowtime();
            String movieTitle = st.getMovie() != null ? st.getMovie().getTitle() : "Phim của bạn";
            String cinemaName = st.getRoom() != null && st.getRoom().getCinema() != null
                    ? st.getRoom().getCinema().getName()
                    : "Rạp Cinema Hub";
            String roomName = st.getRoom() != null ? st.getRoom().getName() : "";
            String startText = st.getStartTime() != null ? st.getStartTime().format(TIME_FMT) : "";

            Map<String, Object> metadata = new LinkedHashMap<>();
            metadata.put("bookingId", booking.getId());
            metadata.put("bookingCode", booking.getBookingCode());
            metadata.put("kind", "SHOWTIME_REMINDER_2H");

            String msg = String.format(
                    "Suất chiếu phim \"%s\" (%s) tại %s%s sẽ bắt đầu lúc %s. Đừng quên mang mã vé #%s để check-in nhé!",
                    movieTitle,
                    booking.getBookingCode(),
                    cinemaName,
                    roomName.isEmpty() ? "" : " - " + roomName,
                    startText,
                    booking.getBookingCode()
            );
            createNotificationSafe(
                    userId,
                    "Nhắc lịch chiếu sắp bắt đầu: " + movieTitle,
                    msg,
                    NotificationType.REMINDER,
                    metadata
            );
            sent++;
        }
        return sent;
    }

    private void assertOwner(Notification notification, Long userId) {
        if (notification.getUser() == null || !notification.getUser().getId().equals(userId)) {
            throw new ForbiddenException("Bạn không có quyền truy cập thông báo này");
        }
    }

    private String serializeMetadata(Map<String, Object> metadata) {
        if (metadata == null || metadata.isEmpty()) {
            return null;
        }
        try {
            return objectMapper.writeValueAsString(metadata);
        } catch (JsonProcessingException ex) {
            log.warn("Failed to serialize notification metadata", ex);
            return null;
        }
    }

    private NotificationResponse mapToResponse(Notification n) {
        return new NotificationResponse(
                n.getId(),
                n.getUser() != null ? n.getUser().getId() : null,
                n.getTitle(),
                n.getMessage(),
                n.getType(),
                n.getMetadata(),
                n.getIsRead(),
                n.getCreatedAt()
        );
    }
}
