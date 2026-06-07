import { axiosClient } from "./axios-client";
import type { ScreenRoomResponseDTO } from "../../../types/response_type/ScreenRoomResponseDto";
import type { ScreenRequestDTO } from "../../../types/request_type/ScreenRequestDto";

const toNumber = (value: unknown, fallback = 0): number => {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : fallback;
};

const adaptScreen = (item: any): ScreenRoomResponseDTO => ({
  id: toNumber(item?.id),
  cinemaId: toNumber(item?.cinemaId ?? item?.cinema_id),
  name: item?.name ?? "",
  roomType: item?.roomType ?? item?.room_type ?? "TWO_D",
  capacity: toNumber(item?.capacity),
  isActive: item?.isActive ?? item?.is_active ?? true,
});

export const ScreenApis = {
  getAll: async (): Promise<ScreenRoomResponseDTO[]> => {
    const res = await axiosClient.get("/admin/screens");
    return (res.data?.data || []).map(adaptScreen);
  },
  getById: async (id: number | string): Promise<ScreenRoomResponseDTO> => {
    const res = await axiosClient.get(`/admin/screens/${id}`);
    return adaptScreen(res.data?.data);
  },
  create: async (data: ScreenRequestDTO): Promise<ScreenRoomResponseDTO> => {
    const res = await axiosClient.post("/admin/screens", data);
    return adaptScreen(res.data?.data);
  },
  update: async (id: number | string, data: ScreenRequestDTO): Promise<ScreenRoomResponseDTO> => {
    const res = await axiosClient.put(`/admin/screens/${id}`, data);
    return adaptScreen(res.data?.data);
  },
  delete: async (id: number | string): Promise<any> => {
    const res = await axiosClient.delete(`/admin/screens/${id}`);
    return res.data?.data;
  },
};
