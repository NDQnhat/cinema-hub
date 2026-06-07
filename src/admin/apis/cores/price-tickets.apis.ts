import { axiosClient } from "./axios-client";
import type { PriceTicketResponseDTO } from "../../../types/response_type/PriceTicketResponseDto";
import type { PriceTicketRequestDTO } from "../../../types/request_type/PriceTicketRequestDto";
import type { SeatTypeResponse } from "../../../types/response_type/SeatTypeResponse";

export const PriceTicketApis = {
  getAll: async (): Promise<PriceTicketResponseDTO[]> => {
    const res = await axiosClient.get("/admin/price-tickets");
    return res.data?.data || [];
  },
  getById: async (id: number | string): Promise<PriceTicketResponseDTO> => {
    const res = await axiosClient.get(`/admin/price-tickets/${id}`);
    return res.data?.data;
  },
  create: async (data: PriceTicketRequestDTO): Promise<PriceTicketResponseDTO> => {
    const res = await axiosClient.post("/admin/price-tickets", data);
    return res.data?.data;
  },
  update: async (id: number | string, data: PriceTicketRequestDTO): Promise<PriceTicketResponseDTO> => {
    const res = await axiosClient.put(`/admin/price-tickets/${id}`, data);
    return res.data?.data;
  },
  delete: async (id: number | string): Promise<any> => {
    const res = await axiosClient.delete(`/admin/price-tickets/${id}`);
    return res.data?.data;
  },
  getSeatTypes: async (): Promise<SeatTypeResponse[]> => {
    const res = await axiosClient.get("/admin/seat-types");
    return res.data?.data || [];
  },
};
