package adminops

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/adminvenue"
	"cinema-hub-backend-go/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
)

// Ports PriceConfigServiceTest.java directly onto the shared internal/adminvenue pricing helpers
// and adminvenue.SQLRepository.FindPriceSurcharge (zero duplicated pricing logic).
func TestPriceConfigService_WeekdayMorning_StandardSeat(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	// Monday 2026-06-15 09:00 AM (Weekday, Morning, 2D -> "2D", Standard extra 0)
	startTime := time.Date(2026, time.June, 15, 9, 0, 0, 0, time.Local)
	roomType := "2D"
	dayType := adminvenue.ResolveDayType(startTime)
	timeSlot := adminvenue.ResolveTimeSlot(startTime)
	hallType := adminvenue.ResolveHallType(&roomType)
	hallTypeDB, err := hallType.DBValue()
	if err != nil {
		t.Fatalf("DBValue: %v", err)
	}
	if dayType != domain.PriceDayTypeWeekday || timeSlot != domain.TimeSlotMorning || hallType != domain.HallTypeTwoD || hallTypeDB != "2D" {
		t.Fatalf("unexpected resolved values: %s %s %s (%s)", dayType, timeSlot, hallType, hallTypeDB)
	}

	mock.ExpectQuery("SELECT surcharge_amount FROM price_configs WHERE day_type = ? AND time_slot = ? AND seat_type_id = ? AND hall_type = ?").
		WithArgs("WEEKDAY", "MORNING", int64(1), "2D").
		WillReturnError(sql.ErrNoRows)

	repo := adminvenue.NewSQLRepository(db)
	surcharge, err := repo.FindPriceSurcharge(context.Background(), dayType, timeSlot, 1, hallTypeDB)
	if err != nil {
		t.Fatalf("FindPriceSurcharge: %v", err)
	}
	total, err := adminvenue.ComputeSeatTotalVND(80000, surcharge, 0)
	if err != nil {
		t.Fatalf("ComputeSeatTotalVND: %v", err)
	}
	if total != 80000 {
		t.Fatalf("got %d, want 80000", total)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestPriceConfigService_WeekendEvening_VipSeat(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	// Saturday 2026-06-20 19:00 PM (Weekend, Evening, IMAX, VIP extra 15000, surcharge 25000)
	startTime := time.Date(2026, time.June, 20, 19, 0, 0, 0, time.Local)
	roomType := "IMAX"
	dayType := adminvenue.ResolveDayType(startTime)
	timeSlot := adminvenue.ResolveTimeSlot(startTime)
	hallType := adminvenue.ResolveHallType(&roomType)
	hallTypeDB, err := hallType.DBValue()
	if err != nil {
		t.Fatalf("DBValue: %v", err)
	}
	if dayType != domain.PriceDayTypeWeekend || timeSlot != domain.TimeSlotEvening || hallType != domain.HallTypeIMAX {
		t.Fatalf("unexpected resolved values: %s %s %s", dayType, timeSlot, hallType)
	}

	mock.ExpectQuery("SELECT surcharge_amount FROM price_configs WHERE day_type = ? AND time_slot = ? AND seat_type_id = ? AND hall_type = ?").
		WithArgs("WEEKEND", "EVENING", int64(2), "IMAX").
		WillReturnRows(sqlmock.NewRows([]string{"surcharge_amount"}).AddRow("25000"))

	repo := adminvenue.NewSQLRepository(db)
	surcharge, err := repo.FindPriceSurcharge(context.Background(), dayType, timeSlot, 2, hallTypeDB)
	if err != nil {
		t.Fatalf("FindPriceSurcharge: %v", err)
	}
	// 80,000 (base) + 25,000 (surcharge) + 15,000 (seat extra) = 120,000
	total, err := adminvenue.ComputeSeatTotalVND(80000, surcharge, 15000)
	if err != nil {
		t.Fatalf("ComputeSeatTotalVND: %v", err)
	}
	if total != 120000 {
		t.Fatalf("got %d, want 120000", total)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestPriceConfigService_NullSurchargeRowTreatedAsZero(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery("SELECT surcharge_amount FROM price_configs WHERE day_type = ? AND time_slot = ? AND seat_type_id = ? AND hall_type = ?").
		WithArgs("WEEKDAY", "AFTERNOON", int64(1), "3D").
		WillReturnRows(sqlmock.NewRows([]string{"surcharge_amount"}).AddRow(nil))

	repo := adminvenue.NewSQLRepository(db)
	surcharge, err := repo.FindPriceSurcharge(context.Background(), domain.PriceDayTypeWeekday, domain.TimeSlotAfternoon, 1, "3D")
	if err != nil {
		t.Fatalf("FindPriceSurcharge: %v", err)
	}
	if surcharge != 0 {
		t.Fatalf("got %d, want 0", surcharge)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
