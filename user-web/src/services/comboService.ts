import axiosClient from '../api/axiosClient';
import { mapCombo, unwrapList } from '../api/adapters';
import type { AddComboRequest, Combo } from '../types';

const comboService = {
  getCombos: async (): Promise<Combo[]> => {
    const res = await axiosClient.get('/combos');
    return unwrapList(res.data, mapCombo);
  },
  addComboToBooking: async (data: AddComboRequest): Promise<void> => {
    const items = data.comboItems.filter((item) => item.quantity > 0);
    // Gửi tuần tự để tránh xung đột cập nhật đồng thời trên cùng một booking
    for (const item of items) {
      await axiosClient.post('/combos/add-to-booking', null, {
        params: {
          bookingId: data.bookingId,
          concessionId: item.comboId,
          quantity: item.quantity,
        },
      });
    }
  },
  replaceBookingCombos: async (bookingId: number, comboItems: { comboId: number; quantity: number }[]): Promise<void> => {
    const items = comboItems
      .filter((item) => item.quantity > 0)
      .map((item) => ({ concession_id: item.comboId, quantity: item.quantity }));
    await axiosClient.put(`/combos/booking/${bookingId}`, { items });
  },
};

export default comboService;
