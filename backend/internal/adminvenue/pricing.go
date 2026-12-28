package adminvenue

import (
	"math"
	"time"

	"cinema-hub-backend-go/internal/domain"
)

// ResolveDayType maps Saturday/Sunday to WEEKEND and Monday-Friday to WEEKDAY
// (HOLIDAY is never auto-detected), mirroring PriceConfigServiceImpl.calculateSeatPrice.
func ResolveDayType(startTime time.Time) domain.PriceDayType {
	switch startTime.Weekday() {
	case time.Saturday, time.Sunday:
		return domain.PriceDayTypeWeekend
	default:
		return domain.PriceDayTypeWeekday
	}
}

// ResolveTimeSlot maps wall-clock hour to TimeSlot:
// 6..11 -> MORNING, 12..17 -> AFTERNOON, 18..22 -> EVENING, 23 or 0..5 -> NIGHT.
func ResolveTimeSlot(startTime time.Time) domain.TimeSlot {
	hour := startTime.Hour()
	switch {
	case hour >= 12 && hour < 18:
		return domain.TimeSlotAfternoon
	case hour >= 18 && hour < 23:
		return domain.TimeSlotEvening
	case hour >= 23 || hour < 6:
		return domain.TimeSlotNight
	default:
		return domain.TimeSlotMorning
	}
}

// ResolveHallType parses roomType (supporting both DB values like "2D" and enum names like "TWO_D"),
// silently defaulting nil or unrecognized values to TWO_D to mirror PriceConfigServiceImpl.
func ResolveHallType(roomType *string) domain.HallType {
	if roomType == nil {
		return domain.HallTypeTwoD
	}
	parsed, err := domain.HallTypeFromDB(roomType)
	if err != nil || parsed == nil {
		return domain.HallTypeTwoD
	}
	return *parsed
}

// ComputeSeatTotalVND returns basePrice + surcharge + seatExtra in whole VND using overflow-checked int64.
func ComputeSeatTotalVND(basePrice, surcharge, seatExtra int64) (int64, error) {
	sum, ok := safeAddInt64(basePrice, surcharge)
	if !ok {
		return 0, domain.NewBusinessException("Calculated seat price exceeds supported range")
	}
	total, ok := safeAddInt64(sum, seatExtra)
	if !ok {
		return 0, domain.NewBusinessException("Calculated seat price exceeds supported range")
	}
	return total, nil
}

func safeAddInt64(a, b int64) (int64, bool) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, false
	}
	if b < 0 && a < math.MinInt64-b {
		return 0, false
	}
	return a + b, true
}
