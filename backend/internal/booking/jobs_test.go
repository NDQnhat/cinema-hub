package booking

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/domain"
)

func TestReleaseExpiredHeldSeatsJobPublishesAfterCommit(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)
	repo := newFakeRepo()
	expired := now.Add(-1 * time.Minute)
	active := now.Add(5 * time.Minute)
	repo.ssRows[1] = &ShowtimeSeatRecord{ID: 1, ShowtimeID: 77, SeatID: 11, Status: domain.ShowtimeSeatStatusHeld, HeldUntil: &expired}
	repo.ssRows[2] = &ShowtimeSeatRecord{ID: 2, ShowtimeID: 77, SeatID: 12, Status: domain.ShowtimeSeatStatusHeld, HeldUntil: &active}

	svc, mock, hub, _, _ := newTestService(t, repo, now)
	sub, _ := hub.Subscribe(77)
	defer hub.Unsubscribe(sub)

	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.ReleaseExpiredHeldSeats(context.Background()); err != nil {
		t.Fatalf("ReleaseExpiredHeldSeats failed: %v", err)
	}
	if repo.ssRows[1].Status != domain.ShowtimeSeatStatusAvailable || repo.ssRows[2].Status != domain.ShowtimeSeatStatusHeld {
		t.Fatalf("unexpected seat states: s1=%s s2=%s", repo.ssRows[1].Status, repo.ssRows[2].Status)
	}
	select {
	case raw := <-sub.Events():
		if !strings.Contains(string(raw), `"seat_id":11`) || !strings.Contains(string(raw), `"AVAILABLE"`) {
			t.Fatalf("unexpected SSE event: %s", string(raw))
		}
	case <-time.After(time.Second):
		t.Fatal("expected AVAILABLE SSE event for released seat 11")
	}
}

func TestCancelExpiredBookingsJobIsolatesCandidateFailures(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)
	repo := newFakeRepo()
	repo.bookings[999] = &BookingRecord{ID: 999, BookingCode: "FAIL1", UserID: ptrI64(1), Status: domain.BookingStatusPending, ExpiresAt: now.Add(-2 * time.Minute)}
	repo.bookings[2] = &BookingRecord{ID: 2, BookingCode: "OK2", UserID: ptrI64(1), Status: domain.BookingStatusConfirmed, ExpiresAt: now.Add(-1 * time.Minute)}
	repo.ssRows[20] = &ShowtimeSeatRecord{ID: 20, ShowtimeID: 88, SeatID: 44, Status: domain.ShowtimeSeatStatusHeld}
	repo.details[20] = &BookingDetailRecord{ID: 20, BookingID: 2, ShowtimeSeatID: 20}
	repo.lockBkErr = errors.New("lock timeout")

	svc, mock, hub, _, _ := newTestService(t, repo, now)
	sub, _ := hub.Subscribe(88)
	defer hub.Unsubscribe(sub)

	// Map iteration order over fakeRepo.bookings is random: expect 1 rollback + 1 commit in either order.
	mock.MatchExpectationsInOrder(false)
	mock.ExpectBegin()
	mock.ExpectRollback()
	mock.ExpectBegin()
	mock.ExpectCommit()

	err := svc.CancelExpiredBookings(context.Background())
	if err == nil {
		t.Fatal("expected aggregated error from failing candidate 999")
	}
	if repo.bookings[2].Status != domain.BookingStatusExpired || repo.ssRows[20].Status != domain.ShowtimeSeatStatusAvailable {
		t.Fatalf("healthy candidate 2 must still expire cleanly: booking=%s seat=%s", repo.bookings[2].Status, repo.ssRows[20].Status)
	}
	select {
	case raw := <-sub.Events():
		if !strings.Contains(string(raw), `"seat_id":44`) {
			t.Fatalf("unexpected SSE event: %s", string(raw))
		}
	case <-time.After(time.Second):
		t.Fatal("expected AVAILABLE SSE event for candidate 2")
	}
}

func TestSendUpcomingShowtimeRemindersNoSubstringCollision(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)
	repo := newFakeRepo()
	start := now.Add(90 * time.Minute)
	movie := "Interstellar"
	cinema := "Cinema A"
	room := "P1"
	// Booking 100 ALREADY reminded; booking 10 MUST NOT collide with 100!
	repo.bookings[10] = &BookingRecord{ID: 10, BookingCode: "B10", UserID: ptrI64(1), Status: domain.BookingStatusPaid, ShowtimeStartTime: &start, MovieTitle: &movie, CinemaName: &cinema, RoomName: &room}
	repo.bookings[100] = &BookingRecord{ID: 100, BookingCode: "B100", UserID: ptrI64(1), Status: domain.BookingStatusPaid, ShowtimeStartTime: &start, MovieTitle: &movie, CinemaName: &cinema, RoomName: &room}
	repo.bookings[200] = &BookingRecord{ID: 200, BookingCode: "B200", UserID: ptrI64(1), Status: domain.BookingStatusPaid, ShowtimeStartTime: ptrTime(now.Add(3 * time.Hour)), MovieTitle: &movie}
	meta100 := `{"bookingId":100,"bookingCode":"B100","kind":"SHOWTIME_REMINDER_2H"}`
	repo.notifs[1] = &NotificationRecord{ID: 1, UserID: ptrI64(1), Type: domain.NotificationTypeReminder, Metadata: &meta100}
	repo.nextNotifID = 2

	svc, _, _, _, _ := newTestService(t, repo, now)
	sent, err := svc.SendUpcomingShowtimeReminders(context.Background())
	if err != nil {
		t.Fatalf("SendUpcomingShowtimeReminders failed: %v", err)
	}
	if sent != 1 {
		t.Fatalf("expected exactly 1 reminder (for booking 10 only), got %d", sent)
	}
	// Re-run is idempotent (0 sent).
	sent2, err := svc.SendUpcomingShowtimeReminders(context.Background())
	if err != nil || sent2 != 0 {
		t.Fatalf("expected 0 on idempotent re-run, got %d err=%v", sent2, err)
	}

	foundMsg := false
	for _, n := range repo.notifs {
		if n.Metadata != nil && strings.Contains(*n.Metadata, `"bookingId":10,`) {
			if !strings.Contains(n.Message, `"Interstellar"`) || !strings.Contains(n.Message, "13:30 26/12/2026") {
				t.Fatalf("unexpected Vietnamese reminder format: %s", n.Message)
			}
			foundMsg = true
		}
	}
	if !foundMsg {
		t.Fatal("missing reminder notification for booking 10")
	}
}

func ptrTime(t time.Time) *time.Time { return &t }
