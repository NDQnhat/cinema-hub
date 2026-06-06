import { axiosClient } from "./axios-client";

const adaptBooking = (item: any) => {
  if (!item) return null;
  const idStr = String(item.id);
  const userStr = String(item.userId);
  const showtimeStr = String(item.showtimeId);
  return {
    ...item,
    id: idStr,
    userId: userStr,
    showtimeId: showtimeStr,
    totalSeats: item.totalSeats || 1, 
    totalPrice: item.finalAmount || item.totalPrice || 0,
    user: item.user || {
      id: userStr,
      firstName: "Khách hàng",
      lastName: "#" + userStr,
      email: `user${userStr}@ncc.com`
    },
    showtime: item.showtime || {
      id: showtimeStr,
      movieId: showtimeStr,
      screenroomId: "sr1",
      startTime: item.createdAt || new Date().toISOString()
    },
    movie: item.movie || {
      id: showtimeStr,
      title: `Phim (Suất ${showtimeStr})`,
      type: "2D",
      format: "2D"
    },
    screenroom: item.screenroom || {
      id: "sr1",
      name: "Phòng 1",
      theaterId: "1"
    },
    theater: item.theater || {
      id: "1",
      name: "NCC Cinema"
    },
    payment: item.payment || (
      (item.status === "CONFIRMED" || item.status === "CHECKED_IN" || item.status === "PAID")
        ? { id: "p-" + idStr, amount: item.finalAmount || 0, status: "COMPLETED" }
        : null
    )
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
      seatIds: data.seatIds || [1001, 1002],
    };
    const res = await axiosClient.post("/admin/bookings", payload);
    return adaptBooking(res.data?.data);
  },
  update: async (id: string | number, data: any) => {
    const payload = {
      status: data.status || "CONFIRMED"
    };
    const res = await axiosClient.put(`/admin/bookings/${id}`, payload);
    return adaptBooking(res.data?.data);
  },
  delete: async (id: string | number) => {
    const res = await axiosClient.delete(`/admin/bookings/${id}`);
    return res.data?.data;
  },
};
