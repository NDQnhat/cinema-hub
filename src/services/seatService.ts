import axiosClient from '../api/axiosClient';
import { mapSeat, unwrapList } from '../api/adapters';
import type { Seat } from '../types';

const seatService = {
  getSeatsByShowtime: async (showtimeId: number): Promise<Seat[]> => {
    const res = await axiosClient.get(`/seats/showtime/${showtimeId}`);
    return unwrapList(res.data, mapSeat);
  },
};

export default seatService;
