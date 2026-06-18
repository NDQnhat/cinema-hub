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

const asRoomType = (value: unknown): RoomType => (
  typeof value === "string" ? value as RoomType : "TWO_D"
);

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

const adaptDeletePreview = (item: any): SoftDeletePreviewDTO => ({
  targetType: item?.targetType ?? "",
  targetId: toNumber(item?.targetId ?? item?.target_id ?? item?.id ?? item?.roomId ?? item?.screenId),
  targetName: item?.targetName ?? "",
  roomCount: toNumber(item?.roomCount),
  seatCount: toNumber(item?.seatCount),
  showtimes: (item?.showtimes || []).map((showtime: any) => ({
    showtimeId: toNumber(showtime?.showtimeId),
    roomId: toNumber(showtime?.roomId),
    roomName: showtime?.roomName ?? "",
    movieTitle: showtime?.movieTitle ?? "",
    startTime: showtime?.startTime ?? "",
    status: showtime?.status ?? "",
  })),
  tickets: (item?.tickets || []).map((ticket: any) => ({
    ticketId: toNumber(ticket?.ticketId),
    ticketCode: ticket?.ticketCode ?? "",
    showtimeId: toNumber(ticket?.showtimeId),
    roomId: toNumber(ticket?.roomId),
    roomName: ticket?.roomName ?? "",
    movieTitle: ticket?.movieTitle ?? "",
    startTime: ticket?.startTime ?? "",
    status: ticket?.status ?? "",
  })),
});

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
