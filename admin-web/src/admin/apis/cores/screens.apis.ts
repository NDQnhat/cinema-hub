import { axiosClient } from "./axios-client";
import type { ScreenRoomResponseDTO } from "../../../types/response_type/ScreenRoomResponseDto";
import type { ScreenRequestDTO } from "../../../types/request_type/ScreenRequestDto";
import type { RoomType } from "../../../types/enum_type/RoomType";
import type { SoftDeletePreviewDTO } from "../../../types/response_type/SoftDeletePreviewDto";

type RawScreen = Record<string, unknown>;

const toNumber = (value: unknown, fallback = 0): number => {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : fallback;
};

const asRawScreen = (value: unknown): RawScreen => (
  value && typeof value === "object" ? value as RawScreen : {}
);

const asRoomType = (value: unknown): RoomType => {
  if (typeof value !== "string") return "TWO_D";
  const normalized = value.trim().toUpperCase();
  if (normalized === "2D" || normalized === "TWO_D") return "TWO_D";
  if (normalized === "3D" || normalized === "THREE_D") return "THREE_D";
  if (normalized === "4DX" || normalized === "FOUR_DX") return "FOUR_DX";
  if (normalized === "GOLDCLASS" || normalized === "GOLD_CLASS") return "GOLD_CLASS";
  if (normalized === "IMAX") return "IMAX";
  return normalized as RoomType;
};

const adaptScreen = (value: unknown): ScreenRoomResponseDTO => {
  const item = asRawScreen(value);
  const activeValue = item.isActive ?? item.is_active;

  return {
    id: toNumber(item.id ?? item.roomId ?? item.room_id ?? item.screenId ?? item.screen_id),
    cinemaId: toNumber(item.cinemaId ?? item.cinema_id),
    name: typeof item.name === "string" ? item.name : "",
    roomType: asRoomType(item.roomType ?? item.room_type),
    capacity: toNumber(item.capacity),
    isActive: typeof activeValue === "boolean" ? activeValue : true,
  };
};

export const adaptDeletePreview = (rawItem: unknown): SoftDeletePreviewDTO => {
  const item = asRawScreen(rawItem);
  const rawShowtimes = Array.isArray(item.showtimes) ? item.showtimes : [];
  const rawTickets = Array.isArray(item.tickets) ? item.tickets : [];
  return {
    targetType: String(item.targetType ?? item.target_type ?? ""),
    targetId: toNumber(item.targetId ?? item.target_id ?? item.id ?? item.roomId ?? item.room_id ?? item.screenId),
    targetName: String(item.targetName ?? item.target_name ?? ""),
    roomCount: toNumber(item.roomCount ?? item.room_count),
    seatCount: toNumber(item.seatCount ?? item.seat_count),
    showtimes: rawShowtimes.map((rawShowtime) => {
      const showtime = asRawScreen(rawShowtime);
      return {
        showtimeId: toNumber(showtime.showtimeId ?? showtime.showtime_id),
        roomId: toNumber(showtime.roomId ?? showtime.room_id),
        roomName: String(showtime.roomName ?? showtime.room_name ?? ""),
        movieTitle: String(showtime.movieTitle ?? showtime.movie_title ?? ""),
        startTime: String(showtime.startTime ?? showtime.start_time ?? ""),
        status: String(showtime.status ?? ""),
      };
    }),
    tickets: rawTickets.map((rawTicket) => {
      const ticket = asRawScreen(rawTicket);
      return {
        ticketId: toNumber(ticket.ticketId ?? ticket.ticket_id),
        ticketCode: String(ticket.ticketCode ?? ticket.ticket_code ?? ""),
        showtimeId: toNumber(ticket.showtimeId ?? ticket.showtime_id),
        roomId: toNumber(ticket.roomId ?? ticket.room_id),
        roomName: String(ticket.roomName ?? ticket.room_name ?? ""),
        movieTitle: String(ticket.movieTitle ?? ticket.movie_title ?? ""),
        startTime: String(ticket.startTime ?? ticket.start_time ?? ""),
        status: String(ticket.status ?? ""),
      };
    }),
  };
};

export const ScreenApis = {
  getAll: async (): Promise<ScreenRoomResponseDTO[]> => {
    const res = await axiosClient.get("/admin/screens");
    return ((res.data?.data || []) as unknown[]).map(adaptScreen);
  },
  getById: async (id: number | string): Promise<ScreenRoomResponseDTO> => {
    const res = await axiosClient.get(`/admin/screens/${id}`);
    return adaptScreen(res.data?.data);
  },
  create: async (data: ScreenRequestDTO): Promise<ScreenRoomResponseDTO> => {
    const payload = {
      cinema_id: data.cinemaId,
      name: data.name,
      room_type: data.roomType,
      capacity: data.capacity,
      is_active: data.isActive,
    };
    const res = await axiosClient.post("/admin/screens", payload);
    return adaptScreen(res.data?.data);
  },
  update: async (id: number | string, data: ScreenRequestDTO): Promise<ScreenRoomResponseDTO> => {
    const payload = {
      cinema_id: data.cinemaId,
      name: data.name,
      room_type: data.roomType,
      capacity: data.capacity,
      is_active: data.isActive,
    };
    const res = await axiosClient.put(`/admin/screens/${id}`, payload);
    return adaptScreen(res.data?.data);
  },
  previewDelete: async (id: number | string): Promise<SoftDeletePreviewDTO> => {
    const res = await axiosClient.get(`/admin/screens/${id}/delete-preview`);
    return adaptDeletePreview(res.data?.data);
  },
  delete: async (id: number | string): Promise<unknown> => {
    const res = await axiosClient.delete(`/admin/screens/${id}`);
    return res.data?.data;
  },
};
