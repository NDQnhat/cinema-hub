package com.ptit.movie.service;

import com.ptit.movie.entity.Seat;
import com.ptit.movie.entity.ShowtimeSeat;
import com.ptit.movie.entity.enums.ShowtimeSeatStatus;
import com.ptit.movie.exception.BusinessException;
import org.springframework.stereotype.Component;

import java.time.LocalDateTime;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;

/**
 * Enforces the cinema anti-single-seat-gap rule:
 * prevents a selection from stranding a new single empty seat (gap of length 1)
 * inside any contiguous physical seat segment of a row.
 */
@Component
public class SeatSelectionRuleValidator {

    public void validateNoSingleSeatGap(
            List<ShowtimeSeat> showtimeSeats,
            List<Long> requestedSeatIds,
            LocalDateTime now) {
        if (showtimeSeats == null || showtimeSeats.isEmpty()
                || requestedSeatIds == null || requestedSeatIds.isEmpty()) {
            return;
        }

        LocalDateTime evalTime = now != null ? now : LocalDateTime.now();
        Set<Long> requestedSet = new HashSet<>(requestedSeatIds);

        Map<String, List<ShowtimeSeat>> byRow = new LinkedHashMap<>();
        Set<String> affectedRows = new HashSet<>();

        for (ShowtimeSeat ss : showtimeSeats) {
            Seat seat = ss.getSeat();
            if (seat == null || seat.getId() == null) {
                continue;
            }
            if (Boolean.FALSE.equals(seat.getIsActive()) || Boolean.TRUE.equals(seat.getIsDeleted())) {
                continue;
            }
            String rowKey = seat.getRow() != null ? seat.getRow().trim() : "";
            byRow.computeIfAbsent(rowKey, k -> new ArrayList<>()).add(ss);
            if (requestedSet.contains(seat.getId())) {
                affectedRows.add(rowKey);
            }
        }

        for (String rowKey : affectedRows) {
            List<ShowtimeSeat> rowSeats = byRow.get(rowKey);
            if (rowSeats == null || rowSeats.size() < 2) {
                continue;
            }
            rowSeats.sort(Comparator.comparingInt(ss ->
                    ss.getSeat().getSeatNumber() != null ? ss.getSeat().getSeatNumber() : 0));

            for (List<ShowtimeSeat> segment : splitContiguousSegments(rowSeats)) {
                validateSegment(segment, requestedSet, evalTime);
            }
        }
    }

    private List<List<ShowtimeSeat>> splitContiguousSegments(List<ShowtimeSeat> sortedRowSeats) {
        List<List<ShowtimeSeat>> segments = new ArrayList<>();
        List<ShowtimeSeat> current = new ArrayList<>();
        Integer prevSeatNumber = null;

        for (ShowtimeSeat ss : sortedRowSeats) {
            int seatNum = ss.getSeat().getSeatNumber() != null ? ss.getSeat().getSeatNumber() : 0;
            if (prevSeatNumber != null && seatNum - prevSeatNumber > 1) {
                segments.add(current);
                current = new ArrayList<>();
            }
            current.add(ss);
            prevSeatNumber = seatNum;
        }
        if (!current.isEmpty()) {
            segments.add(current);
        }
        return segments;
    }

    private void validateSegment(
            List<ShowtimeSeat> segment,
            Set<Long> requestedSet,
            LocalDateTime evalTime) {
        int n = segment.size();
        if (n < 2) {
            return;
        }

        boolean touchesSegment = segment.stream()
                .anyMatch(ss -> requestedSet.contains(ss.getSeat().getId()));
        if (!touchesSegment) {
            return;
        }

        boolean[] beforeFree = new boolean[n];
        boolean[] afterFree = new boolean[n];

        for (int i = 0; i < n; i++) {
            ShowtimeSeat ss = segment.get(i);
            boolean freeBefore = isSeatFree(ss, evalTime);
            beforeFree[i] = freeBefore;
            afterFree[i] = freeBefore && !requestedSet.contains(ss.getSeat().getId());
        }

        int i = 0;
        while (i < n) {
            if (!afterFree[i]) {
                i++;
                continue;
            }
            int runStart = i;
            while (i < n && afterFree[i]) {
                i++;
            }
            int runLen = i - runStart;
            if (runLen == 1) {
                int beforeRunLen = measureFreeRunLength(beforeFree, runStart);
                if (beforeRunLen > 1) {
                    Seat orphan = segment.get(runStart).getSeat();
                    String seatLabel = (orphan.getRow() != null ? orphan.getRow() : "")
                            + (orphan.getSeatNumber() != null ? orphan.getSeatNumber() : "");
                    throw new BusinessException(
                            "Không được để trống 1 ghế lẻ (" + seatLabel
                                    + "). Vui lòng chọn thêm hoặc chọn ghế liền kề."
                    );
                }
            }
        }
    }

    private int measureFreeRunLength(boolean[] freeFlags, int idx) {
        if (!freeFlags[idx]) {
            return 0;
        }
        int left = idx;
        while (left > 0 && freeFlags[left - 1]) {
            left--;
        }
        int right = idx;
        while (right < freeFlags.length - 1 && freeFlags[right + 1]) {
            right++;
        }
        return right - left + 1;
    }

    private boolean isSeatFree(ShowtimeSeat ss, LocalDateTime now) {
        if (ss.getStatus() == ShowtimeSeatStatus.AVAILABLE) {
            return true;
        }
        return ss.getStatus() == ShowtimeSeatStatus.HELD
                && ss.getHeldUntil() != null
                && !ss.getHeldUntil().isAfter(now);
    }
}
