import { axiosClient } from "./axios-client";

const adaptPayment = (item: any) => {
  if (!item) return null;
  const idStr = String(item.id ?? item.paymentId ?? item.payment_id ?? "");
  const bookingIdStr = String(item.bookingId ?? item.booking_id ?? "");
  const userFullName = item.userFullName ?? item.user_full_name ?? item.user?.fullName ?? "";
  const userEmail = item.userEmail ?? item.user_email ?? item.user?.email ?? "";
  const transactionCode = item.transactionCode ?? item.transaction_code ?? item.transactionId ?? item.transaction_id ?? "";
  const paidAt = item.paidAt ?? item.paid_at ?? item.paymentTime ?? item.payment_time ?? null;
  const createdAt = item.createdAt ?? item.created_at ?? null;

  return {
    ...item,
    id: idStr,
    bookingId: bookingIdStr,
    bookingCode: item.bookingCode || item.booking_code || bookingIdStr,
    userFullName,
    userEmail,
    amount: Number(item.amount || 0),
    paymentMethod: item.provider || item.paymentMethod || item.payment_method || "UNKNOWN",
    status: item.status,
    transactionId: transactionCode || idStr,
    paymentTime: paidAt || createdAt,
    createdAt,
    user: item.user || {
      id: String(item.userId ?? item.user_id ?? ""),
      firstName: userFullName,
      lastName: "",
      email: userEmail,
    },
  };
};
const formatLocalDateTime = (value?: string | null): string => {
  if (value && typeof value === "string") {
    return value.replace(/Z$/, "").replace(/\.\d+$/, "");
  }
  const now = new Date();
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}T${pad(now.getHours())}:${pad(now.getMinutes())}:${pad(now.getSeconds())}`;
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
      booking_id: typeof data.bookingId === "string" ? parseInt(data.bookingId, 10) : data.bookingId,
      provider: data.paymentMethod || "VNPAY",
      transaction_code: data.transactionId || ("TXN" + Date.now()),
      amount: data.amount,
      status: data.status === "COMPLETED" ? "SUCCESS" : (data.status || "SUCCESS"),
      paid_at: formatLocalDateTime(data.paymentTime),
    };
    const res = await axiosClient.post("/admin/payments", payload);
    return adaptPayment(res.data?.data);
  },
  update: async (id: string | number, data: any) => {
    const payload: Record<string, any> = {
      booking_id: typeof data.bookingId === "string" ? parseInt(data.bookingId, 10) : data.bookingId,
      provider: data.paymentMethod || "VNPAY",
      transaction_code: data.transactionId || String(id),
      amount: data.amount,
      status: data.status === "COMPLETED" ? "SUCCESS" : (data.status || "SUCCESS"),
      paid_at: formatLocalDateTime(data.paymentTime),
    };
    const res = await axiosClient.put(`/admin/payments/${id}`, payload);
    return adaptPayment(res.data?.data);
  },
  delete: async (id: string | number) => {
    const res = await axiosClient.delete(`/admin/payments/${id}`);
    return res.data?.data;
  },
  refund: async (id: string | number, adminNote?: string) => {
    const res = await axiosClient.post(`/admin/payments/${id}/refund`, {
      admin_note: adminNote?.trim() || "Hoàn tiền bởi Quản trị viên",
    });
    return adaptPayment(res.data?.data);
  },
};
