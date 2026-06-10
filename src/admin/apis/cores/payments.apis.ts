import { axiosClient } from "./axios-client";

const adaptPayment = (item: any) => {
  if (!item) return null;
  const idStr = String(item.id);
  const bookingIdStr = String(item.bookingId);
  return {
    ...item,
    id: idStr,
    bookingId: bookingIdStr,
    bookingCode: item.bookingCode || item.booking_code || "",
    userEmail: item.userEmail || item.user_email || item.user?.email || "",
    amount: item.amount || 0,
    paymentMethod: item.provider || item.paymentMethod || "UNKNOWN",
    status: item.status === "SUCCESS" ? "COMPLETED" : item.status,
    transactionId: item.transactionCode || item.transactionId || idStr,
    paymentTime: item.paidAt || item.paymentTime || item.createdAt || null,
    user: item.user || {
      id: "1",
      firstName: "Khách hàng",
      lastName: "",
      email: item.userEmail || item.user_email || "khachhang@email.com",
    },
  };
};

export const PaymentsApis = {
  getAll: async () => {
    const res = await axiosClient.get("/admin/payments");
    const list = res.data?.data || [];
    const sorted = list.map(adaptPayment).sort((a: any, b: any) => {
      if (a.status === "PENDING") return -1;
      if (b.status === "PENDING") return 1;
      return 0;
    });
    return sorted;
  },
  getById: async (id: string | number) => {
    const res = await axiosClient.get(`/admin/payments/${id}`);
    return adaptPayment(res.data?.data);
  },
  getByBookingId: async (bookingId: string | number) => {
    const res = await axiosClient.get(`/admin/payments/booking/${bookingId}`);
    const list = res.data?.data || [];
    return list.map(adaptPayment);
  },
  create: async (data: any) => {
    const payload = {
      bookingId: typeof data.bookingId === "string" ? parseInt(data.bookingId, 10) : data.bookingId,
      provider: data.paymentMethod || "VNPAY",
      transactionCode: data.transactionId || ("TXN" + Date.now()),
      amount: data.amount,
      status: data.status === "COMPLETED" ? "SUCCESS" : (data.status || "SUCCESS"),
      paidAt: data.paymentTime || new Date().toISOString(),
      rawResponse: "{}",
    };
    const res = await axiosClient.post("/admin/payments", payload);
    return adaptPayment(res.data?.data);
  },
  update: async (id: string | number, data: any) => {
    const payload = {
      bookingId: typeof data.bookingId === "string" ? parseInt(data.bookingId, 10) : data.bookingId,
      provider: data.paymentMethod || "VNPAY",
      transactionCode: data.transactionId || id,
      amount: data.amount,
      status: data.status === "COMPLETED" ? "SUCCESS" : (data.status || "SUCCESS"),
      paidAt: data.paymentTime || new Date().toISOString(),
      rawResponse: "{}",
    };
    const res = await axiosClient.put(`/admin/payments/${id}`, payload);
    return adaptPayment(res.data?.data);
  },
  delete: async (id: string | number) => {
    const res = await axiosClient.delete(`/admin/payments/${id}`);
    return res.data?.data;
  },
};
