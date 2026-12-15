package com.ptit.movie.service;

import com.ptit.movie.entity.Seat;
import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.exception.BusinessException;
import org.junit.jupiter.api.Test;

import java.time.LocalDateTime;
import java.util.ArrayList;
import java.util.List;

import static org.junit.jupiter.api.Assertions.*;

class SeatSelectionRuleValidatorTest {

    private final SeatSelectionRuleValidator validator = new SeatSelectionRuleValidator();

    private List<ShowtimeSeat> buildRow(String row, int count) {
        List<ShowtimeSeat> list = new ArrayList<>();
        for (int i = 1; i <= count; i++) {
            Seat seat = Seat.builder()
                    .id((long) i)
                    .row(row)
                    .seatNumber(i)
                    .isActive(true)
                    .isDeleted(false)
                    .build();
            list.add(ShowtimeSeat.builder()
                    .id((long) (100 + i))
                    .seat(seat)
                    .status(ShowtimeSeatStatus.AVAILABLE)
                    .build());
        }
        return list;
    }

    @Test
    void blocksSingleSeatGapInMiddle() {
        List<ShowtimeSeat> seats = buildRow("A", 6);
        BusinessException ex = assertThrows(BusinessException.class,
                () -> validator.validateNoSingleSeatGap(seats, List.of(1L, 3L), LocalDateTime.now()));
        assertTrue(ex.getMessage().contains("A2"));
    }

    @Test
    void blocksLeftEdgeSingleOrphan() {
        List<ShowtimeSeat> seats = buildRow("A", 6);
        BusinessException ex = assertThrows(BusinessException.class,
                () -> validator.validateNoSingleSeatGap(seats, List.of(2L, 3L), LocalDateTime.now()));
        assertTrue(ex.getMessage().contains("A1"));
    }

    @Test
    void blocksRightEdgeSingleOrphan() {
        List<ShowtimeSeat> seats = buildRow("A", 6);
        BusinessException ex = assertThrows(BusinessException.class,
                () -> validator.validateNoSingleSeatGap(seats, List.of(4L, 5L), LocalDateTime.now()));
        assertTrue(ex.getMessage().contains("A6"));
    }

    @Test
    void blocksSingleGapNextToAlreadyBookedSeat() {
        List<ShowtimeSeat> seats = buildRow("A", 6);
        seats.get(0).setStatus(ShowtimeSeatStatus.BOOKED); // A1 booked
        seats.get(1).setStatus(ShowtimeSeatStatus.BOOKED); // A2 booked
        // User selects A4, leaving A3 trapped between A2 and A4
        BusinessException ex = assertThrows(BusinessException.class,
                () -> validator.validateNoSingleSeatGap(seats, List.of(4L), LocalDateTime.now()));
        assertTrue(ex.getMessage().contains("A3"));
    }

    @Test
    void blocksSingleGapNextToActiveUnexpiredHold() {
        LocalDateTime now = LocalDateTime.now();
        List<ShowtimeSeat> seats = buildRow("A", 6);
        seats.get(0).setStatus(ShowtimeSeatStatus.HELD);
        seats.get(0).setHeldUntil(now.plusMinutes(5));
        BusinessException ex = assertThrows(BusinessException.class,
                () -> validator.validateNoSingleSeatGap(seats, List.of(3L, 4L), now));
        assertTrue(ex.getMessage().contains("A2"));
    }

    @Test
    void allowsAdjacentSelectionWithoutGaps() {
        List<ShowtimeSeat> seats = buildRow("A", 6);
        assertDoesNotThrow(() ->
                validator.validateNoSingleSeatGap(seats, List.of(1L, 2L), LocalDateTime.now()));
        assertDoesNotThrow(() ->
                validator.validateNoSingleSeatGap(seats, List.of(3L, 4L), LocalDateTime.now()));
    }

    @Test
    void allowsTwoOrMoreSeatGap() {
        List<ShowtimeSeat> seats = buildRow("A", 8);
        assertDoesNotThrow(() ->
                validator.validateNoSingleSeatGap(seats, List.of(1L, 4L, 5L), LocalDateTime.now()));
    }

    @Test
    void allowsFillingPreExistingIsolatedGap() {
        List<ShowtimeSeat> seats = buildRow("A", 6);
        seats.get(0).setStatus(ShowtimeSeatStatus.BOOKED); // A1
        seats.get(2).setStatus(ShowtimeSeatStatus.BOOKED); // A3 -> A2 is pre-existing gap
        assertDoesNotThrow(() ->
                validator.validateNoSingleSeatGap(seats, List.of(2L), LocalDateTime.now()));
    }

    @Test
    void ignoresPreExistingIsolatedGapWhenSelectingElsewhereSafely() {
        List<ShowtimeSeat> seats = buildRow("A", 6);
        seats.get(0).setStatus(ShowtimeSeatStatus.BOOKED); // A1
        seats.get(2).setStatus(ShowtimeSeatStatus.BOOKED); // A3 -> A2 is pre-existing isolated gap
        assertDoesNotThrow(() ->
                validator.validateNoSingleSeatGap(seats, List.of(4L, 5L, 6L), LocalDateTime.now()));
    }

    @Test
    void aisleJumpSplitsContiguousSegmentsCleanly() {
        List<ShowtimeSeat> seats = new ArrayList<>();
        // Segment 1: A1..A4
        for (int i = 1; i <= 4; i++) {
            Seat s = Seat.builder().id((long) i).row("A").seatNumber(i).isActive(true).isDeleted(false).build();
            seats.add(ShowtimeSeat.builder().id((long) i).seat(s).status(ShowtimeSeatStatus.AVAILABLE).build());
        }
        // Aisle gap (no seat 5 or 6), Segment 2: A7..A10
        for (int i = 7; i <= 10; i++) {
            Seat s = Seat.builder().id((long) i).row("A").seatNumber(i).isActive(true).isDeleted(false).build();
            seats.add(ShowtimeSeat.builder().id((long) i).seat(s).status(ShowtimeSeatStatus.AVAILABLE).build());
        }
        // Selecting A4 + A7 at aisle boundaries leaves [A1..A3] (3) and [A8..A10] (3) -> valid!
        assertDoesNotThrow(() ->
                validator.validateNoSingleSeatGap(seats, List.of(4L, 7L), LocalDateTime.now()));
    }

    @Test
    void expiredHoldIsTreatedAsAvailableBeforeSelection() {
        LocalDateTime now = LocalDateTime.now();
        List<ShowtimeSeat> seats = buildRow("A", 4);
        seats.get(0).setStatus(ShowtimeSeatStatus.HELD);
        seats.get(0).setHeldUntil(now.minusMinutes(2)); // Expired hold -> effectively available
        // Selecting A2 leaves expired-hold A1 orphaned on left edge -> blocked
        BusinessException ex = assertThrows(BusinessException.class,
                () -> validator.validateNoSingleSeatGap(seats, List.of(2L), now));
        assertTrue(ex.getMessage().contains("A1"));
    }

    @Test
    void independentRowsDoNotInterfere() {
        List<ShowtimeSeat> rowA = buildRow("A", 4);
        List<ShowtimeSeat> all = new ArrayList<>(rowA);
        for (int i = 1; i <= 4; i++) {
            Seat s = Seat.builder().id((long) (10 + i)).row("B").seatNumber(i).isActive(true).isDeleted(false).build();
            all.add(ShowtimeSeat.builder().id((long) (200 + i)).seat(s).status(ShowtimeSeatStatus.AVAILABLE).build());
        }
        assertDoesNotThrow(() ->
                validator.validateNoSingleSeatGap(all, List.of(1L, 11L, 12L), LocalDateTime.now()));
    }
}
