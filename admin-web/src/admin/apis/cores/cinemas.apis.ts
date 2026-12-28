import { axiosClient } from "./axios-client";
import { asRecord } from "./types";
import type { CinemaResponseDTO } from "../../../types/response_type/CinemaResponseDto";
import type { CinemaRequestDTO } from "../../../types/request_type/CinemaRequestDto";
import type { SoftDeletePreviewDTO } from "../../../types/response_type/SoftDeletePreviewDto";

const toNumber = (value: unknown, fallback = 0): number => {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : fallback;
};

const adaptCinema = (rawItem: unknown): CinemaResponseDTO => {
  const item = asRecord(rawItem);
  return {
    id: toNumber(item.id ?? item.cinemaId ?? item.cinema_id ?? item.theaterId ?? item.theater_id),
    name: String(item.name ?? ""),
    address: String(item.address ?? ""),
    city: String(item.city ?? ""),
    phone: String(item.phone ?? ""),
    parkingInfo: String(item.parkingInfo ?? item.parking_info ?? ""),
    latitude: toNumber(item.latitude),
    longitude: toNumber(item.longitude),
    isActive: item.isActive !== false && item.is_active !== false,
    roomCount: toNumber(item.roomCount ?? item.room_count),
  };
};

export const adaptDeletePreview = (rawItem: unknown): SoftDeletePreviewDTO => {
  const item = asRecord(rawItem);
  const rawShowtimes = Array.isArray(item.showtimes) ? item.showtimes : [];
  const rawTickets = Array.isArray(item.tickets) ? item.tickets : [];
  return {
    targetType: String(item.targetType ?? item.target_type ?? ""),
    targetId: toNumber(item.targetId ?? item.target_id ?? item.id ?? item.cinemaId ?? item.cinema_id ?? item.theaterId),
    targetName: String(item.targetName ?? item.target_name ?? ""),
    roomCount: toNumber(item.roomCount ?? item.room_count),
    seatCount: toNumber(item.seatCount ?? item.seat_count),
    showtimes: rawShowtimes.map((rawShowtime) => {
      const showtime = asRecord(rawShowtime);
      return {
        showtimeId: toNumber(showtime.showtimeId ?? showtime.showtime_id),
        roomId: toNumber(showtime.roomId ?? showtime.room_id),
        roomName: String(showtime.roomName ?? showtime.room_name ?? ""),
        movieTitle: String(showtime.movieTitle ?? showtime.movie_title ?? ""),
        startTime: String(showtime.startTime ?? showtime.start_time ?? ""),
        status: String(showtime.status ?? ""),
      };
    }),
    tickets: rawTickets.map((rawTicket) => {
      const ticket = asRecord(rawTicket);
      return {
        ticketId: toNumber(ticket.ticketId ?? ticket.ticket_id),
        ticketCode: String(ticket.ticketCode ?? ticket.ticket_code ?? ""),
        showtimeId: toNumber(ticket.showtimeId ?? ticket.showtime_id),
        roomId: toNumber(ticket.roomId ?? ticket.room_id),
        roomName: String(ticket.roomName ?? ticket.room_name ?? ""),
        movieTitle: String(ticket.movieTitle ?? ticket.movie_title ?? ""),
        startTime: String(ticket.startTime ?? ticket.start_time ?? ""),
        status: String(ticket.status ?? ""),
      };
    }),
  };
};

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
  delete: async (id: number | string): Promise<unknown> => {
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
  delete: async (id: number | string): Promise<unknown> => {
    const res = await axiosClient.delete(`/admin/cinemas/${id}`);
    return res.data?.data;
  },
};
