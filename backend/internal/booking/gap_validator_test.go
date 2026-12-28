package booking

import (
	"strings"
	"sync"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/domain"
)

func buildGapRow(row string, count int) []ShowtimeSeatRecord {
	active := true
	list := make([]ShowtimeSeatRecord, 0, count)
	for i := 1; i <= count; i++ {
		list = append(list, ShowtimeSeatRecord{
			ID:            int64(100 + i),
			ShowtimeID:    1,
			SeatID:        int64(i),
			Status:        domain.ShowtimeSeatStatusAvailable,
			HasSeat:       true,
			SeatRow:       row,
			SeatNumber:    i,
			SeatIsActive:  &active,
			SeatIsDeleted: false,
		})
	}
	return list
}

func TestValidateNoSingleSeatGapAll12JavaCases(t *testing.T) {
	now := time.Now()

	t.Run("blocksSingleSeatGapInMiddle", func(t *testing.T) {
		seats := buildGapRow("A", 6)
		err := ValidateNoSingleSeatGap(seats, []int64{1, 3}, now)
		if err == nil || !strings.Contains(err.Error(), "A2") {
			t.Fatalf("expected A2 gap error, got %v", err)
		}
	})

	t.Run("blocksLeftEdgeSingleOrphan", func(t *testing.T) {
		seats := buildGapRow("A", 6)
		err := ValidateNoSingleSeatGap(seats, []int64{2, 3}, now)
		if err == nil || !strings.Contains(err.Error(), "A1") {
			t.Fatalf("expected A1 orphan error, got %v", err)
		}
	})

	t.Run("blocksRightEdgeSingleOrphan", func(t *testing.T) {
		seats := buildGapRow("A", 6)
		err := ValidateNoSingleSeatGap(seats, []int64{4, 5}, now)
		if err == nil || !strings.Contains(err.Error(), "A6") {
			t.Fatalf("expected A6 orphan error, got %v", err)
		}
	})

	t.Run("blocksSingleGapNextToAlreadyBookedSeat", func(t *testing.T) {
		seats := buildGapRow("A", 6)
		seats[0].Status = domain.ShowtimeSeatStatusBooked
		seats[1].Status = domain.ShowtimeSeatStatusBooked
		err := ValidateNoSingleSeatGap(seats, []int64{4}, now)
		if err == nil || !strings.Contains(err.Error(), "A3") {
			t.Fatalf("expected A3 gap error, got %v", err)
		}
	})

	t.Run("blocksSingleGapNextToActiveUnexpiredHold", func(t *testing.T) {
		seats := buildGapRow("A", 6)
		heldUntil := now.Add(5 * time.Minute)
		seats[0].Status = domain.ShowtimeSeatStatusHeld
		seats[0].HeldUntil = &heldUntil
		err := ValidateNoSingleSeatGap(seats, []int64{3, 4}, now)
		if err == nil || !strings.Contains(err.Error(), "A2") {
			t.Fatalf("expected A2 gap error, got %v", err)
		}
	})

	t.Run("allowsAdjacentSelectionWithoutGaps", func(t *testing.T) {
		seats := buildGapRow("A", 6)
		if err := ValidateNoSingleSeatGap(seats, []int64{1, 2}, now); err != nil {
			t.Fatalf("unexpected error for A1,A2: %v", err)
		}
		if err := ValidateNoSingleSeatGap(seats, []int64{3, 4}, now); err != nil {
			t.Fatalf("unexpected error for A3,A4: %v", err)
		}
	})

	t.Run("allowsTwoOrMoreSeatGap", func(t *testing.T) {
		seats := buildGapRow("A", 8)
		if err := ValidateNoSingleSeatGap(seats, []int64{1, 4, 5}, now); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("allowsFillingPreExistingIsolatedGap", func(t *testing.T) {
		seats := buildGapRow("A", 6)
		seats[0].Status = domain.ShowtimeSeatStatusBooked
		seats[2].Status = domain.ShowtimeSeatStatusBooked
		if err := ValidateNoSingleSeatGap(seats, []int64{2}, now); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("ignoresPreExistingIsolatedGapWhenSelectingElsewhereSafely", func(t *testing.T) {
		seats := buildGapRow("A", 6)
		seats[0].Status = domain.ShowtimeSeatStatusBooked
		seats[2].Status = domain.ShowtimeSeatStatusBooked
		if err := ValidateNoSingleSeatGap(seats, []int64{4, 5, 6}, now); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("aisleJumpSplitsContiguousSegmentsCleanly", func(t *testing.T) {
		active := true
		var seats []ShowtimeSeatRecord
		for i := 1; i <= 4; i++ {
			seats = append(seats, ShowtimeSeatRecord{
				ID: int64(i), SeatID: int64(i), Status: domain.ShowtimeSeatStatusAvailable,
				HasSeat: true, SeatRow: "A", SeatNumber: i, SeatIsActive: &active,
			})
		}
		for i := 7; i <= 10; i++ {
			seats = append(seats, ShowtimeSeatRecord{
				ID: int64(i), SeatID: int64(i), Status: domain.ShowtimeSeatStatusAvailable,
				HasSeat: true, SeatRow: "A", SeatNumber: i, SeatIsActive: &active,
			})
		}
		if err := ValidateNoSingleSeatGap(seats, []int64{4, 7}, now); err != nil {
			t.Fatalf("unexpected error at aisle boundary: %v", err)
		}
	})

	t.Run("expiredHoldIsTreatedAsAvailableBeforeSelection", func(t *testing.T) {
		seats := buildGapRow("A", 4)
		expired := now.Add(-2 * time.Minute)
		seats[0].Status = domain.ShowtimeSeatStatusHeld
		seats[0].HeldUntil = &expired
		err := ValidateNoSingleSeatGap(seats, []int64{2}, now)
		if err == nil || !strings.Contains(err.Error(), "A1") {
			t.Fatalf("expected A1 orphan error for expired hold, got %v", err)
		}
	})

	t.Run("independentRowsDoNotInterfere", func(t *testing.T) {
		active := true
		all := buildGapRow("A", 4)
		for i := 1; i <= 4; i++ {
			all = append(all, ShowtimeSeatRecord{
				ID: int64(200 + i), SeatID: int64(10 + i), Status: domain.ShowtimeSeatStatusAvailable,
				HasSeat: true, SeatRow: "B", SeatNumber: i, SeatIsActive: &active,
			})
		}
		if err := ValidateNoSingleSeatGap(all, []int64{1, 11, 12}, now); err != nil {
			t.Fatalf("unexpected error across independent rows: %v", err)
		}
	})
}

func TestValidateNoSingleSeatGapIgnoresInactiveDeletedAndNilAndIsRaceFree(t *testing.T) {
	now := time.Now()
	inactive := false
	seats := buildGapRow("A", 5)
	seats[0].SeatIsActive = &inactive // A1 inactive -> ignored
	seats[4].SeatIsDeleted = true     // A5 deleted -> ignored
	seats = append(seats, ShowtimeSeatRecord{ID: 999, SeatID: 0, HasSeat: false})
	// Active segment is A2..A4; selecting A2+A3 leaves A4 orphan -> blocked.
	if err := ValidateNoSingleSeatGap(seats, []int64{2, 3}, now); err == nil || !strings.Contains(err.Error(), "A4") {
		t.Fatalf("expected A4 orphan error, got %v", err)
	}
	// nil IsActive treated as active.
	seats[0].SeatIsActive = nil
	seats[4].SeatIsDeleted = false
	if err := ValidateNoSingleSeatGap(seats, []int64{2, 3}, now); err == nil || !strings.Contains(err.Error(), "A1") {
		t.Fatalf("expected A1 orphan error when IsActive is nil, got %v", err)
	}

	// Concurrent -race stress test on shared slice.
	var wg sync.WaitGroup
	shared := buildGapRow("C", 6)
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := ValidateNoSingleSeatGap(shared, []int64{1, 2}, now); err != nil {
				t.Errorf("unexpected valid err: %v", err)
			}
			if err := ValidateNoSingleSeatGap(shared, []int64{1, 3}, now); err == nil {
				t.Errorf("expected gap error")
			}
		}()
	}
	wg.Wait()
}
