import { axiosClient } from "./axios-client";
import type { ScreenSeatResponseDTO } from "../../../types/response_type/ScreenSeatResponseDto";
import type { ScreenSeatRequestDTO } from "../../../types/request_type/ScreenSeatRequestDto";

export const ScreenSeatApis = {
  getAll: async (): Promise<ScreenSeatResponseDTO[]> => {
    const res = await axiosClient.get("/admin/screen-seats");
    return res.data?.data || [];
  },
  getById: async (id: number | string): Promise<ScreenSeatResponseDTO> => {
    const res = await axiosClient.get(`/admin/screen-seats/${id}`);
    return res.data?.data;
  },
  getByRoomId: async (roomId: number | string): Promise<ScreenSeatResponseDTO[]> => {
    const res = await axiosClient.get(`/admin/screen-seats/room/${roomId}`);
    return res.data?.data || [];
  },
  create: async (data: ScreenSeatRequestDTO): Promise<ScreenSeatResponseDTO> => {
    const res = await axiosClient.post("/admin/screen-seats", data);
    return res.data?.data;
  },
  update: async (id: number | string, data: ScreenSeatRequestDTO): Promise<ScreenSeatResponseDTO> => {
    const res = await axiosClient.put(`/admin/screen-seats/${id}`, data);
    return res.data?.data;
  },
  delete: async (id: number | string): Promise<any> => {
    const res = await axiosClient.delete(`/admin/screen-seats/${id}`);
    return res.data?.data;
  },
};
