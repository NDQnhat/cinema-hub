import { axiosClient } from "./axios-client";
import { asRecord, type ApiRecord } from "./types";

export type RefundRequestStatus = "PENDING" | "APPROVED" | "REJECTED";

export type RejectionReasonCode =
  | "INVALID_BANK_ACCOUNT"
  | "WRONG_BANK_NAME"
  | "EXPIRED_WINDOW"
  | "POLICY_VIOLATION"
  | "OTHER";

export const REJECTION_REASON_OPTIONS: Array<{ value: RejectionReasonCode; label: string }> = [
  { value: "INVALID_BANK_ACCOUNT", label: "Thông tin số tài khoản ngân hàng không đúng" },
  { value: "WRONG_BANK_NAME", label: "Tên chủ tài khoản không khớp ngân hàng" },
  { value: "EXPIRED_WINDOW", label: "Quá thời hạn yêu cầu hoàn tiền (trước 12 giờ)" },
  { value: "POLICY_VIOLATION", label: "Không đáp ứng chính sách hoàn tiền của rạp" },
  { value: "OTHER", label: "Lý do khác" },
];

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
  bankBin?: string;
  bankName?: string;
  bankShortName?: string;
  bankLogoUrl?: string;
  bankAccountNo?: string;
  bankAccountName?: string;
  hasProof?: boolean;
  proofUploadedAt?: string;
  rejectionReasonCode?: string;
}

export interface RefundProofSignedLink {
  url: string;
  expiresAt: string;
  expiresInSeconds: number;
}

const val = (item: ApiRecord, camel: string, snake: string) => item[camel] ?? item[snake];

const optStr = (v: unknown): string | undefined =>
  v === undefined || v === null ? undefined : String(v);

const adaptRefund = (rawInput: unknown): AdminRefundRequest => {
  const raw = asRecord(rawInput);
  return {
    id: Number(raw.id ?? 0),
    bookingId: Number(val(raw, "bookingId", "booking_id") ?? 0),
    bookingCode: String(val(raw, "bookingCode", "booking_code") ?? ""),
    movieTitle: String(val(raw, "movieTitle", "movie_title") ?? "--"),
    showtimeStartTime: optStr(val(raw, "showtimeStartTime", "showtime_start_time")),
    userId: Number(val(raw, "userId", "user_id") ?? 0),
    userFullName: String(val(raw, "userFullName", "user_full_name") ?? "Khách hàng"),
    userEmail: String(val(raw, "userEmail", "user_email") ?? ""),
    paymentId: val(raw, "paymentId", "payment_id") != null ? Number(val(raw, "paymentId", "payment_id")) : undefined,
    amount: Number(raw.amount ?? 0),
    reason: String(raw.reason ?? ""),
    status: String(raw.status ?? "PENDING").toUpperCase() as RefundRequestStatus,
    adminNote: optStr(val(raw, "adminNote", "admin_note")),
    reviewedByName: optStr(val(raw, "reviewedByName", "reviewed_by_name")),
    reviewedAt: optStr(val(raw, "reviewedAt", "reviewed_at")),
    createdAt: optStr(val(raw, "createdAt", "created_at")),
    bankBin: optStr(val(raw, "bankBin", "bank_bin")),
    bankName: optStr(val(raw, "bankName", "bank_name")),
    bankShortName: optStr(val(raw, "bankShortName", "bank_short_name")),
    bankLogoUrl: optStr(val(raw, "bankLogoUrl", "bank_logo_url")),
    bankAccountNo: optStr(val(raw, "bankAccountNo", "bank_account_no")),
    bankAccountName: optStr(val(raw, "bankAccountName", "bank_account_name")),
    hasProof: Boolean(val(raw, "hasProof", "has_proof")),
    proofUploadedAt: optStr(val(raw, "proofUploadedAt", "proof_uploaded_at")),
    rejectionReasonCode: optStr(val(raw, "rejectionReasonCode", "rejection_reason_code")),
  };
};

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

  reject: async (
    id: number,
    adminNote?: string,
    rejectionReasonCode?: RejectionReasonCode
  ): Promise<AdminRefundRequest> => {
    const res = await axiosClient.post(`/admin/refunds/${id}/reject`, {
      admin_note: adminNote?.trim() || null,
      rejection_reason_code: rejectionReasonCode || null,
    });
    return adaptRefund(res.data?.data);
  },

  uploadProof: async (id: number, file: File): Promise<AdminRefundRequest> => {
    const form = new FormData();
    form.append("file", file);
    const res = await axiosClient.post(`/admin/refunds/${id}/proof`, form, {
      headers: { "Content-Type": "multipart/form-data" },
    });
    return adaptRefund(res.data?.data);
  },

  getProofUrl: async (id: number): Promise<RefundProofSignedLink> => {
    const res = await axiosClient.get(`/refunds/${id}/proof-url`);
    const d = res.data?.data ?? {};
    return {
      url: String(d.url ?? ""),
      expiresAt: String(val(d, "expiresAt", "expires_at") ?? ""),
      expiresInSeconds: Number(val(d, "expiresInSeconds", "expires_in_seconds") ?? 600),
    };
  },
};
