import { axiosClient } from "./axios-client";

export type RefundRequestStatus = "PENDING" | "APPROVED" | "REJECTED";

export interface AdminRefundRequest {
  id: number;
  bookingId: number;
  bookingCode: string;
  movieTitle: string;
  showtimeStartTime?: string;
  userId: number;
  userFullName: string;
  userEmail: string;
  paymentId?: number;
  amount: number;
  reason: string;
  status: RefundRequestStatus;
  adminNote?: string;
  reviewedByName?: string;
  reviewedAt?: string;
  createdAt?: string;
}

const val = (item: any, camel: string, snake: string) => item?.[camel] ?? item?.[snake];

const adaptRefund = (raw: any): AdminRefundRequest => ({
  id: Number(raw?.id ?? 0),
  bookingId: Number(val(raw, "bookingId", "booking_id") ?? 0),
  bookingCode: String(val(raw, "bookingCode", "booking_code") ?? ""),
  movieTitle: String(val(raw, "movieTitle", "movie_title") ?? "--"),
  showtimeStartTime: val(raw, "showtimeStartTime", "showtime_start_time"),
  userId: Number(val(raw, "userId", "user_id") ?? 0),
  userFullName: String(val(raw, "userFullName", "user_full_name") ?? "Khách hàng"),
  userEmail: String(val(raw, "userEmail", "user_email") ?? ""),
  paymentId: val(raw, "paymentId", "payment_id") != null ? Number(val(raw, "paymentId", "payment_id")) : undefined,
  amount: Number(raw?.amount ?? 0),
  reason: String(raw?.reason ?? ""),
  status: String(raw?.status ?? "PENDING").toUpperCase() as RefundRequestStatus,
  adminNote: val(raw, "adminNote", "admin_note"),
  reviewedByName: val(raw, "reviewedByName", "reviewed_by_name"),
  reviewedAt: val(raw, "reviewedAt", "reviewed_at"),
  createdAt: val(raw, "createdAt", "created_at"),
});

export const RefundsApis = {
  getAll: async (status?: RefundRequestStatus | "ALL"): Promise<AdminRefundRequest[]> => {
    const res = await axiosClient.get("/admin/refunds", {
      params: status && status !== "ALL" ? { status } : {},
    });
    const list = res.data?.data ?? [];
    return Array.isArray(list) ? list.map(adaptRefund) : [];
  },

  approve: async (id: number, adminNote?: string): Promise<AdminRefundRequest> => {
    const res = await axiosClient.post(`/admin/refunds/${id}/approve`, {
      admin_note: adminNote?.trim() || null,
    });
    return adaptRefund(res.data?.data);
  },

  reject: async (id: number, adminNote?: string): Promise<AdminRefundRequest> => {
    const res = await axiosClient.post(`/admin/refunds/${id}/reject`, {
      admin_note: adminNote?.trim() || null,
    });
    return adaptRefund(res.data?.data);
  },
};
