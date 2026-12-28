package adminvenue

import (
	"math"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/domain"
)

func TestPriceConfigServiceParityCases(t *testing.T) {
	// Case 1: Monday 2026-06-15 09:00 (Weekday Morning), 2D, STANDARD (extra=0), no surcharge => 80000
	monMorning := time.Date(2026, 6, 15, 9, 0, 0, 0, time.Local)
	rt2D := "2D"
	if got := ResolveDayType(monMorning); got != domain.PriceDayTypeWeekday {
		t.Fatalf("dayType = %s, want WEEKDAY", got)
	}
	if got := ResolveTimeSlot(monMorning); got != domain.TimeSlotMorning {
		t.Fatalf("timeSlot = %s, want MORNING", got)
	}
	if got := ResolveHallType(&rt2D); got != domain.HallTypeTwoD {
		t.Fatalf("hallType = %s, want TWO_D", got)
	}
	total1, err := ComputeSeatTotalVND(80000, 0, 0)
	if err != nil || total1 != 80000 {
		t.Fatalf("total1 = (%d, %v), want (80000, nil)", total1, err)
	}

	// Case 2: Saturday 2026-06-20 19:00 (Weekend Evening), IMAX, VIP (extra=15000), surcharge=25000 => 120000
	satEvening := time.Date(2026, 6, 20, 19, 0, 0, 0, time.Local)
	rtIMAX := "IMAX"
	if got := ResolveDayType(satEvening); got != domain.PriceDayTypeWeekend {
		t.Fatalf("dayType = %s, want WEEKEND", got)
	}
	if got := ResolveTimeSlot(satEvening); got != domain.TimeSlotEvening {
		t.Fatalf("timeSlot = %s, want EVENING", got)
	}
	if got := ResolveHallType(&rtIMAX); got != domain.HallTypeIMAX {
		t.Fatalf("hallType = %s, want IMAX", got)
	}
	total2, err := ComputeSeatTotalVND(80000, 25000, 15000)
	if err != nil || total2 != 120000 {
		t.Fatalf("total2 = (%d, %v), want (120000, nil)", total2, err)
	}
}

func TestResolveDayTypeAllWeekdays(t *testing.T) {
	// 2026-06-15 is Monday .. 2026-06-21 is Sunday
	cases := []struct {
		day  int
		want domain.PriceDayType
	}{
		{15, domain.PriceDayTypeWeekday}, // Mon
		{16, domain.PriceDayTypeWeekday}, // Tue
		{17, domain.PriceDayTypeWeekday}, // Wed
		{18, domain.PriceDayTypeWeekday}, // Thu
		{19, domain.PriceDayTypeWeekday}, // Fri
		{20, domain.PriceDayTypeWeekend}, // Sat
		{21, domain.PriceDayTypeWeekend}, // Sun
	}
	for _, tc := range cases {
		ts := time.Date(2026, 6, tc.day, 10, 0, 0, 0, time.Local)
		if got := ResolveDayType(ts); got != tc.want {
			t.Errorf("2026-06-%d (%s): got %s, want %s", tc.day, ts.Weekday(), got, tc.want)
		}
	}
}

func TestResolveTimeSlotHourBoundaries(t *testing.T) {
	cases := []struct {
		hour int
		want domain.TimeSlot
	}{
		{0, domain.TimeSlotNight},
		{5, domain.TimeSlotNight},
		{6, domain.TimeSlotMorning},
		{11, domain.TimeSlotMorning},
		{12, domain.TimeSlotAfternoon},
		{17, domain.TimeSlotAfternoon},
		{18, domain.TimeSlotEvening},
		{22, domain.TimeSlotEvening},
		{23, domain.TimeSlotNight},
	}
	for _, tc := range cases {
		ts := time.Date(2026, 6, 15, tc.hour, 0, 0, 0, time.Local)
		if got := ResolveTimeSlot(ts); got != tc.want {
			t.Errorf("hour %d: got %s, want %s", tc.hour, got, tc.want)
		}
	}
}

func TestResolveHallTypeMappingAndFallback(t *testing.T) {
	strPtr := func(s string) *string { return &s }
	cases := []struct {
		input *string
		want  domain.HallType
	}{
		{nil, domain.HallTypeTwoD},
		{strPtr("2D"), domain.HallTypeTwoD},
		{strPtr("TWO_D"), domain.HallTypeTwoD},
		{strPtr("3D"), domain.HallTypeThreeD},
		{strPtr("THREE_D"), domain.HallTypeThreeD},
		{strPtr("IMAX"), domain.HallTypeIMAX},
		{strPtr("4DX"), domain.HallTypeFourDX},
		{strPtr("FOUR_DX"), domain.HallTypeFourDX},
		{strPtr("GOLD_CLASS"), domain.HallTypeGoldClass},
		{strPtr("UNKNOWN_HALL"), domain.HallTypeTwoD},
		{strPtr(""), domain.HallTypeTwoD},
		{strPtr(" imax "), domain.HallTypeIMAX},
	}
	for _, tc := range cases {
		if got := ResolveHallType(tc.input); got != tc.want {
			t.Errorf("ResolveHallType(%v) = %s, want %s", tc.input, got, tc.want)
		}
	}
}

func TestComputeSeatTotalVNDOverflow(t *testing.T) {
	if got, err := ComputeSeatTotalVND(0, 0, 0); err != nil || got != 0 {
		t.Fatalf("zero total = (%d, %v), want (0, nil)", got, err)
	}
	if _, err := ComputeSeatTotalVND(math.MaxInt64, 1, 0); err == nil {
		t.Fatal("expected overflow error on base+surcharge")
	}
	if _, err := ComputeSeatTotalVND(math.MaxInt64-5, 5, 1); err == nil {
		t.Fatal("expected overflow error on sum+extra")
	}
}
