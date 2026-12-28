import { describe, expect, it } from 'vitest';
import { validateNoSingleSeatGap } from './seatGapRule';
import type { Seat } from '../types';

const makeSeat = (id: number, row: string, column: number, status: Seat['status'] = 'AVAILABLE'): Seat => ({
  id,
  row,
  column,
  seatNumber: `${row}${column}`,
  type: 'STANDARD',
  status,
  price: 90000,
});

describe('validateNoSingleSeatGap (user-web)', () => {
  it('allows empty selection', () => {
    const seats = [makeSeat(1, 'A', 1), makeSeat(2, 'A', 2)];
    expect(validateNoSingleSeatGap(seats, [])).toEqual({ valid: true });
  });

  it('rejects leaving a single orphan seat at the start of a row', () => {
    const seats = [makeSeat(1, 'A', 1), makeSeat(2, 'A', 2), makeSeat(3, 'A', 3), makeSeat(4, 'A', 4)];
    const result = validateNoSingleSeatGap(seats, [seats[1]]);
    expect(result.valid).toBe(false);
    expect(result.orphanSeatLabel).toBe('A1');
  });

  it('rejects leaving a single orphan seat between booked and selected seats', () => {
    const seats = [
      makeSeat(1, 'B', 1, 'BOOKED'),
      makeSeat(2, 'B', 2, 'AVAILABLE'),
      makeSeat(3, 'B', 3, 'AVAILABLE'),
      makeSeat(4, 'B', 4, 'AVAILABLE'),
    ];
    const result = validateNoSingleSeatGap(seats, [seats[2]]);
    expect(result.valid).toBe(false);
    expect(result.orphanSeatLabel).toBe('B2');
  });

  it('allows selecting contiguous seats from the edge without orphans', () => {
    const seats = [makeSeat(1, 'C', 1), makeSeat(2, 'C', 2), makeSeat(3, 'C', 3), makeSeat(4, 'C', 4)];
    expect(validateNoSingleSeatGap(seats, [seats[0], seats[1]])).toEqual({ valid: true });
  });

  it('treats aisles (column delta > 1) as separate segments', () => {
    const seats = [
      makeSeat(1, 'D', 1),
      makeSeat(2, 'D', 2),
      makeSeat(3, 'D', 4),
      makeSeat(4, 'D', 5),
    ];
    expect(validateNoSingleSeatGap(seats, [seats[0], seats[1]])).toEqual({ valid: true });
  });
});
