import { axiosClient } from "./axios-client";
import type { ScreenRoomResponseDTO } from "../../../types/response_type/ScreenRoomResponseDto";
import type { ScreenRequestDTO } from "../../../types/request_type/ScreenRequestDto";
import type { RoomType } from "../../../types/enum_type/RoomType";

type RawScreen = Record<string, unknown>;

const toNumber = (value: unknown, fallback = 0): number => {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : fallback;
};

const asRawScreen = (value: unknown): RawScreen => (
  value && typeof value === "object" ? value as RawScreen : {}
);

const asRoomType = (value: unknown): RoomType => (
  typeof value === "string" ? value as RoomType : "TWO_D"
);

const adaptScreen = (value: unknown): ScreenRoomResponseDTO => {
  const item = asRawScreen(value);
  const activeValue = item.isActive ?? item.is_active;

  return {
    id: toNumber(item.id),
    cinemaId: toNumber(item.cinemaId ?? item.cinema_id),
    name: typeof item.name === "string" ? item.name : "",
    roomType: asRoomType(item.roomType ?? item.room_type),
    capacity: toNumber(item.capacity),
    isActive: typeof activeValue === "boolean" ? activeValue : true,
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
  delete: async (id: number | string): Promise<unknown> => {
    const res = await axiosClient.delete(`/admin/screens/${id}`);
    return res.data?.data;
  },
};
