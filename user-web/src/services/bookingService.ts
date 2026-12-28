import axiosClient from '../api/axiosClient';
import { mapBooking, unwrapApiResponse, unwrapList, valueOf } from '../api/adapters';
import type { Booking, BookingRequest } from '../types';

export type RefundRequestStatus = 'PENDING' | 'APPROVED' | 'REJECTED';

export const REJECTION_REASON_LABELS: Record<string, string> = {
  INVALID_BANK_ACCOUNT: 'Thông tin số tài khoản ngân hàng không đúng',
  WRONG_BANK_NAME: 'Tên chủ tài khoản không khớp ngân hàng',
  EXPIRED_WINDOW: 'Quá thời hạn yêu cầu hoàn tiền (trước 12 giờ)',
  POLICY_VIOLATION: 'Không đáp ứng chính sách hoàn tiền của rạp',
  OTHER: 'Lý do khác',
};

export interface BankOption {
  bin: string;
  code: string;
  name: string;
  shortName: string;
  logo: string;
}

export interface RefundSubmitPayload {
  reason: string;
  bankBin?: string;
  bankName?: string;
  bankShortName?: string;
  bankLogoUrl?: string;
  bankAccountNo?: string;
  bankAccountName?: string;
}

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
  bankBin?: string;
  bankName?: string;
  bankShortName?: string;
  bankLogoUrl?: string;
  bankAccountNo?: string;
  bankAccountName?: string;
  hasProof: boolean;
  proofUploadedAt?: string;
  rejectionReasonCode?: string;
  updatedAt?: string;
}

export interface RefundProofSignedLink {
  url: string;
  expiresAt: string;
  expiresInSeconds: number;
}

const optStr = (v: unknown): string | undefined =>
  v !== undefined && v !== null && String(v).trim() !== '' ? String(v) : undefined;

const safeHttpsUrl = (v: unknown): string | undefined => {
  const s = optStr(v);
  if (!s) return undefined;
  return s.toLowerCase().startsWith('https://') ? s : undefined;
};

const asRecord = (raw: unknown): Record<string, unknown> =>
  raw && typeof raw === 'object' ? (raw as Record<string, unknown>) : {};

const mapBank = (rawInput: unknown): BankOption => {
  const raw = asRecord(rawInput);
  return {
    bin: String(valueOf(raw, 'bin') ?? ''),
    code: String(valueOf(raw, 'code') ?? ''),
    name: String(valueOf(raw, 'name') ?? ''),
    shortName: String(valueOf(raw, 'shortName', 'short_name') ?? ''),
    logo: safeHttpsUrl(valueOf(raw, 'logo')) ?? '',
  };
};

const mapRefundRequest = (rawInput: unknown): RefundRequestItem | null => {
  if (!rawInput || typeof rawInput !== 'object') return null;
  const raw = rawInput as Record<string, unknown>;
  const id = Number(valueOf(raw, 'id') ?? 0);
  const rawStatus = valueOf(raw, 'status');
  if (!id || !rawStatus) return null;
  return {
    id,
    bookingId: Number(valueOf(raw, 'bookingId', 'booking_id') ?? 0),
    bookingCode: String(valueOf(raw, 'bookingCode', 'booking_code') ?? ''),
    movieTitle: optStr(valueOf(raw, 'movieTitle', 'movie_title')),
    amount: Number(valueOf(raw, 'amount') ?? 0),
    reason: String(valueOf(raw, 'reason') ?? ''),
    status: String(rawStatus).toUpperCase() as RefundRequestStatus,
    adminNote: optStr(valueOf(raw, 'adminNote', 'admin_note')),
    reviewedByName: optStr(valueOf(raw, 'reviewedByName', 'reviewed_by_name')),
    reviewedAt: optStr(valueOf(raw, 'reviewedAt', 'reviewed_at')),
    createdAt: optStr(valueOf(raw, 'createdAt', 'created_at')),
    bankBin: optStr(valueOf(raw, 'bankBin', 'bank_bin')),
    bankName: optStr(valueOf(raw, 'bankName', 'bank_name')),
    bankShortName: optStr(valueOf(raw, 'bankShortName', 'bank_short_name')),
    bankLogoUrl: safeHttpsUrl(valueOf(raw, 'bankLogoUrl', 'bank_logo_url')),
    bankAccountNo: optStr(valueOf(raw, 'bankAccountNo', 'bank_account_no')),
    bankAccountName: optStr(valueOf(raw, 'bankAccountName', 'bank_account_name')),
    hasProof: Boolean(valueOf(raw, 'hasProof', 'has_proof')),
    proofUploadedAt: optStr(valueOf(raw, 'proofUploadedAt', 'proof_uploaded_at')),
    rejectionReasonCode: optStr(valueOf(raw, 'rejectionReasonCode', 'rejection_reason_code')),
    updatedAt: optStr(valueOf(raw, 'updatedAt', 'updated_at')),
  };
};

const toRefundBody = (input: string | RefundSubmitPayload) => {
  if (typeof input === 'string') {
    return { reason: input.trim() };
  }
  return {
    reason: input.reason.trim(),
    bank_bin: input.bankBin?.trim() || undefined,
    bank_name: input.bankName?.trim() || undefined,
    bank_short_name: input.bankShortName?.trim() || undefined,
    bank_logo_url: input.bankLogoUrl?.trim() || undefined,
    bank_account_no: input.bankAccountNo?.trim() || undefined,
    bank_account_name: input.bankAccountName?.trim().toUpperCase() || undefined,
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
    const res = await axiosClient.get('/bookings/my', { params: { status } });
    return unwrapList(res.data, mapBooking);
  },
  getBookingById: async (id: number): Promise<Booking> => {
    const res = await axiosClient.get(`/bookings/${id}`);
    return mapBooking(res.data);
  },
  cancelBooking: async (id: number): Promise<void> => {
    await axiosClient.put(`/bookings/${id}/cancel`);
  },
  getBanks: async (): Promise<BankOption[]> => {
    const res = await axiosClient.get('/banks');
    return unwrapList(res.data, mapBank).filter((b) => Boolean(b.bin));
  },
  submitRefundRequest: async (
    bookingId: number,
    input: string | RefundSubmitPayload
  ): Promise<RefundRequestItem | null> => {
    const res = await axiosClient.post(`/bookings/${bookingId}/refund-request`, toRefundBody(input));
    return mapRefundRequest(unwrapApiResponse(res.data));
  },
  resubmitRefundRequest: async (
    bookingId: number,
    input: RefundSubmitPayload
  ): Promise<RefundRequestItem | null> => {
    const res = await axiosClient.put(`/bookings/${bookingId}/refund-request`, toRefundBody(input));
    return mapRefundRequest(unwrapApiResponse(res.data));
  },
  getRefundRequest: async (bookingId: number): Promise<RefundRequestItem | null> => {
    const res = await axiosClient.get(`/bookings/${bookingId}/refund-request`);
    const payload = res.data;
    if (payload && typeof payload === 'object' && 'success' in payload && payload.data == null) {
      return null;
    }
    return mapRefundRequest(unwrapApiResponse(payload));
  },
  getRefundProofUrl: async (refundId: number): Promise<RefundProofSignedLink> => {
    const res = await axiosClient.get(`/refunds/${refundId}/proof-url`);
    const unwrapped = unwrapApiResponse(res.data);
    const raw = unwrapped && typeof unwrapped === 'object' ? (unwrapped as Record<string, unknown>) : {};
    return {
      url: safeHttpsUrl(valueOf(raw, 'url')) ?? '',
      expiresAt: String(valueOf(raw, 'expiresAt', 'expires_at') ?? ''),
      expiresInSeconds: Number(valueOf(raw, 'expiresInSeconds', 'expires_in_seconds') ?? 600),
    };
  },
  expireBooking: async (id: number): Promise<void> => {
    await axiosClient.put(`/bookings/${id}/expire`);
  },
  confirmBooking: async (id: number): Promise<void> => {
    await axiosClient.put(`/bookings/${id}/confirm`);
  },
};

export default bookingService;
