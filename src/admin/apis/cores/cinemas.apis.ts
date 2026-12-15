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

export const adaptDeletePreview = (item: any): SoftDeletePreviewDTO => ({
  targetType: item?.targetType ?? item?.target_type ?? "",
  targetId: toNumber(item?.targetId ?? item?.target_id ?? item?.id ?? item?.cinemaId ?? item?.cinema_id ?? item?.theaterId),
  targetName: item?.targetName ?? item?.target_name ?? "",
  roomCount: toNumber(item?.roomCount ?? item?.room_count),
  seatCount: toNumber(item?.seatCount ?? item?.seat_count),
  showtimes: (item?.showtimes || []).map((showtime: any) => ({
    showtimeId: toNumber(showtime?.showtimeId ?? showtime?.showtime_id),
    roomId: toNumber(showtime?.roomId ?? showtime?.room_id),
    roomName: showtime?.roomName ?? showtime?.room_name ?? "",
    movieTitle: showtime?.movieTitle ?? showtime?.movie_title ?? "",
    startTime: showtime?.startTime ?? showtime?.start_time ?? "",
    status: showtime?.status ?? "",
  })),
  tickets: (item?.tickets || []).map((ticket: any) => ({
    ticketId: toNumber(ticket?.ticketId ?? ticket?.ticket_id),
    ticketCode: ticket?.ticketCode ?? ticket?.ticket_code ?? "",
    showtimeId: toNumber(ticket?.showtimeId ?? ticket?.showtime_id),
    roomId: toNumber(ticket?.roomId ?? ticket?.room_id),
    roomName: ticket?.roomName ?? ticket?.room_name ?? "",
    movieTitle: ticket?.movieTitle ?? ticket?.movie_title ?? "",
    startTime: ticket?.startTime ?? ticket?.start_time ?? "",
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
