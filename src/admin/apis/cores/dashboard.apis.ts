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
    return (res.data?.data || []).map((item: any) => ({
      date: item.date,
      revenue: Number(item.revenue ?? item.totalRevenue ?? item.amount ?? 0),
    }));
  },
  getTopMovies: async (limit = 5): Promise<DashboardTopMovie[]> => {
    const res = await axiosClient.get("/admin/dashboard/top-movies", {
      params: { limit },
    });
    return (res.data?.data || []).map((item: any) => ({
      movieId: Number(item.movieId ?? item.movie_id ?? item.id ?? 0),
      title: item.title ?? item.name ?? item.movieTitle ?? "Không rõ phim",
      ticketCount: Number(item.ticketCount ?? item.ticket_count ?? item.tickets ?? 0),
      revenue: Number(item.revenue ?? item.totalRevenue ?? 0),
    }));
  },
};
