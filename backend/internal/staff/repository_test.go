package staff

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"
)

func TestSQLRepositoryTicketScanLookups(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	repo := NewSQLRepository(db)

	mock.ExpectQuery(`FROM tickets t\s+LEFT JOIN booking_details bd ON bd\.id = t\.booking_detail_id\s+WHERE t\.qr_token = \?\s+LIMIT 1`).
		WithArgs("tok-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "booking_id"}).AddRow(int64(10), int64(20)))
	target, err := repo.FindTicketByQRToken(context.Background(), "tok-1")
	if err != nil || target == nil || target.TicketID != 10 || target.BookingID == nil || *target.BookingID != 20 {
		t.Fatalf("FindTicketByQRToken unexpected: %+v err=%v", target, err)
	}

	mock.ExpectQuery(`WHERE t\.qr_url = \?`).
		WithArgs("https://cinema.local/checkin?qrToken=tok-2").
		WillReturnRows(sqlmock.NewRows([]string{"id", "booking_id"}).AddRow(int64(11), nil))
	target, err = repo.FindTicketByQRURL(context.Background(), "https://cinema.local/checkin?qrToken=tok-2")
	if err != nil || target == nil || target.TicketID != 11 || target.BookingID != nil {
		t.Fatalf("FindTicketByQRURL unexpected: %+v err=%v", target, err)
	}

	mock.ExpectQuery(`WHERE t\.ticket_code = \? AND t\.qr_token = \?`).
		WithArgs("TK-1", "tok-3").
		WillReturnError(sql.ErrNoRows)
	target, err = repo.FindTicketByCodeAndQRToken(context.Background(), "TK-1", "tok-3")
	if err != nil || target != nil {
		t.Fatalf("FindTicketByCodeAndQRToken miss unexpected: %+v err=%v", target, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
}

func TestSQLRepositoryLockAndBitDecimalScanning(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	repo := NewSQLRepository(db)

	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)

	mock.ExpectQuery(`SELECT id, showtime_id, status, subtotal_ticket, subtotal_food, discount_amount, points_used, points_discount, final_amount, expires_at\s+FROM bookings\s+WHERE id = \?\s+FOR UPDATE`).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "showtime_id", "status", "subtotal_ticket", "subtotal_food", "discount_amount", "points_used", "points_discount", "final_amount", "expires_at"}).
			AddRow(int64(5), int64(7), "PAID", []byte("90000"), []byte("45000.00"), []byte("0"), int64(0), []byte("0"), []byte("135000"), now.Add(time.Hour)))
	bk, err := repo.LockBookingByID(context.Background(), 5)
	if err != nil || bk == nil || bk.Status != domain.BookingStatusPaid || bk.SubtotalFood == nil || *bk.SubtotalFood != 45000 || bk.FinalAmount != 135000 {
		t.Fatalf("LockBookingByID unexpected: %+v err=%v", bk, err)
	}

	mock.ExpectQuery(`FROM tickets\s+WHERE id = \?\s+FOR UPDATE`).
		WithArgs(int64(99)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "booking_detail_id", "ticket_code", "qr_token", "qr_url", "status", "checked_in", "checked_in_at", "created_at"}).
			AddRow(int64(99), int64(44), "TCK-1", "qr-1", nil, "VALID", []byte{0}, nil, now))
	tk, err := repo.LockTicketByID(context.Background(), 99)
	if err != nil || tk == nil || tk.CheckedIn == nil || *tk.CheckedIn != false || tk.Status != domain.TicketStatusValid {
		t.Fatalf("LockTicketByID BIT(0) unexpected: %+v err=%v", tk, err)
	}

	mock.ExpectQuery(`FROM concessions\s+WHERE id = \?\s+FOR UPDATE`).
		WithArgs(int64(3)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "price", "stock", "is_active"}).
			AddRow(int64(3), "Combo 1", []byte("79000"), 12, []byte{1}))
	conc, err := repo.LockConcessionByID(context.Background(), 3)
	if err != nil || conc == nil || conc.Price != 79000 || conc.Stock != 12 || conc.IsActive == nil || !*conc.IsActive {
		t.Fatalf("LockConcessionByID BIT(1) unexpected: %+v err=%v", conc, err)
	}

	mock.ExpectExec(`INSERT INTO ticket_scans \(ticket_id, staff_id, action, gate, note, created_at\) VALUES \(\?, \?, \?, NULL, NULL, \?\)`).
		WithArgs(int64(99), int64(2), "SCAN", now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	if err := repo.InsertTicketScan(context.Background(), 99, 2, domain.ScanActionScan, now); err != nil {
		t.Fatalf("InsertTicketScan: %v", err)
	}

	mock.ExpectExec(`UPDATE concessions SET stock = stock - \? WHERE id = \?`).
		WithArgs(2, int64(3)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.DecrementConcessionStock(context.Background(), 3, 2); err != nil {
		t.Fatalf("DecrementConcessionStock: %v", err)
	}

	mock.ExpectQuery(`SELECT id FROM booking_concessions WHERE booking_id = \? AND concession_id = \? ORDER BY id ASC LIMIT 1 FOR UPDATE`).
		WithArgs(int64(5), int64(3)).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO booking_concessions \(booking_id, concession_id, quantity, unit_price\) VALUES \(\?, \?, \?, \?\)`).
		WithArgs(int64(5), int64(3), 2, int64(79000)).
		WillReturnResult(sqlmock.NewResult(1, 1))
	if err := repo.InsertBookingConcession(context.Background(), 5, 3, 2, 79000); err != nil {
		t.Fatalf("InsertBookingConcession: %v", err)
	}

	mock.ExpectExec(`UPDATE bookings SET subtotal_food = \?, final_amount = \? WHERE id = \?`).
		WithArgs(int64(203000), int64(293000), int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateBookingTotals(context.Background(), 5, 203000, 293000); err != nil {
		t.Fatalf("UpdateBookingTotals: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
}

func TestSQLRepositorySearchCustomersExcludesElevatedRolesAndEscapesLike(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	repo := NewSQLRepository(db)

	cols := []string{
		"id", "email", "phone", "full_name", "avatar_url", "date_of_birth", "gender",
		"is_active", "email_verified_at", "last_login_at", "created_at", "updated_at",
		"role_id", "role_name", "role_slug",
	}

	// Empty query omits LIKE clause and enforces NOT EXISTS exclusion.
	mock.ExpectQuery(`WHERE NOT EXISTS \(\s+SELECT 1 FROM user_roles ur2\s+JOIN roles r2 ON r2\.id = ur2\.role_id\s+WHERE ur2\.user_id = u\.id\s+AND UPPER\(r2\.slug\) IN \('ROLE_ADMIN', 'ROLE_STAFF'\)\s+\)\s+ORDER BY u\.id ASC, r\.id ASC`).
		WillReturnRows(sqlmock.NewRows(cols).AddRow(
			int64(7), "khach@test.com", "0901234567", "Khach Hang", nil, nil, "male",
			[]byte{1}, nil, nil, nil, nil,
			2, "Customer", "ROLE_USER",
		))
	users, err := repo.SearchCustomers(context.Background(), "   ")
	if err != nil || len(users) != 1 || users[0].Gender == nil || *users[0].Gender != domain.GenderMale {
		t.Fatalf("SearchCustomers blank unexpected: %+v err=%v", users, err)
	}

	// Special LIKE characters (\, %, _) are escaped.
	wantPattern := `%a\%b\_c\\d%`
	mock.ExpectQuery(`LOWER\(u\.full_name\) LIKE \? ESCAPE '\\\\' OR LOWER\(u\.email\) LIKE \? ESCAPE '\\\\' OR COALESCE\(LOWER\(u\.phone\), ''\) LIKE \? ESCAPE '\\\\'`).
		WithArgs(wantPattern, wantPattern, wantPattern).
		WillReturnRows(sqlmock.NewRows(cols))
	users, err = repo.SearchCustomers(context.Background(), `A%b_c\d`)
	if err != nil || users == nil || len(users) != 0 {
		t.Fatalf("SearchCustomers escaped unexpected: %+v err=%v", users, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
}

func TestSQLRepositoryCreateWalkInUserAndDuplicatePropagation(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	repo := NewSQLRepository(db)
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)

	mock.ExpectExec(`INSERT INTO users \(email, phone, password_hash, full_name, is_active, auth_provider, created_at, updated_at\) VALUES \(\?, NULL, \?, \?, b'1', 'LOCAL', \?, \?\)`).
		WithArgs(WalkInEmail, "$2a$10$hash", WalkInFullName, now, now).
		WillReturnError(&mysql.MySQLError{Number: 1062, Message: "Duplicate entry"})
	_, err = repo.CreateWalkInUser(context.Background(), WalkInEmail, WalkInFullName, "$2a$10$hash", now)
	var mysqlErr *mysql.MySQLError
	if !errors.As(err, &mysqlErr) || mysqlErr.Number != 1062 {
		t.Fatalf("expected MySQL 1062 error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
}
