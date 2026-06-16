import { axiosClient } from "./axios-client";

export const GenresApis = {
  getAlls: async () => {
    const res = await axiosClient.get("/admin/genres");
    return { genres: res.data?.data || [] };
  },
  getById: async (id: number | string) => {
    const res = await axiosClient.get(`/admin/genres/${id}`);
    return res.data?.data;
  },
  create: async (data: { name: string; slug?: string }) => {
    const res = await axiosClient.post("/admin/genres", data);
    return res.data?.data;
  },
  update: async (id: number | string, data: { name: string; slug?: string }) => {
    const res = await axiosClient.put(`/admin/genres/${id}`, data);
    return res.data?.data;
  },
  delete: async (id: number | string) => {
    const res = await axiosClient.delete(`/admin/genres/${id}`);
    return res.data?.data;
  },
};
