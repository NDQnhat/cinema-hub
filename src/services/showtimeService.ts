import axiosClient from '../api/axiosClient';
import { mapShowtime, mapShowtimeList, unwrapApiResponse } from '../api/adapters';
import type { Showtime } from '../types';

const showtimeService = {
  getShowtimeById: async (id: number): Promise<Showtime> => {
    const res = await axiosClient.get(`/showtimes/${id}`);
    return mapShowtime(res.data);
  },
  getShowtimeDates: async (movieId: number): Promise<string[]> => {
    const res = await axiosClient.get('/showtimes/by-movie/dates', { params: { movieId } });
    const data = unwrapApiResponse<unknown[]>(res.data);
    return Array.isArray(data) ? data.map(String) : [];
  },
  getShowtimesByMovie: async (movieId: number, date?: string): Promise<Showtime[]> => {
    const res = await axiosClient.get('/showtimes/by-movie', { params: { movieId, date } });
    return mapShowtimeList(res.data);
  },
  getShowtimesByCinema: async (cinemaId: number, date?: string): Promise<Showtime[]> => {
    const res = await axiosClient.get('/showtimes/by-cinema', { params: { cinemaId, date } });
    return mapShowtimeList(res.data);
  },
};

export default showtimeService;
