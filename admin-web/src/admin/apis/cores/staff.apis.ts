import { axiosClient } from "./axios-client";
import { asRecord, type ApiRecord } from "./types";
import type { TicketPdfBookingData } from "../../../utils/ticketPdf";

const val = (obj: ApiRecord, ...keys: string[]): unknown => {
  for (const k of keys) {
    if (obj[k] !== undefined && obj[k] !== null) return obj[k];
  }
  return undefined;
};

const optStr = (v: unknown): string | undefined =>
  v === undefined || v === null ? undefined : String(v);

const toNum = (v: unknown, fallback = 0): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};

export interface StaffCustomer {
  id: number;
  email: string;
  phone: string;
  fullName: string;
  isActive: boolean;
  role?: string | null;
}

export interface StaffBookingItem extends TicketPdfBookingData {
  id: number;
  bookingCode: string;
  userId: number;
  showtimeId: number;
  subtotalTicket: number;
  subtotalFood: number;
  discountAmount: number;
  finalAmount: number;
  status: string;
  expiresAt?: string;
  createdAt?: string;
}

export interface StaffShowtimeOption {
  id: number;
  movieId: number;
  movieTitle: string;
  cinemaId: number;
  cinemaName: string;
  roomId: number;
  roomName: string;
  startTime: string;
  basePrice: number;
  status: string;
}

export interface StaffSeatItem {
  id: number;
  seatNumber: string;
  row: string;
  column: number;
  seatType: string;
  status: "AVAILABLE" | "HELD" | "BOOKED" | "MAINTENANCE";
  price: number;
}

export interface StaffComboOption {
  id: number;
  name: string;
  description: string;
  price: number;
  category: string;
  stock: number;
  isActive: boolean;
}

export interface StaffTicketScanResult {
  id: number;
  ticketCode: string;
  status: string;
  checkedIn: boolean;
  checkedInAt?: string;
  qrToken?: string;
}

const adaptCustomer = (rawInput: unknown): StaffCustomer => {
  const raw = asRecord(rawInput);
  return {
    id: toNum(raw.id),
    email: String(raw.email || ""),
    phone: String(raw.phone || ""),
    fullName: String(val(raw, "fullName", "full_name") || "Khách hàng"),
    isActive: val(raw, "isActive", "is_active") !== false,
    role: (val(raw, "role") as string | null | undefined) ?? null,
  };
};

const adaptBooking = (rawInput: unknown): StaffBookingItem => {
  const raw = asRecord(rawInput);
  return {
    id: toNum(val(raw, "id", "bookingId", "booking_id")),
    bookingCode: String(val(raw, "bookingCode", "booking_code") || ""),
    userId: toNum(val(raw, "userId", "user_id")),
    showtimeId: toNum(val(raw, "showtimeId", "showtime_id")),
    subtotalTicket: toNum(val(raw, "subtotalTicket", "subtotal_ticket")),
    subtotalFood: toNum(val(raw, "subtotalFood", "subtotal_food")),
    discountAmount: toNum(val(raw, "discountAmount", "discount_amount")),
    finalAmount: toNum(val(raw, "finalAmount", "final_amount")),
    status: String(raw.status || "PENDING").toUpperCase(),
    expiresAt: optStr(val(raw, "expiresAt", "expires_at")),
    createdAt: optStr(val(raw, "createdAt", "created_at")),
    movieTitle: String(val(raw, "movieTitle", "movie_title") || "Phim"),
    seatCodes: String(val(raw, "seatCodes", "seat_codes") || ""),
    totalSeats: toNum(val(raw, "totalSeats", "total_seats")),
    userFullName: String(val(raw, "userFullName", "user_full_name") || ""),
    userEmail: String(val(raw, "userEmail", "user_email") || ""),
    cinemaName: String(val(raw, "cinemaName", "cinema_name") || ""),
    roomName: String(val(raw, "roomName", "room_name") || ""),
    showtimeStartTime: String(val(raw, "showtimeStartTime", "showtime_start_time") || ""),
    combos: Array.isArray(raw.combos)
      ? raw.combos.map((rawCombo) => {
          const c = asRecord(rawCombo);
          return {
            concessionName: String(val(c, "comboName", "combo_name", "concessionName", "concession_name", "name") || "Combo"),
            quantity: toNum(c.quantity, 1),
            unitPrice: toNum(val(c, "price", "unitPrice", "unit_price", "comboPrice", "combo_price")),
          };
        })
      : [],
    tickets: Array.isArray(raw.tickets)
      ? raw.tickets.map((rawTicket) => {
          const t = asRecord(rawTicket);
          return {
            id: toNum(t.id),
            ticketCode: String(val(t, "ticketCode", "ticket_code") || ""),
            qrToken: String(val(t, "qrToken", "qr_token") || ""),
            qrUrl: String(val(t, "qrUrl", "qr_url") || ""),
            status: String(t.status || "VALID"),
            checkedIn: Boolean(val(t, "checkedIn", "checked_in")),
          };
        })
      : [],
  };
};

const adaptShowtimeItem = (rawInput: unknown, fallbackCinemaName = "", fallbackCinemaId = 0): StaffShowtimeOption => {
  const raw = asRecord(rawInput);
  const movie = asRecord(raw.movie);
  return {
    id: toNum(val(raw, "id", "showtimeId", "showtime_id")),
    movieId: toNum(movie.id ?? val(raw, "movieId", "movie_id")),
    movieTitle: String(val(raw, "movieTitle", "movie_title") || movie.title || "Phim"),
    cinemaId: toNum(val(raw, "cinemaId", "cinema_id") ?? fallbackCinemaId),
    cinemaName: String(val(raw, "cinemaName", "cinema_name") || fallbackCinemaName || "Rạp"),
    roomId: toNum(val(raw, "roomId", "room_id", "screenId", "screen_id")),
    roomName: String(val(raw, "roomName", "room_name") || "Phòng"),
    startTime: String(val(raw, "startTime", "start_time") || ""),
    basePrice: toNum(val(raw, "basePrice", "base_price")),
    status: String(raw.status || "SCHEDULED"),
  };
};

export const StaffApis = {
  checkInByCode: async (qrCode: string): Promise<StaffTicketScanResult> => {
    const res = await axiosClient.post("/staff/checkin", null, {
      params: { qrCode: qrCode.trim() },
    });
    const d = asRecord(res.data?.data);
    return {
      id: toNum(d.id),
      ticketCode: String(val(d, "ticketCode", "ticket_code") || ""),
      status: String(d.status || "USED"),
      checkedIn: Boolean(val(d, "checkedIn", "checked_in") ?? true),
      checkedInAt: optStr(val(d, "checkedInAt", "checked_in_at")),
      qrToken: optStr(val(d, "qrToken", "qr_token")),
    };
  },

  checkInByImage: async (file: File): Promise<StaffTicketScanResult> => {
    const formData = new FormData();
    formData.append("qrImage", file);
    const res = await axiosClient.post("/staff/checkin/upload", formData, {
      headers: { "Content-Type": "multipart/form-data" },
    });
    const d = asRecord(res.data?.data);
    return {
      id: toNum(d.id),
      ticketCode: String(val(d, "ticketCode", "ticket_code") || ""),
      status: String(d.status || "USED"),
      checkedIn: Boolean(val(d, "checkedIn", "checked_in") ?? true),
      checkedInAt: optStr(val(d, "checkedInAt", "checked_in_at")),
      qrToken: optStr(val(d, "qrToken", "qr_token")),
    };
  },

  getCinemas: async (): Promise<Array<{ id: number; name: string }>> => {
    const res = await axiosClient.get("/cinemas");
    const list: unknown[] = Array.isArray(res.data?.data) ? res.data.data : [];
    return list.map((rawC) => {
      const c = asRecord(rawC);
      return {
        id: toNum(c.id),
        name: String(c.name || "Rạp"),
      };
    });
  },

  getShowtimesByCinemaAndDate: async (
    cinemaId: number,
    date: string,
    cinemaName = ""
  ): Promise<StaffShowtimeOption[]> => {
    const res = await axiosClient.get("/showtimes/by-cinema", {
      params: { cinemaId, date },
    });
    const data = res.data?.data ?? [];
    if (!Array.isArray(data)) return [];
    const results: StaffShowtimeOption[] = [];
    for (const item of data) {
      const nested = item?.showtimes ?? item?.items ?? item?.schedules;
      if (Array.isArray(nested)) {
        for (const sub of nested) {
          results.push(
            adaptShowtimeItem(
              { ...sub, movieTitle: sub?.movieTitle || item?.movieTitle || item?.title },
              cinemaName,
              cinemaId
            )
          );
        }
      } else {
        results.push(adaptShowtimeItem(item, cinemaName, cinemaId));
      }
    }
    return results;
  },

  getSeatsByShowtime: async (showtimeId: number): Promise<StaffSeatItem[]> => {
    const res = await axiosClient.get(`/seats/showtime/${showtimeId}`);
    const list: unknown[] = Array.isArray(res.data?.data) ? res.data.data : [];
    return list.map((rawS) => {
      const s = asRecord(rawS);
      const row = String(val(s, "seatRow", "seat_row", "row") || "");
      const col = toNum(val(s, "seatNumber", "seat_number", "column"));
      const seatCode = String(val(s, "seatCode", "seat_code") || `${row}${col}`);
      return {
        id: toNum(val(s, "seatId", "seat_id", "id")),
        seatNumber: seatCode,
        row,
        column: col,
        seatType: String(val(s, "seatTypeName", "seat_type_name", "seatType", "seat_type") || "STANDARD").toUpperCase(),
        status: String(s.status || "AVAILABLE").toUpperCase() as StaffSeatItem["status"],
        price: toNum(s.price),
      };
    });
  },

  getCombos: async (): Promise<StaffComboOption[]> => {
    const res = await axiosClient.get("/combos");
    const list: unknown[] = Array.isArray(res.data?.data) ? res.data.data : [];
    return list.map((rawC) => {
      const c = asRecord(rawC);
      return {
        id: toNum(c.id),
        name: String(c.name || ""),
        description: String(c.description || ""),
        price: toNum(c.price),
        category: String(c.category || "COMBO"),
        stock: toNum(c.stock, 0),
        isActive: val(c, "isActive", "is_active") !== false,
      };
    });
  },

  getBookings: async (): Promise<StaffBookingItem[]> => {
    const res = await axiosClient.get("/staff/bookings");
    const list = res.data?.data ?? [];
    return (Array.isArray(list) ? list : []).map(adaptBooking);
  },

  getBookingById: async (id: number): Promise<StaffBookingItem> => {
    const res = await axiosClient.get(`/staff/bookings/${id}`);
    return adaptBooking(res.data?.data);
  },

  createBooking: async (payload: {
    userId?: number | null;
    showtimeId: number;
    seatIds: number[];
  }): Promise<StaffBookingItem> => {
    const res = await axiosClient.post("/staff/bookings", {
      user_id: payload.userId ?? null,
      showtime_id: payload.showtimeId,
      seat_ids: payload.seatIds,
    });
    return adaptBooking(res.data?.data);
  },

  addComboToBooking: async (
    bookingId: number,
    concessionId: number,
    quantity: number
  ): Promise<StaffBookingItem> => {
    const res = await axiosClient.post(`/staff/bookings/${bookingId}/combos`, null, {
      params: { concessionId, quantity },
    });
    return adaptBooking(res.data?.data);
  },

  updateBookingStatus: async (
    bookingId: number,
    status: "CONFIRMED" | "CANCELLED"
  ): Promise<void> => {
    await axiosClient.put(`/staff/bookings/${bookingId}`, { status });
  },

  recordCounterPayment: async (payload: {
    bookingId: number;
    amount: number;
    provider?: "CASH" | "SEPAY";
  }): Promise<void> => {
    await axiosClient.post("/staff/payments", {
      booking_id: payload.bookingId,
      provider: payload.provider || "CASH",
      transaction_code: `POS_${Date.now()}_${payload.bookingId}`,
      amount: payload.amount,
      status: "SUCCESS",
    });
  },

  createSePayQr: async (bookingId: number): Promise<{
    qrUrl: string;
    orderCode: string;
    amount: number;
    transferContent: string;
  }> => {
    const res = await axiosClient.post("/staff/payments/sepay/create", null, {
      params: { bookingId },
    });
    const d = res.data?.data ?? {};
    return {
      qrUrl: String(val(d, "qrUrl", "qr_url") ?? ""),
      orderCode: String(val(d, "orderCode", "order_code") ?? ""),
      amount: toNum(val(d, "amount")),
      transferContent: String(val(d, "transferContent", "transfer_content") ?? ""),
    };
  },

  checkSePayStatus: async (orderCode: string): Promise<string> => {
    const res = await axiosClient.get(`/staff/payments/sepay/check-status/${encodeURIComponent(orderCode)}`);
    return String(res.data?.data ?? "PENDING").toUpperCase();
  },

  searchCustomers: async (q = ""): Promise<StaffCustomer[]> => {
    const res = await axiosClient.get("/staff/users", {
      params: q.trim() ? { q: q.trim() } : {},
    });
    const list = res.data?.data ?? [];
    return (Array.isArray(list) ? list : []).map(adaptCustomer);
  },

  createCustomer: async (payload: {
    fullName: string;
    email: string;
    phone?: string;
  }): Promise<StaffCustomer> => {
    const res = await axiosClient.post("/staff/users", {
      full_name: payload.fullName.trim(),
      email: payload.email.trim(),
      phone: payload.phone?.trim() || null,
    });
    return adaptCustomer(res.data?.data);
  },
};
