package com.ptit.movie.service;

import com.ptit.movie.dto.response.NotificationResponse;
import com.ptit.movie.entity.enums.NotificationType;

import java.util.List;
import java.util.Map;

public interface NotificationService {
    NotificationResponse createNotification(
            Long userId,
            String title,
            String message,
            NotificationType type,
            Map<String, Object> metadata
    );

    void createNotificationSafe(
            Long userId,
            String title,
            String message,
            NotificationType type,
            Map<String, Object> metadata
    );

    List<NotificationResponse> getMyNotifications(Long userId, int page, int size);

    long getUnreadCount(Long userId);

    NotificationResponse markAsRead(Long notificationId, Long userId);

    int markAllAsRead(Long userId);

    void deleteNotification(Long notificationId, Long userId);

    int sendUpcomingShowtimeReminders();
}
