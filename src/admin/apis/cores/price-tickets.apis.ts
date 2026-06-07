import { axiosClient } from "./axios-client";
import type { PriceTicketResponseDTO } from "../../../types/response_type/PriceTicketResponseDto";
import type { PriceTicketRequestDTO } from "../../../types/request_type/PriceTicketRequestDto";
import type { SeatTypeResponse } from "../../../types/response_type/SeatTypeResponse";

const DEFAULT_SEAT_TYPES: SeatTypeResponse[] = [
  { id: 1, name: "NORMAL", extraPrice: 0 },
  { id: 2, name: "VIP", extraPrice: 0 },
  { id: 3, name: "SWEETBOX", extraPrice: 0 },
];

export const PriceTicketApis = {
  getAll: async (): Promise<PriceTicketResponseDTO[]> => {
    const res = await axiosClient.get("/admin/price-tickets");
    return (res.data?.data || []).map((item: any) => ({
      id: Number(item.id),
      dayType: item.dayType ?? item.day_type,
      timeSlot: item.timeSlot ?? item.time_slot,
      seatTypeId: Number(item.seatTypeId ?? item.seat_type_id),
      hallType: item.hallType ?? item.hall_type,
      surchargeAmount: Number(item.surchargeAmount ?? item.surcharge_amount ?? 0),
    }));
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
    try {
      const res = await axiosClient.get("/admin/seat-types");
      return res.data?.data || DEFAULT_SEAT_TYPES;
    } catch {
      return DEFAULT_SEAT_TYPES;
    }
  },
};
