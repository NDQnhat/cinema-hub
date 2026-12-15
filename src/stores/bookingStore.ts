import { create } from 'zustand';
import type { ComboOrderItem, Promotion, Seat } from '../types';

interface BookingState {
  showtimeId: number | null;
  bookingId: number | null;
  selectedSeats: Seat[];
  selectedCombos: ComboOrderItem[];
  appliedPromotion: Promotion | null;
  discountAmount: number;
  ticketTotal: number;
  comboTotal: number;
  totalPrice: number;

  setShowtimeId: (id: number) => void;
  setBookingId: (id: number) => void;
  setSelectedSeats: (seats: Seat[]) => void;
  toggleSeat: (seat: Seat) => void;
  setSelectedCombos: (combos: ComboOrderItem[]) => void;
  setComboTotal: (comboTotal: number) => void;
  updateComboQuantity: (comboId: number, quantity: number) => void;
  setAppliedPromotion: (promo: Promotion | null, discount: number) => void;
  calculateTotals: () => void;
  resetBooking: () => void;
}

const useBookingStore = create<BookingState>((set, get) => ({
  showtimeId: null,
  bookingId: null,
  selectedSeats: [],
  selectedCombos: [],
  appliedPromotion: null,
  discountAmount: 0,
  ticketTotal: 0,
  comboTotal: 0,
  totalPrice: 0,

  setShowtimeId: (id) => set({ showtimeId: id }),
  setBookingId: (id) => set({ bookingId: id }),

  setSelectedSeats: (seats) => {
    const ticketTotal = seats.reduce((sum, s) => sum + s.price, 0);
    set({ selectedSeats: seats, ticketTotal });
    get().calculateTotals();
  },

  toggleSeat: (seat) => {
    const { selectedSeats } = get();
    const existing = selectedSeats.find((s) => s.id === seat.id);
    let newSeats: Seat[];
    if (existing) {
      newSeats = selectedSeats.filter((s) => s.id !== seat.id);
    } else {
      newSeats = [...selectedSeats, seat];
    }
    const ticketTotal = newSeats.reduce((sum, s) => sum + s.price, 0);
    set({ selectedSeats: newSeats, ticketTotal });
    get().calculateTotals();
  },

  setSelectedCombos: (combos) => {
    set({ selectedCombos: combos });
    get().calculateTotals();
  },

  setComboTotal: (comboTotal) => {
    set({ comboTotal });
    get().calculateTotals();
  },

  updateComboQuantity: (comboId, quantity) => {
    const { selectedCombos } = get();
    if (quantity <= 0) {
      set({ selectedCombos: selectedCombos.filter((c) => c.comboId !== comboId) });
    } else {
      const existing = selectedCombos.find((c) => c.comboId === comboId);
      if (existing) {
        set({
          selectedCombos: selectedCombos.map((c) =>
            c.comboId === comboId ? { ...c, quantity } : c
          ),
        });
      } else {
        set({ selectedCombos: [...selectedCombos, { comboId, quantity }] });
      }
    }
    get().calculateTotals();
  },

  setAppliedPromotion: (promo, discount) => {
    set({ appliedPromotion: promo, discountAmount: discount });
    get().calculateTotals();
  },

  calculateTotals: () => {
    const { ticketTotal, comboTotal, discountAmount } = get();
    const total = Math.max(0, ticketTotal + comboTotal - discountAmount);
    set({ totalPrice: total });
  },

  resetBooking: () =>
    set({
      showtimeId: null,
      bookingId: null,
      selectedSeats: [],
      selectedCombos: [],
      appliedPromotion: null,
      discountAmount: 0,
      ticketTotal: 0,
      comboTotal: 0,
      totalPrice: 0,
    }),
}));

export default useBookingStore;
