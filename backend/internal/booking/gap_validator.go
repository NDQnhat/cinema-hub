package booking

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/domain"
)

// ValidateNoSingleSeatGap enforces the cinema anti-single-seat-gap rule:
// prevents a selection from stranding a new single empty seat (gap of length 1)
// inside any contiguous physical seat segment of a row.
// Pure and safe for concurrent execution (does not mutate input slices).
func ValidateNoSingleSeatGap(seats []ShowtimeSeatRecord, requestedSeatIDs []int64, now time.Time) error {
	if len(seats) == 0 || len(requestedSeatIDs) == 0 {
		return nil
	}

	evalTime := now
	if evalTime.IsZero() {
		evalTime = time.Now()
	}

	requestedSet := make(map[int64]struct{}, len(requestedSeatIDs))
	for _, id := range requestedSeatIDs {
		requestedSet[id] = struct{}{}
	}

	byRow := make(map[string][]ShowtimeSeatRecord)
	affectedRows := make(map[string]struct{})

	for _, ss := range seats {
		if !ss.HasSeat || ss.SeatID == 0 {
			continue
		}
		if ss.SeatIsActive != nil && !*ss.SeatIsActive {
			continue
		}
		if ss.SeatIsDeleted {
			continue
		}
		rowKey := strings.ToUpper(strings.TrimSpace(ss.SeatRow))
		byRow[rowKey] = append(byRow[rowKey], ss)
		if _, requested := requestedSet[ss.SeatID]; requested {
			affectedRows[rowKey] = struct{}{}
		}
	}

	for rowKey := range affectedRows {
		rowSeats := byRow[rowKey]
		if len(rowSeats) < 2 {
			continue
		}
		sort.SliceStable(rowSeats, func(i, j int) bool {
			return rowSeats[i].SeatNumber < rowSeats[j].SeatNumber
		})
		for _, segment := range splitContiguousSegments(rowSeats) {
			if err := validateGapSegment(segment, requestedSet, evalTime); err != nil {
				return err
			}
		}
	}
	return nil
}

func splitContiguousSegments(sortedRowSeats []ShowtimeSeatRecord) [][]ShowtimeSeatRecord {
	var segments [][]ShowtimeSeatRecord
	var current []ShowtimeSeatRecord
	hasPrev := false
	prevSeatNumber := 0

	for _, ss := range sortedRowSeats {
		seatNum := ss.SeatNumber
		if hasPrev && seatNum-prevSeatNumber > 1 {
			segments = append(segments, current)
			current = nil
		}
		current = append(current, ss)
		prevSeatNumber = seatNum
		hasPrev = true
	}
	if len(current) > 0 {
		segments = append(segments, current)
	}
	return segments
}

func validateGapSegment(segment []ShowtimeSeatRecord, requestedSet map[int64]struct{}, evalTime time.Time) error {
	n := len(segment)
	if n < 2 {
		return nil
	}

	touchesSegment := false
	for _, ss := range segment {
		if _, ok := requestedSet[ss.SeatID]; ok {
			touchesSegment = true
			break
		}
	}
	if !touchesSegment {
		return nil
	}

	beforeFree := make([]bool, n)
	afterFree := make([]bool, n)
	for i, ss := range segment {
		freeBefore := isSeatFree(ss, evalTime)
		beforeFree[i] = freeBefore
		_, selected := requestedSet[ss.SeatID]
		afterFree[i] = freeBefore && !selected
	}

	i := 0
	for i < n {
		if !afterFree[i] {
			i++
			continue
		}
		runStart := i
		for i < n && afterFree[i] {
			i++
		}
		if i-runStart == 1 && measureFreeRunLength(beforeFree, runStart) > 1 {
			orphan := segment[runStart]
			seatLabel := orphan.SeatRow + strconv.Itoa(orphan.SeatNumber)
			return domain.NewBusinessException(
				"Không được để trống 1 ghế lẻ (" + seatLabel + "). Vui lòng chọn thêm hoặc chọn ghế liền kề.",
			)
		}
	}
	return nil
}

func measureFreeRunLength(freeFlags []bool, idx int) int {
	if !freeFlags[idx] {
		return 0
	}
	left := idx
	for left > 0 && freeFlags[left-1] {
		left--
	}
	right := idx
	for right < len(freeFlags)-1 && freeFlags[right+1] {
		right++
	}
	return right - left + 1
}

func isSeatFree(ss ShowtimeSeatRecord, now time.Time) bool {
	if ss.Status == domain.ShowtimeSeatStatusAvailable {
		return true
	}
	return ss.Status == domain.ShowtimeSeatStatusHeld &&
		ss.HeldUntil != nil &&
		!ss.HeldUntil.After(now)
}
