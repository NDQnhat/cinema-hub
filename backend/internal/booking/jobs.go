package booking

import (
	"context"
	"errors"
	"fmt"

	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
)

// ReleaseExpiredHeldSeats implements the ShedLock cron job "releaseExpiredHeldSeats" (every 60s).
// Locks expired HELD rows ORDER BY id ASC FOR UPDATE, resets them to AVAILABLE, and publishes SSE AVAILABLE AfterCommit.
func (s *Service) ReleaseExpiredHeldSeats(ctx context.Context) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		now := s.currentTime()
		expired, err := s.repo.LockExpiredHeldSeats(txCtx, now)
		if err != nil {
			return err
		}
		if len(expired) == 0 {
			return nil
		}

		// Re-check status & expiry strictly under lock.
		releaseIDs := make([]int64, 0, len(expired))
		events := make([]SeatStatusEvent, 0, len(expired))
		for _, seat := range expired {
			if seat.Status != domain.ShowtimeSeatStatusHeld || seat.HeldUntil == nil || seat.HeldUntil.After(now) {
				continue
			}
			releaseIDs = append(releaseIDs, seat.ID)
			events = append(events, SeatStatusEvent{
				ShowtimeID: seat.ShowtimeID,
				SeatID:     seat.SeatID,
				Status:     domain.ShowtimeSeatStatusAvailable,
			})
		}
		if len(releaseIDs) == 0 {
			return nil
		}
		if err := s.repo.ReleaseSeatsByIDs(txCtx, releaseIDs); err != nil {
			return err
		}
		if s.hub != nil {
			return s.afterCommit(txCtx, func() {
				for _, ev := range events {
					s.hub.Publish(ev.ShowtimeID, ev.SeatID, ev.Status)
				}
			})
		}
		return nil
	})
}

// CancelExpiredBookings implements the ShedLock cron job "cancelExpiredBookings" (every 60s).
// Runs each candidate booking inside its own transaction so one failure never aborts the batch.
func (s *Service) CancelExpiredBookings(ctx context.Context) error {
	now := s.currentTime()
	candidates, err := s.repo.FindExpiredBookingIDs(ctx, now)
	if err != nil {
		return err
	}
	var errs []error
	for _, bookingID := range candidates {
		err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
			locked, err := s.repo.LockBookingByID(txCtx, bookingID)
			if err != nil {
				return err
			}
			if locked == nil {
				return nil
			}
			if (locked.Status != domain.BookingStatusPending && locked.Status != domain.BookingStatusConfirmed) ||
				locked.ExpiresAt.IsZero() ||
				locked.ExpiresAt.After(now) {
				return nil
			}
			return s.expireUnpaidBookingTx(txCtx, locked)
		})
		if err != nil {
			s.log.Error("Failed to cancel expired booking", "booking_id", bookingID, "error", err)
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// SendUpcomingShowtimeReminders implements the ShedLock cron job "sendUpcomingShowtimeReminders" (every 300s).
// Uses collision-free JSON_EXTRACT(metadata, '$.bookingId') deduplication.
func (s *Service) SendUpcomingShowtimeReminders(ctx context.Context) (int, error) {
	now := s.currentTime()
	windowEnd := now.Add(reminderWindow)
	upcoming, err := s.repo.FindUpcomingPaidBookings(ctx, now, windowEnd)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, item := range upcoming {
		if item.UserID == nil || item.StartTime == nil {
			continue
		}
		exists, err := s.repo.ExistsReminderForBooking(ctx, *item.UserID, item.BookingID)
		if err != nil {
			s.log.Warn("Failed to check reminder idempotency", "booking_id", item.BookingID, "error", err)
			continue
		}
		if exists {
			continue
		}

		movieTitle := "Phim của bạn"
		if item.MovieTitle != nil && *item.MovieTitle != "" {
			movieTitle = *item.MovieTitle
		}
		cinemaName := "Rạp Cinema Hub"
		if item.CinemaName != nil && *item.CinemaName != "" {
			cinemaName = *item.CinemaName
		}
		roomPart := ""
		if item.RoomName != nil && *item.RoomName != "" {
			roomPart = " - " + *item.RoomName
		}
		startText := item.StartTime.Format(reminderTimeLayout)
		msg := fmt.Sprintf(
			"Suất chiếu phim \"%s\" (%s) tại %s%s sẽ bắt đầu lúc %s. Đừng quên mang mã vé #%s để check-in nhé!",
			movieTitle,
			item.BookingCode,
			cinemaName,
			roomPart,
			startText,
			item.BookingCode,
		)

		if s.createNotificationChecked(
			ctx,
			*item.UserID,
			"Nhắc lịch chiếu sắp bắt đầu: "+movieTitle,
			msg,
			domain.NotificationTypeReminder,
			map[string]any{
				"bookingId":   item.BookingID,
				"bookingCode": item.BookingCode,
				"kind":        "SHOWTIME_REMINDER_2H",
			},
		) {
			sent++
		}
	}
	return sent, nil
}
