import { axiosClient } from "./axios-client";

export interface DashboardRevenuePoint {
  date: string;
  revenue: number;
}

export interface DashboardTopMovie {
  movieId: number;
  title: string;
  ticketCount: number;
  revenue: number;
}

export const DashboardApis = {
  getRevenueLast7Days: async (): Promise<DashboardRevenuePoint[]> => {
    const res = await axiosClient.get("/admin/dashboard/revenue-7days");
    return res.data?.data || [];
  },
  getTopMovies: async (limit = 5): Promise<DashboardTopMovie[]> => {
    const res = await axiosClient.get("/admin/dashboard/top-movies", {
      params: { limit },
    });
    return res.data?.data || [];
  },
};
