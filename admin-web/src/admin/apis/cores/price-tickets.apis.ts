import { axiosClient } from "./axios-client";
import type { PriceTicketResponseDTO } from "../../../types/response_type/PriceTicketResponseDto";
import type { PriceTicketRequestDTO } from "../../../types/request_type/PriceTicketRequestDto";
import type { SeatTypeResponse } from "../../../types/response_type/SeatTypeResponse";

const adaptPriceConfig = (item: any): PriceTicketResponseDTO => ({
  id: Number(item.id),
  dayType: item.dayType ?? item.day_type,
  timeSlot: item.timeSlot ?? item.time_slot,
  seatTypeId: Number(item.seatTypeId ?? item.seat_type_id),
  hallType: item.hallType ?? item.hall_type,
  surchargeAmount: Number(item.surchargeAmount ?? item.surcharge_amount ?? 0),
});

const adaptSeatType = (item: any): SeatTypeResponse => ({
  id: Number(item.id),
  name: item.name ?? "",
  extraPrice: Number(item.extraPrice ?? item.extra_price ?? 0),
});

export const PriceTicketApis = {
  getAll: async (): Promise<PriceTicketResponseDTO[]> => {
    const res = await axiosClient.get("/admin/price-tickets");
    return (res.data?.data || []).map(adaptPriceConfig);
  },
  getById: async (id: number | string): Promise<PriceTicketResponseDTO> => {
    const res = await axiosClient.get(`/admin/price-tickets/${id}`);
    return adaptPriceConfig(res.data?.data);
  },
  create: async (data: PriceTicketRequestDTO): Promise<PriceTicketResponseDTO> => {
    const payload = {
      day_type: data.dayType,
      time_slot: data.timeSlot,
      seat_type_id: data.seatTypeId,
      hall_type: data.hallType,
      surcharge_amount: data.surchargeAmount,
    };
    const res = await axiosClient.post("/admin/price-tickets", payload);
    return adaptPriceConfig(res.data?.data);
  },
  update: async (id: number | string, data: PriceTicketRequestDTO): Promise<PriceTicketResponseDTO> => {
    const payload = {
      day_type: data.dayType,
      time_slot: data.timeSlot,
      seat_type_id: data.seatTypeId,
      hall_type: data.hallType,
      surcharge_amount: data.surchargeAmount,
    };
    const res = await axiosClient.put(`/admin/price-tickets/${id}`, payload);
    return adaptPriceConfig(res.data?.data);
  },
  delete: async (id: number | string): Promise<any> => {
    const res = await axiosClient.delete(`/admin/price-tickets/${id}`);
    return res.data?.data;
  },
  getSeatTypes: async (): Promise<SeatTypeResponse[]> => {
    const res = await axiosClient.get("/admin/seat-types");
    return (res.data?.data || []).map(adaptSeatType);
  },
};
