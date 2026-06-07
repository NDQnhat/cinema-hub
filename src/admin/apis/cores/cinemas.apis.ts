import { axiosClient } from "./axios-client";
import type { CinemaResponseDTO } from "../../../types/response_type/CinemaResponseDto";
import type { CinemaRequestDTO } from "../../../types/request_type/CinemaRequestDto";

const toNumber = (value: unknown, fallback = 0): number => {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : fallback;
};

const adaptCinema = (item: any): CinemaResponseDTO => ({
  id: toNumber(item?.id),
  name: item?.name ?? "",
  address: item?.address ?? "",
  city: item?.city ?? "",
  phone: item?.phone ?? "",
  parkingInfo: item?.parkingInfo ?? item?.parking_info ?? "",
  latitude: toNumber(item?.latitude),
  longitude: toNumber(item?.longitude),
  isActive: item?.isActive ?? item?.is_active ?? true,
  roomCount: toNumber(item?.roomCount ?? item?.room_count),
});

export const CinemaApis = {
  getAll: async (): Promise<CinemaResponseDTO[]> => {
    const res = await axiosClient.get("/admin/cinemas");
    return (res.data?.data || []).map(adaptCinema);
  },
  getById: async (id: number | string): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.get(`/admin/cinemas/${id}`);
    return adaptCinema(res.data?.data);
  },
  getByCity: async (city: string): Promise<CinemaResponseDTO[]> => {
    const res = await axiosClient.get(`/admin/cinemas/city/${city}`);
    return (res.data?.data || []).map(adaptCinema);
  },
  create: async (data: CinemaRequestDTO): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.post("/admin/cinemas", data);
    return adaptCinema(res.data?.data);
  },
  update: async (id: number | string, data: CinemaRequestDTO): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.put(`/admin/cinemas/${id}`, data);
    return adaptCinema(res.data?.data);
  },
  delete: async (id: number | string): Promise<any> => {
    const res = await axiosClient.delete(`/admin/cinemas/${id}`);
    return res.data?.data;
  },
};

export const TheaterApis = {
  getAll: async (): Promise<CinemaResponseDTO[]> => {
    const res = await axiosClient.get("/admin/theaters");
    return (res.data?.data || []).map(adaptCinema);
  },
  getById: async (id: number | string): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.get(`/admin/theaters/${id}`);
    return adaptCinema(res.data?.data);
  },
  create: async (data: CinemaRequestDTO): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.post("/admin/theaters", data);
    return adaptCinema(res.data?.data);
  },
  update: async (id: number | string, data: CinemaRequestDTO): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.put(`/admin/theaters/${id}`, data);
    return adaptCinema(res.data?.data);
  },
  delete: async (id: number | string): Promise<any> => {
    const res = await axiosClient.delete(`/admin/theaters/${id}`);
    return res.data?.data;
  },
};
