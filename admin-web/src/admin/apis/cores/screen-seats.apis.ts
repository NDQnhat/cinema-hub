import { axiosClient } from "./axios-client";
import { asRecord } from "./types";
import type { ScreenSeatResponseDTO } from "../../../types/response_type/ScreenSeatResponseDto";
import type { ScreenSeatRequestDTO } from "../../../types/request_type/ScreenSeatRequestDto";

const toNumber = (value: unknown, fallback = 0): number => {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : fallback;
};

const normalizeSeatType = (value: unknown) => value || "STANDARD";

const adaptSeat = (rawItem: unknown): ScreenSeatResponseDTO => {
  const item = asRecord(rawItem);
  return {
    id: toNumber(item.id),
    roomId: toNumber(item.roomId ?? item.room_id),
    row: String(item.row ?? item.seatRow ?? item.seat_row ?? ""),
    seatNumber: toNumber(item.seatNumber ?? item.seat_number),
    seatType: normalizeSeatType(item.seatType ?? item.seat_type) as ScreenSeatResponseDTO["seatType"],
    isActive: item.isActive !== false && item.is_active !== false,
  };
};

export const ScreenSeatApis = {
  getAll: async (): Promise<ScreenSeatResponseDTO[]> => {
    const res = await axiosClient.get("/admin/screen-seats");
    return (res.data?.data || []).map(adaptSeat);
  },
  getById: async (id: number | string): Promise<ScreenSeatResponseDTO> => {
    const res = await axiosClient.get(`/admin/screen-seats/${id}`);
    return adaptSeat(res.data?.data);
  },
  getByRoomId: async (roomId: number | string): Promise<ScreenSeatResponseDTO[]> => {
    const res = await axiosClient.get(`/admin/screen-seats/room/${roomId}`);
    return (res.data?.data || []).map(adaptSeat);
  },
  create: async (data: ScreenSeatRequestDTO): Promise<ScreenSeatResponseDTO> => {
    const payload = {
      room_id: data.roomId,
      row: data.row,
      seat_number: data.seatNumber,
      seat_type: data.seatType,
      is_active: data.isActive,
    };
    const res = await axiosClient.post("/admin/screen-seats", payload);
    return adaptSeat(res.data?.data);
  },
  update: async (id: number | string, data: ScreenSeatRequestDTO): Promise<ScreenSeatResponseDTO> => {
    const payload = {
      room_id: data.roomId,
      row: data.row,
      seat_number: data.seatNumber,
      seat_type: data.seatType,
      is_active: data.isActive,
    };
    const res = await axiosClient.put(`/admin/screen-seats/${id}`, payload);
    return adaptSeat(res.data?.data);
  },
  delete: async (id: number | string): Promise<unknown> => {
    const res = await axiosClient.delete(`/admin/screen-seats/${id}`);
    return res.data?.data;
  },
};
