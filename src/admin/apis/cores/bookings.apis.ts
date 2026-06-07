import { axiosClient } from "./axios-client";

const adaptBooking = (item: any) => {
  if (!item) return null;

  return {
    ...item,
    id: String(item.id),
    userId: String(item.userId ?? item.user_id ?? ""),
    showtimeId: String(item.showtimeId ?? item.showtime_id ?? ""),
    totalSeats: item.totalSeats ?? item.total_seats ?? 0,
    totalPrice: item.finalAmount ?? item.final_amount ?? item.totalPrice ?? item.total_price ?? 0,
    createdAt: item.createdAt || item.created_at || "",
    updatedAt: item.updatedAt || item.updated_at || "",
    user: item.user,
    showtime: item.showtime,
    movie: item.movie,
    screenroom: item.screenroom,
    theater: item.theater,
    payment: item.payment || null,
  };
};

export const BookingApis = {
  getAll: async () => {
    const res = await axiosClient.get("/admin/bookings");
    const list = res.data?.data || [];
    return list.map(adaptBooking);
  },
  getById: async (id: string | number) => {
    const res = await axiosClient.get(`/admin/bookings/${id}`);
    return adaptBooking(res.data?.data);
  },
  getByUserId: async (userId: string | number) => {
    const res = await axiosClient.get(`/admin/bookings/user/${userId}`);
    const list = res.data?.data || [];
    return list.map(adaptBooking);
  },
  create: async (data: any) => {
    const payload = {
      userId: typeof data.userId === "string" ? parseInt(data.userId, 10) : data.userId,
      showtimeId: typeof data.showtimeId === "string" ? parseInt(data.showtimeId, 10) : data.showtimeId,
      seatIds: data.seatIds || [],
    };
    const res = await axiosClient.post("/admin/bookings", payload);
    return adaptBooking(res.data?.data);
  },
  update: async (id: string | number, data: any) => {
    const payload = {
      status: data.status || "CONFIRMED",
    };
    const res = await axiosClient.put(`/admin/bookings/${id}`, payload);
    return adaptBooking(res.data?.data);
  },
  delete: async (id: string | number) => {
    const res = await axiosClient.delete(`/admin/bookings/${id}`);
    return res.data?.data;
  },
};
