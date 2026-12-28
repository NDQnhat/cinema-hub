import { axiosClient } from "./axios-client";
import { asRecord, type ApiRecord } from "./types";

const adaptPayment = (rawItem: unknown): ApiRecord | null => {
  if (!rawItem || typeof rawItem !== "object") return null;
  const item = asRecord(rawItem);
  const userObj = asRecord(item.user);
  const idStr = String(item.id ?? item.paymentId ?? item.payment_id ?? "");
  const bookingIdStr = String(item.bookingId ?? item.booking_id ?? "");
  const userFullName = String(item.userFullName ?? item.user_full_name ?? userObj.fullName ?? "");
  const userEmail = String(item.userEmail ?? item.user_email ?? userObj.email ?? "");
  const transactionCode = String(item.transactionCode ?? item.transaction_code ?? item.transactionId ?? item.transaction_id ?? "");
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
  const pad = (n: number) => String(n).padStart(2, "0");
  const fromDate = (d: Date) =>
    `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;

  if (value && typeof value === "string") {
    const trimmed = value.trim();
    if (/(?:Z|[+-]\d{2}:?\d{2})$/i.test(trimmed)) {
      const parsed = new Date(trimmed);
      if (!Number.isNaN(parsed.getTime())) {
        return fromDate(parsed);
      }
    }
    if (trimmed) {
      return trimmed.replace(/Z$/i, "").replace(/\.\d+$/, "");
    }
  }
  return fromDate(new Date());
};

export const PaymentsApis = {
  getAll: async () => {
    const res = await axiosClient.get("/admin/payments");
    const list: unknown[] = Array.isArray(res.data?.data) ? res.data.data : [];
    const sorted = list
      .map(adaptPayment)
      .filter((p): p is ApiRecord => p !== null)
      .sort((a, b) => {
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
  create: async (data: ApiRecord) => {
    const payload = {
      booking_id: typeof data.bookingId === "string" ? parseInt(data.bookingId, 10) : data.bookingId,
      provider: data.paymentMethod || "VNPAY",
      transaction_code: data.transactionId || ("TXN" + Date.now()),
      amount: data.amount,
      status: data.status === "COMPLETED" ? "SUCCESS" : (data.status || "SUCCESS"),
      paid_at: formatLocalDateTime(typeof data.paymentTime === "string" ? data.paymentTime : null),
    };
    const res = await axiosClient.post("/admin/payments", payload);
    return adaptPayment(res.data?.data);
  },
  update: async (id: string | number, data: ApiRecord) => {
    const payload: ApiRecord = {
      booking_id: typeof data.bookingId === "string" ? parseInt(data.bookingId, 10) : data.bookingId,
      provider: data.paymentMethod || "VNPAY",
      transaction_code: data.transactionId || String(id),
      amount: data.amount,
      status: data.status === "COMPLETED" ? "SUCCESS" : (data.status || "SUCCESS"),
      paid_at: formatLocalDateTime(typeof data.paymentTime === "string" ? data.paymentTime : null),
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
