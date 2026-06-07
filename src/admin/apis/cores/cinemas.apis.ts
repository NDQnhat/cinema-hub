import { axiosClient } from "./axios-client";
import type { CinemaResponseDTO } from "../../../types/response_type/CinemaResponseDto";
import type { CinemaRequestDTO } from "../../../types/request_type/CinemaRequestDto";

export const CinemaApis = {
  getAll: async (): Promise<CinemaResponseDTO[]> => {
    const res = await axiosClient.get("/admin/cinemas");
    return res.data?.data || [];
  },
  getById: async (id: number | string): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.get(`/admin/cinemas/${id}`);
    return res.data?.data;
  },
  getByCity: async (city: string): Promise<CinemaResponseDTO[]> => {
    const res = await axiosClient.get(`/admin/cinemas/city/${city}`);
    return res.data?.data || [];
  },
  create: async (data: CinemaRequestDTO): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.post("/admin/cinemas", data);
    return res.data?.data;
  },
  update: async (id: number | string, data: CinemaRequestDTO): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.put(`/admin/cinemas/${id}`, data);
    return res.data?.data;
  },
  delete: async (id: number | string): Promise<any> => {
    const res = await axiosClient.delete(`/admin/cinemas/${id}`);
    return res.data?.data;
  },
};

export const TheaterApis = {
  getAll: async (): Promise<CinemaResponseDTO[]> => {
    const res = await axiosClient.get("/admin/theaters");
    return res.data?.data || [];
  },
  getById: async (id: number | string): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.get(`/admin/theaters/${id}`);
    return res.data?.data;
  },
  create: async (data: CinemaRequestDTO): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.post("/admin/theaters", data);
    return res.data?.data;
  },
  update: async (id: number | string, data: CinemaRequestDTO): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.put(`/admin/theaters/${id}`, data);
    return res.data?.data;
  },
  delete: async (id: number | string): Promise<any> => {
    const res = await axiosClient.delete(`/admin/theaters/${id}`);
    return res.data?.data;
  },
};
