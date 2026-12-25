import axiosClient from '../api/axiosClient';
import { mapBooking, unwrapApiResponse, unwrapList, valueOf } from '../api/adapters';
import type { Booking, BookingRequest } from '../types';

export type RefundRequestStatus = 'PENDING' | 'APPROVED' | 'REJECTED';

export interface RefundRequestItem {
  id: number;
  bookingId: number;
  bookingCode: string;
  movieTitle?: string;
  amount: number;
  reason: string;
  status: RefundRequestStatus;
  adminNote?: string;
  reviewedByName?: string;
  reviewedAt?: string;
  createdAt?: string;
}

const optStr = (v: unknown): string | undefined =>
  v !== undefined && v !== null ? String(v) : undefined;

const mapRefundRequest = (raw: any): RefundRequestItem | null => {
  if (!raw) return null;
  return {
    id: Number(valueOf(raw, 'id') ?? 0),
    bookingId: Number(valueOf(raw, 'bookingId', 'booking_id') ?? 0),
    bookingCode: String(valueOf(raw, 'bookingCode', 'booking_code') ?? ''),
    movieTitle: optStr(valueOf(raw, 'movieTitle', 'movie_title')),
    amount: Number(valueOf(raw, 'amount') ?? 0),
    reason: String(valueOf(raw, 'reason') ?? ''),
    status: String(valueOf(raw, 'status') ?? 'PENDING').toUpperCase() as RefundRequestStatus,
    adminNote: optStr(valueOf(raw, 'adminNote', 'admin_note')),
    reviewedByName: optStr(valueOf(raw, 'reviewedByName', 'reviewed_by_name')),
    reviewedAt: optStr(valueOf(raw, 'reviewedAt', 'reviewed_at')),
    createdAt: optStr(valueOf(raw, 'createdAt', 'created_at')),
  };
};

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
  submitRefundRequest: async (bookingId: number, reason: string): Promise<RefundRequestItem | null> => {
    const res = await axiosClient.post(`/bookings/${bookingId}/refund-request`, { reason });
    return mapRefundRequest(unwrapApiResponse(res.data));
  },
  getRefundRequest: async (bookingId: number): Promise<RefundRequestItem | null> => {
    const res = await axiosClient.get(`/bookings/${bookingId}/refund-request`);
    return mapRefundRequest(unwrapApiResponse(res.data));
  },
  expireBooking: async (id: number): Promise<void> => {
    await axiosClient.put(`/bookings/${id}/expire`);
  },
  confirmBooking: async (id: number): Promise<void> => {
    await axiosClient.put(`/bookings/${id}/confirm`);
  },
};

export default bookingService;
