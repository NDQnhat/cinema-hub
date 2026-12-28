package booking

import (
	"context"
	"regexp"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"
)

func TestSQLRepositoryLockQueriesUseOrderByIDAscForUpdate(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := NewSQLRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)

	seatCols := []string{"id", "showtime_id", "seat_id", "status", "price", "held_by", "held_until", "booked_at"}

	mock.ExpectQuery(regexp.QuoteMeta("WHERE showtime_id = ? AND seat_id IN (?,?)") + ".*" + regexp.QuoteMeta("ORDER BY id ASC FOR UPDATE")).
		WithArgs(int64(9), int64(2), int64(1)).
		WillReturnRows(sqlmock.NewRows(seatCols).
			AddRow(10, 9, 1, "AVAILABLE", []byte("90000"), nil, nil, nil).
			AddRow(11, 9, 2, "AVAILABLE", []byte("90000"), nil, nil, nil))
	seats, err := repo.LockShowtimeSeatsBySeatIDs(ctx, 9, []int64{2, 1})
	if err != nil || len(seats) != 2 || seats[0].Price != 90000 {
		t.Fatalf("LockShowtimeSeatsBySeatIDs failed: seats=%+v err=%v", seats, err)
	}

	mock.ExpectQuery(regexp.QuoteMeta("WHERE id IN (?,?)") + ".*" + regexp.QuoteMeta("ORDER BY id ASC FOR UPDATE")).
		WithArgs(int64(10), int64(11)).
		WillReturnRows(sqlmock.NewRows(seatCols).
			AddRow(10, 9, 1, "HELD", []byte("90000"), int64(5), now, nil))
	lockedByID, err := repo.LockShowtimeSeatsByIDs(ctx, []int64{10, 11})
	if err != nil || len(lockedByID) != 1 || lockedByID[0].Status != domain.ShowtimeSeatStatusHeld {
		t.Fatalf("LockShowtimeSeatsByIDs failed: %+v err=%v", lockedByID, err)
	}

	mock.ExpectQuery(regexp.QuoteMeta("WHERE status = 'HELD' AND held_until < ?") + ".*" + regexp.QuoteMeta("ORDER BY id ASC FOR UPDATE")).
		WithArgs(now).
		WillReturnRows(sqlmock.NewRows(seatCols).
			AddRow(12, 9, 3, "HELD", []byte("100000"), int64(5), now.Add(-time.Minute), nil))
	exp, err := repo.LockExpiredHeldSeats(ctx, now)
	if err != nil || len(exp) != 1 || exp[0].SeatID != 3 {
		t.Fatalf("LockExpiredHeldSeats failed: %+v err=%v", exp, err)
	}

	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, stock FROM concessions WHERE id IN (?,?) ORDER BY id ASC FOR UPDATE")).
		WithArgs(int64(3), int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "stock"}).AddRow(3, 5).AddRow(7, 2))
	combos, err := repo.LockConcessionsByIDs(ctx, []int64{3, 7})
	if err != nil || len(combos) != 2 || combos[0].Stock != 5 {
		t.Fatalf("LockConcessionsByIDs failed: %+v err=%v", combos, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestSQLRepositoryReminderDedupBitBoolBatchAndFKError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := NewSQLRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)

	// Collision-free JSON_UNQUOTE(JSON_EXTRACT(metadata, '$.bookingId')) check.
	mock.ExpectQuery(regexp.QuoteMeta("JSON_UNQUOTE(JSON_EXTRACT(metadata, '$.bookingId')) = ?")).
		WithArgs(int64(7), "10").
		WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1))
	exists, err := repo.ExistsReminderForBooking(ctx, 7, 10)
	if err != nil || !exists {
		t.Fatalf("ExistsReminderForBooking failed: exists=%v err=%v", exists, err)
	}

	// Unread count uses b'0'.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = b'0'")).
		WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	cnt, err := repo.CountUnreadNotifications(ctx, 7)
	if err != nil || cnt != 0 {
		t.Fatalf("CountUnreadNotifications failed: cnt=%d err=%v", cnt, err)
	}

	// Notification list scans BIT(1) []byte{0} as false (not nil).
	mock.ExpectQuery(regexp.QuoteMeta("FROM notifications") + ".*" + regexp.QuoteMeta("LIMIT ? OFFSET ?")).
		WithArgs(int64(7), 20, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "title", "message", "type", "metadata", "is_read", "created_at"}).
			AddRow(1, 7, "T", "M", "BOOKING", `{"bookingId":10}`, []byte{0}, now))
	notifs, err := repo.ListNotificationsByUserID(ctx, 7, 20, 0)
	if err != nil || len(notifs) != 1 || notifs[0].IsRead == nil || *notifs[0].IsRead != false {
		t.Fatalf("ListNotificationsByUserID BIT(1) scan failed: %+v err=%v", notifs, err)
	}

	// Batched booking_details IN (...) loader avoids N+1.
	mock.ExpectQuery(regexp.QuoteMeta("WHERE bd.booking_id IN (?,?)")).
		WithArgs(int64(1), int64(2)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "booking_id", "showtime_seat_id", "ticket_price", "created_at", "seat_row", "seat_number"}).
			AddRow(100, 1, 50, []byte("85000"), now, "A", 1).
			AddRow(101, 2, 51, []byte("85000"), now, "A", 2))
	details, err := repo.FindBookingDetailsByBookingIDs(ctx, []int64{1, 2})
	if err != nil || len(details) != 2 || details[0].SeatRow != "A" {
		t.Fatalf("FindBookingDetailsByBookingIDs failed: %+v err=%v", details, err)
	}

	// Non-locking payment -> booking_id lookup for [A-3] global lock order.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT booking_id FROM payments WHERE id = ?")).
		WithArgs(int64(77)).
		WillReturnRows(sqlmock.NewRows([]string{"booking_id"}).AddRow(int64(12)))
	bkID, err := repo.FindPaymentBookingID(ctx, 77)
	if err != nil || bkID == nil || *bkID != 12 {
		t.Fatalf("FindPaymentBookingID failed: bkID=%v err=%v", bkID, err)
	}

	// FK 1451 propagates cleanly for httpx.WriteError -> 400.
	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM bookings WHERE id = ?")).
		WithArgs(int64(55)).
		WillReturnError(&mysql.MySQLError{Number: 1451, Message: "Cannot delete or update a parent row"})
	delErr := repo.DeleteBookingByID(ctx, 55)
	if delErr == nil {
		t.Fatal("expected FK 1451 error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
