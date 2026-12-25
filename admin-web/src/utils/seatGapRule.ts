export interface PosSeatItem {
  id: number;
  seatNumber: string;
  row: string;
  column: number;
  status: string;
}

export interface SeatGapValidationResult {
  valid: boolean;
  orphanSeatLabel?: string;
  message?: string;
}

const isFreeBefore = (seat: PosSeatItem): boolean =>
  String(seat.status || "").toUpperCase() === "AVAILABLE";

const measureRunLength = (flags: boolean[], idx: number): number => {
  if (!flags[idx]) return 0;
  let left = idx;
  while (left > 0 && flags[left - 1]) left -= 1;
  let right = idx;
  while (right < flags.length - 1 && flags[right + 1]) right += 1;
  return right - left + 1;
};

export const validateNoSingleSeatGap = (
  allSeats: PosSeatItem[],
  selectedSeats: PosSeatItem[]
): SeatGapValidationResult => {
  if (!allSeats.length || !selectedSeats.length) {
    return { valid: true };
  }

  const selectedIds = new Set(selectedSeats.map((s) => s.id));
  const affectedRows = new Set(selectedSeats.map((s) => (s.row || "").trim()));
  const byRow = new Map<string, PosSeatItem[]>();

  for (const seat of allSeats) {
    const rowKey = (seat.row || "").trim();
    if (!affectedRows.has(rowKey)) continue;
    const list = byRow.get(rowKey) || [];
    list.push(seat);
    byRow.set(rowKey, list);
  }

  for (const [, rowSeats] of byRow) {
    if (rowSeats.length < 2) continue;
    const sorted = [...rowSeats].sort((a, b) => a.column - b.column);
    const segments: PosSeatItem[][] = [];
    let current: PosSeatItem[] = [];
    let prevCol: number | null = null;
    for (const s of sorted) {
      if (prevCol !== null && s.column - prevCol > 1) {
        segments.push(current);
        current = [];
      }
      current.push(s);
      prevCol = s.column;
    }
    if (current.length) segments.push(current);

    for (const seg of segments) {
      if (seg.length < 2) continue;
      if (!seg.some((s) => selectedIds.has(s.id))) continue;

      const beforeFree = seg.map((s) => isFreeBefore(s));
      const afterFree = seg.map((s, idx) => beforeFree[idx] && !selectedIds.has(s.id));

      let i = 0;
      while (i < seg.length) {
        if (!afterFree[i]) {
          i += 1;
          continue;
        }
        const runStart = i;
        while (i < seg.length && afterFree[i]) i += 1;
        const runLen = i - runStart;
        if (runLen === 1 && measureRunLength(beforeFree, runStart) > 1) {
          const orphan = seg[runStart];
          const label = orphan.seatNumber || `${orphan.row}${orphan.column}`;
          return {
            valid: false,
            orphanSeatLabel: label,
            message: `Không được để trống 1 ghế lẻ (${label}). Vui lòng chọn thêm hoặc chọn ghế liền kề.`,
          };
        }
      }
    }
  }

  return { valid: true };
};
