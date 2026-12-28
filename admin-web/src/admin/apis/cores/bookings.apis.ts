import { axiosClient } from "./axios-client";
import { asRecord, type ApiRecord } from "./types";

const adaptBooking = (rawItem: unknown): ApiRecord | null => {
  if (!rawItem || typeof rawItem !== "object") return null;
  const item = asRecord(rawItem);
  const showtime = asRecord(item.showtime);

  return {
    ...item,
    id: String(item.id ?? item.bookingId ?? item.booking_id ?? ""),
    userId: String(item.userId ?? item.user_id ?? ""),
    showtimeId: String(item.showtimeId ?? item.showtime_id ?? ""),
    totalSeats: item.totalSeats ?? item.total_seats ?? 0,
    totalPrice: item.finalAmount ?? item.final_amount ?? item.totalPrice ?? item.total_price ?? 0,
    createdAt: item.createdAt || item.created_at || "",
    updatedAt: item.updatedAt || item.updated_at || "",
    movieTitle: item.movieTitle ?? item.movie_title ?? "",
    seatCodes: item.seatCodes ?? item.seat_codes ?? "",
    userFullName: item.userFullName ?? item.user_full_name ?? "",
    userEmail: item.userEmail ?? item.user_email ?? "",
    cinemaId: item.cinemaId ?? item.cinema_id ?? null,
    cinemaName: item.cinemaName ?? item.cinema_name ?? "",
    roomId: item.roomId ?? item.room_id ?? null,
    roomName: item.roomName ?? item.room_name ?? "",
    showtimeStartTime: item.showtimeStartTime ?? item.showtime_start_time ?? showtime.startTime ?? "",
    user: item.user,
    showtime: item.showtime,
    movie: item.movie,
    screenroom: item.screenroom,
    theater: item.theater,
    payment: item.payment || null,
  };
};
export const BookingApis = {
  getAll: async (): Promise<Array<ApiRecord | null>> => {
    const res = await axiosClient.get("/admin/bookings");
    const list: unknown[] = Array.isArray(res.data?.data) ? res.data.data : [];
    return list.map(adaptBooking);
  },
  getById: async (id: string | number) => {
    const res = await axiosClient.get(`/admin/bookings/${id}`);
    return adaptBooking(res.data?.data);
  },
  getByUserId: async (userId: string | number): Promise<Array<ApiRecord | null>> => {
    const res = await axiosClient.get(`/admin/bookings/user/${userId}`);
    const list: unknown[] = Array.isArray(res.data?.data) ? res.data.data : [];
    return list.map(adaptBooking);
  },
  create: async (data: { userId: string | number; showtimeId: string | number; seatIds?: number[] }) => {
    const payload = {
      user_id: typeof data.userId === "string" ? parseInt(data.userId, 10) : data.userId,
      showtime_id: typeof data.showtimeId === "string" ? parseInt(data.showtimeId, 10) : data.showtimeId,
      seat_ids: data.seatIds || [],
    };
    const res = await axiosClient.post("/admin/bookings", payload);
    return adaptBooking(res.data?.data);
  },
  update: async (id: string | number, data: { status?: string }) => {
    const payload = {
      status: data.status || "CONFIRMED",
    };
    const res = await axiosClient.put(`/admin/bookings/${id}`, payload);
    return adaptBooking(res.data?.data) ?? { id: String(id), status: payload.status };
  },
  delete: async (id: string | number) => {
    const res = await axiosClient.delete(`/admin/bookings/${id}`);
    return res.data?.data;
  },
};
