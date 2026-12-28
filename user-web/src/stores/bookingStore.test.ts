import { beforeEach, describe, expect, it } from 'vitest';
import useBookingStore from './bookingStore';
import type { Promotion, Seat } from '../types';

const makeSeat = (id: number, price: number): Seat => ({
  id,
  row: 'A',
  column: id,
  seatNumber: `A${id}`,
  type: 'STANDARD',
  status: 'AVAILABLE',
  price,
});

const promo: Promotion = {
  id: 1,
  code: 'GIAM50K',
  name: 'Giảm 50K',
  discountType: 'FIXED',
  discountValue: 50000,
  status: 'USABLE',
};

describe('useBookingStore', () => {
  beforeEach(() => {
    useBookingStore.getState().resetBooking();
  });

  it('toggles seats on and off while recomputing ticketTotal and totalPrice', () => {
    const s1 = makeSeat(1, 90000);
    const s2 = makeSeat(2, 120000);

    useBookingStore.getState().toggleSeat(s1);
    useBookingStore.getState().toggleSeat(s2);
    expect(useBookingStore.getState().selectedSeats).toHaveLength(2);
    expect(useBookingStore.getState().ticketTotal).toBe(210000);
    expect(useBookingStore.getState().totalPrice).toBe(210000);

    useBookingStore.getState().toggleSeat(s1);
    expect(useBookingStore.getState().selectedSeats).toHaveLength(1);
    expect(useBookingStore.getState().ticketTotal).toBe(120000);
    expect(useBookingStore.getState().totalPrice).toBe(120000);
  });

  it('adds, updates, and removes combos when quantity drops to 0 or below', () => {
    useBookingStore.getState().updateComboQuantity(10, 2);
    expect(useBookingStore.getState().selectedCombos).toEqual([{ comboId: 10, quantity: 2 }]);

    useBookingStore.getState().updateComboQuantity(10, 3);
    expect(useBookingStore.getState().selectedCombos).toEqual([{ comboId: 10, quantity: 3 }]);

    useBookingStore.getState().updateComboQuantity(10, 0);
    expect(useBookingStore.getState().selectedCombos).toEqual([]);
  });

  it('combines tickets, combos, and discounts and clamps totalPrice at 0', () => {
    useBookingStore.getState().setSelectedSeats([makeSeat(1, 40000)]);
    useBookingStore.getState().setComboTotal(25000);
    useBookingStore.getState().setAppliedPromotion(promo, 50000);
    expect(useBookingStore.getState().totalPrice).toBe(15000);

    useBookingStore.getState().setAppliedPromotion(promo, 999999);
    expect(useBookingStore.getState().totalPrice).toBe(0);
  });

  it('resets all booking state cleanly', () => {
    useBookingStore.getState().setShowtimeId(5);
    useBookingStore.getState().setBookingId(99);
    useBookingStore.getState().setSelectedSeats([makeSeat(1, 100000)]);
    useBookingStore.getState().setComboTotal(50000);
    useBookingStore.getState().setAppliedPromotion(promo, 20000);

    useBookingStore.getState().resetBooking();
    const state = useBookingStore.getState();
    expect(state.showtimeId).toBeNull();
    expect(state.bookingId).toBeNull();
    expect(state.selectedSeats).toEqual([]);
    expect(state.selectedCombos).toEqual([]);
    expect(state.appliedPromotion).toBeNull();
    expect(state.discountAmount).toBe(0);
    expect(state.ticketTotal).toBe(0);
    expect(state.comboTotal).toBe(0);
    expect(state.totalPrice).toBe(0);
  });
});
