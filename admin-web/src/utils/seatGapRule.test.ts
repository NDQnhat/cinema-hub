import { describe, expect, it } from 'vitest';
import { validateNoSingleSeatGap, type PosSeatItem } from './seatGapRule';

const makeSeat = (id: number, row: string, column: number, status = 'AVAILABLE'): PosSeatItem => ({
  id,
  seatNumber: `${row}${column}`,
  row,
  column,
  status,
});

describe('validateNoSingleSeatGap (admin-web POS)', () => {
  it('rejects orphan seat left between booked and selected seats', () => {
    const seats = [
      makeSeat(1, 'A', 1, 'BOOKED'),
      makeSeat(2, 'A', 2, 'AVAILABLE'),
      makeSeat(3, 'A', 3, 'AVAILABLE'),
      makeSeat(4, 'A', 4, 'AVAILABLE'),
    ];
    const result = validateNoSingleSeatGap(seats, [seats[2]]);
    expect(result.valid).toBe(false);
    expect(result.orphanSeatLabel).toBe('A2');
  });

  it('allows selecting remaining two contiguous seats together', () => {
    const seats = [
      makeSeat(1, 'A', 1, 'BOOKED'),
      makeSeat(2, 'A', 2, 'AVAILABLE'),
      makeSeat(3, 'A', 3, 'AVAILABLE'),
    ];
    expect(validateNoSingleSeatGap(seats, [seats[1], seats[2]])).toEqual({ valid: true });
  });
});
