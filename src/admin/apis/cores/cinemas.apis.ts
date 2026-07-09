import { axiosClient } from "./axios-client";
import type { CinemaResponseDTO } from "../../../types/response_type/CinemaResponseDto";
import type { CinemaRequestDTO } from "../../../types/request_type/CinemaRequestDto";
import type { SoftDeletePreviewDTO } from "../../../types/response_type/SoftDeletePreviewDto";

const toNumber = (value: unknown, fallback = 0): number => {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : fallback;
};

const adaptCinema = (item: any): CinemaResponseDTO => ({
  id: toNumber(item?.id ?? item?.cinemaId ?? item?.cinema_id ?? item?.theaterId ?? item?.theater_id),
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

const adaptDeletePreview = (item: any): SoftDeletePreviewDTO => ({
  targetType: item?.targetType ?? "",
  targetId: toNumber(item?.targetId ?? item?.target_id ?? item?.id ?? item?.cinemaId ?? item?.theaterId),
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

const buildCinemaPayload = (data: CinemaRequestDTO) => ({
  name: data.name,
  address: data.address,
  city: data.city,
  phone: data.phone,
  parking_info: data.parkingInfo,
  latitude: data.latitude,
  longitude: data.longitude,
  is_active: data.isActive,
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
    const res = await axiosClient.post("/admin/cinemas", buildCinemaPayload(data));
    return adaptCinema(res.data?.data);
  },
  update: async (id: number | string, data: CinemaRequestDTO): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.put(`/admin/cinemas/${id}`, buildCinemaPayload(data));
    return adaptCinema(res.data?.data);
  },
  previewDelete: async (id: number | string): Promise<SoftDeletePreviewDTO> => {
    const res = await axiosClient.get(`/admin/cinemas/${id}/delete-preview`);
    return adaptDeletePreview(res.data?.data);
  },
  delete: async (id: number | string): Promise<any> => {
    const res = await axiosClient.delete(`/admin/cinemas/${id}`);
    return res.data?.data;
  },
};

export const TheaterApis = {
  getAll: async (): Promise<CinemaResponseDTO[]> => {
    const res = await axiosClient.get("/admin/cinemas");
    return (res.data?.data || []).map(adaptCinema);
  },
  getById: async (id: number | string): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.get(`/admin/cinemas/${id}`);
    return adaptCinema(res.data?.data);
  },
  create: async (data: CinemaRequestDTO): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.post("/admin/cinemas", buildCinemaPayload(data));
    return adaptCinema(res.data?.data);
  },
  update: async (id: number | string, data: CinemaRequestDTO): Promise<CinemaResponseDTO> => {
    const res = await axiosClient.put(`/admin/cinemas/${id}`, buildCinemaPayload(data));
    return adaptCinema(res.data?.data);
  },
  previewDelete: async (id: number | string): Promise<SoftDeletePreviewDTO> => {
    const res = await axiosClient.get(`/admin/cinemas/${id}/delete-preview`);
    return adaptDeletePreview(res.data?.data);
  },
  delete: async (id: number | string): Promise<any> => {
    const res = await axiosClient.delete(`/admin/cinemas/${id}`);
    return res.data?.data;
  },
};
