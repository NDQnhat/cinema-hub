import axiosClient from '../api/axiosClient';
import { mapCinema, unwrapList } from '../api/adapters';
import type { Cinema } from '../types';

const cinemaService = {
  getCinemas: async (): Promise<Cinema[]> => {
    const res = await axiosClient.get('/cinemas');
    return unwrapList(res.data, mapCinema);
  },
  getCinemaById: async (id: number): Promise<Cinema> => {
    const res = await axiosClient.get(`/cinemas/${id}`);
    return mapCinema(res.data);
  },
  getCinemasByCity: async (city: string): Promise<Cinema[]> => {
    const res = await axiosClient.get(`/cinemas/city/${encodeURIComponent(city)}`);
    return unwrapList(res.data, mapCinema);
  },
  getNearbyCinemas: async (lat: number, lng: number, radius: number = 10): Promise<Cinema[]> => {
    const res = await axiosClient.get('/cinemas/nearby', { params: { lat, lng, radius } });
    return unwrapList(res.data, mapCinema);
  },
};

export default cinemaService;
