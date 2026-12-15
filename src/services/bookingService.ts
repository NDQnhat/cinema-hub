import axiosClient from '../api/axiosClient';
import { mapBooking, unwrapList } from '../api/adapters';
import type { Booking, BookingRequest } from '../types';

const bookingService = {
  createBooking: async (data: BookingRequest): Promise<Booking> => {
    const res = await axiosClient.post('/bookings', {
      showtime_id: data.showtimeId,
      seat_ids: data.seatIds,
    });
    return mapBooking(res.data);
  },
  getMyBookings: async (status?: string): Promise<Booking[]> => {
    try {
      const res = await axiosClient.get('/bookings/my', { params: { status } });
      return unwrapList(res.data, mapBooking);
    } catch {
      return [];
    }
  },
  getBookingById: async (id: number): Promise<Booking> => {
    const res = await axiosClient.get(`/bookings/${id}`);
    return mapBooking(res.data);
  },
  cancelBooking: async (id: number): Promise<void> => {
    await axiosClient.put(`/bookings/${id}/cancel`);
  },
  expireBooking: async (id: number): Promise<void> => {
    await axiosClient.put(`/bookings/${id}/expire`);
  },
  confirmBooking: async (id: number): Promise<void> => {
    await axiosClient.put(`/bookings/${id}/confirm`);
  },
};

export default bookingService;
