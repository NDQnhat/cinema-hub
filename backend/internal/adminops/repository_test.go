package adminops

import (
	"context"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestSQLRepository_PriceConfigQueries(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	repo := NewSQLRepository(db)
	ctx := context.Background()

	mock.ExpectQuery(`SELECT id, day_type, time_slot, seat_type_id, hall_type, surcharge_amount FROM price_configs ORDER BY id ASC`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "day_type", "time_slot", "seat_type_id", "hall_type", "surcharge_amount"}).
			AddRow(int32(1), "WEEKDAY", "MORNING", int64(2), "2D", "25000").
			AddRow(int32(2), "WEEKEND", "EVENING", int64(3), "IMAX", nil))

	rows, err := repo.ListPriceConfigs(ctx)
	if err != nil {
		t.Fatalf("ListPriceConfigs: %v", err)
	}
	if len(rows) != 2 || rows[0].HallType != domain.HallTypeTwoD || *rows[0].SurchargeAmount != 25000 || rows[1].SurchargeAmount != nil {
		t.Fatalf("unexpected price configs: %+v", rows)
	}

	mock.ExpectQuery(`SELECT id, day_type, time_slot, seat_type_id, hall_type, surcharge_amount FROM price_configs WHERE id = ? FOR UPDATE`).
		WithArgs(int32(1)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "day_type", "time_slot", "seat_type_id", "hall_type", "surcharge_amount"}).
			AddRow(int32(1), "WEEKDAY", "MORNING", int64(2), "4DX", []byte("15000")))

	locked, err := repo.GetPriceConfigByIDForUpdate(ctx, 1)
	if err != nil || locked == nil || locked.HallType != domain.HallTypeFourDX || *locked.SurchargeAmount != 15000 {
		t.Fatalf("GetPriceConfigByIDForUpdate got %+v err=%v", locked, err)
	}

	stID := int64(2)
	surcharge := int64(5000)
	mock.ExpectExec(`INSERT INTO price_configs (day_type, time_slot, seat_type_id, hall_type, surcharge_amount) VALUES (?, ?, ?, ?, ?)`).
		WithArgs("WEEKDAY", "NIGHT", stID, "3D", surcharge).
		WillReturnResult(sqlmock.NewResult(7, 1))
	id, err := repo.CreatePriceConfig(ctx, PriceConfigRecord{
		DayType:         domain.PriceDayTypeWeekday,
		TimeSlot:        domain.TimeSlotNight,
		SeatTypeID:      &stID,
		HallType:        domain.HallTypeThreeD,
		SurchargeAmount: &surcharge,
	})
	if err != nil || id != 7 {
		t.Fatalf("CreatePriceConfig got id=%d err=%v", id, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestSQLRepository_ConcessionLocksAndBitHandling(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	repo := NewSQLRepository(db)
	ctx := context.Background()

	mock.ExpectQuery(`SELECT id, name, description, price, image_url, category, CASE WHEN is_active IS NULL THEN NULL WHEN is_active = b'1' THEN 1 ELSE 0 END AS is_active, stock FROM concessions WHERE id = ? FOR UPDATE`).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "description", "price", "image_url", "category", "is_active", "stock"}).
			AddRow(int64(5), "Popcorn", nil, "45000", nil, "POPCORN", []byte{1}, int64(10)))

	got, err := repo.GetConcessionByIDForUpdate(ctx, 5)
	if err != nil || got == nil || got.Price != 45000 || got.IsActive == nil || !*got.IsActive {
		t.Fatalf("GetConcessionByIDForUpdate got %+v err=%v", got, err)
	}

	mock.ExpectQuery(`SELECT EXISTS(SELECT 1 FROM booking_concessions WHERE concession_id = ?)`).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	used, err := repo.HasBookingConcessions(ctx, 5)
	if err != nil || !used {
		t.Fatalf("HasBookingConcessions got %v err=%v", used, err)
	}

	mock.ExpectExec(`UPDATE concessions SET is_active = b'0' WHERE id = ?`).
		WithArgs(int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.DeactivateConcession(ctx, 5); err != nil {
		t.Fatalf("DeactivateConcession: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestSQLRepository_PromotionCountersAndLock(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	repo := NewSQLRepository(db)
	ctx := context.Background()

	mock.ExpectExec(`UPDATE promotions SET version = COALESCE(version, 0), used_count = COALESCE(used_count, 0) WHERE id = ? AND (version IS NULL OR used_count IS NULL)`).
		WithArgs(int64(3)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.InitPromotionCountersIfNull(ctx, 3); err != nil {
		t.Fatalf("InitPromotionCountersIfNull: %v", err)
	}

	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	end := time.Date(2026, 12, 31, 23, 59, 59, 0, time.Local)
	used := 2
	active := true
	mock.ExpectExec(`UPDATE promotions SET code = ?, description = ?, discount_type = ?, discount_value = ?, min_order_value = ?, max_discount = ?, usage_limit = ?, used_count = ?, version = COALESCE(version, 0) + 1, start_time = ?, end_time = ?, is_active = CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END WHERE id = ?`).
		WithArgs("SALE10", nil, "PERCENT", int64(10), nil, nil, nil, 2, start, end, int64(1), int64(3)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdatePromotion(ctx, PromotionRecord{
		ID:            3,
		Code:          "SALE10",
		DiscountType:  domain.DiscountTypePercent,
		DiscountValue: 10,
		UsedCount:     &used,
		StartTime:     start,
		EndTime:       end,
		IsActive:      &active,
	}); err != nil {
		t.Fatalf("UpdatePromotion: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestSQLRepository_UsersJoinAndSafeOrdering(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	repo := NewSQLRepository(db)
	ctx := context.Background()

	cols := []string{"id", "email", "phone", "full_name", "avatar_url", "date_of_birth", "gender", "is_active", "email_verified_at", "last_login_at", "created_at", "updated_at", "role_id", "role_name", "role_slug"}
	mock.ExpectQuery(selectUsersWithRolesSQL + ` ORDER BY u.id ASC, r.id ASC`).
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow(int64(1), "u1@cinema.vn", nil, "Admin User", nil, nil, "MALE", int64(1), nil, nil, nil, nil, int64(1), "User", "ROLE_USER").
			AddRow(int64(1), "u1@cinema.vn", nil, "Admin User", nil, nil, "MALE", int64(1), nil, nil, nil, nil, int64(2), "Admin", "ROLE_ADMIN").
			AddRow(int64(2), "u2@cinema.vn", "0900", "No Role", nil, nil, "female", int64(0), nil, nil, nil, nil, nil, nil, nil))

	users, err := repo.ListUsers(ctx)
	if err != nil {
		t.Fatalf("ListUsers: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("got %d users, want 2", len(users))
	}
	if len(users[0].Roles) != 2 || users[0].Gender == nil || *users[0].Gender != domain.GenderMale {
		t.Fatalf("unexpected user[0]: %+v", users[0])
	}
	if len(users[1].Roles) != 0 || users[1].Gender == nil || *users[1].Gender != domain.GenderFemale {
		t.Fatalf("unexpected user[1]: %+v", users[1])
	}

	// Single-table FOR UPDATE query without LEFT JOIN.
	forUpdateCols := []string{"id", "email", "phone", "full_name", "avatar_url", "date_of_birth", "gender", "is_active", "email_verified_at", "last_login_at", "created_at", "updated_at"}
	mock.ExpectQuery(selectUserForUpdateSQL).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows(forUpdateCols).
			AddRow(int64(1), "u1@cinema.vn", nil, "Admin User", nil, nil, "MALE", int64(1), nil, nil, nil, nil))
	locked, err := repo.GetUserByIDForUpdate(ctx, 1)
	if err != nil || locked == nil || locked.ID != 1 {
		t.Fatalf("GetUserByIDForUpdate got %+v err=%v", locked, err)
	}

	// Delete ordering: revoke tokens -> delete user_roles -> delete user.
	mock.ExpectExec(`UPDATE refresh_tokens SET is_revoked = b'1' WHERE user_id = ? AND is_revoked = b'0'`).
		WithArgs(int64(9)).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`DELETE FROM user_roles WHERE user_id = ?`).
		WithArgs(int64(9)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`DELETE FROM users WHERE id = ?`).
		WithArgs(int64(9)).WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.RevokeRefreshTokensByUserID(ctx, 9); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteUserRolesByUserID(ctx, 9); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteUser(ctx, 9); err != nil {
		t.Fatal(err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestSQLRepository_DashboardQueriesAndDateScanning(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	repo := NewSQLRepository(db)
	ctx := context.Background()

	from := time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local)
	toExcl := time.Date(2026, 12, 27, 0, 0, 0, 0, time.Local)
	mock.ExpectQuery(findRevenueGroupedByDateSQL).
		WithArgs("SUCCESS", from, toExcl).
		WillReturnRows(sqlmock.NewRows([]string{"date", "revenue"}).
			AddRow(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC), "150000").
			AddRow([]byte("2026-12-22"), []byte("250000")).
			AddRow("2026-12-26T00:00:00Z", int64(300000)))

	revRows, err := repo.FindRevenueGroupedByDate(ctx, "SUCCESS", from, toExcl)
	if err != nil {
		t.Fatalf("FindRevenueGroupedByDate: %v", err)
	}
	if len(revRows) != 3 || revRows[0].Date != "2026-12-20" || revRows[0].Revenue != 150000 ||
		revRows[1].Date != "2026-12-22" || revRows[1].Revenue != 250000 ||
		revRows[2].Date != "2026-12-26" || revRows[2].Revenue != 300000 {
		t.Fatalf("unexpected revRows: %+v", revRows)
	}

	mock.ExpectQuery(findTopMoviesByTicketCountSQL).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"id", "title", "ticket_count", "revenue"}).
			AddRow(int64(10), "Dune", "42", "4200000").
			AddRow(int64(11), "Flow", int64(0), []byte("0")))

	topRows, err := repo.FindTopMoviesByTicketCount(ctx, 5)
	if err != nil {
		t.Fatalf("FindTopMoviesByTicketCount: %v", err)
	}
	if len(topRows) != 2 || topRows[0].MovieID != 10 || topRows[0].TicketCount != 42 || topRows[0].Revenue != 4200000 || topRows[1].TicketCount != 0 {
		t.Fatalf("unexpected topRows: %+v", topRows)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
