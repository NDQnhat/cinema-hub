import { axiosClient } from "./axios-client";

const adaptFestival = (item: any) => {
  if (!item) return null;
  return {
    ...item,
    id: String(item.id),
    thumbnail: item.thumbnailUrl || item.thumbnail || "",
    description: item.summary || item.description || "",
    date: item.date || item.createdAt || new Date().toISOString(),
  };
};

export const FestivalApis = {
  getFestivals: async (_page = 1, _limit = 100) => {
    const res = await axiosClient.get("/admin/festivals");
    const list = res.data?.data || [];
    const adapted = list.map(adaptFestival);
    return {
      data: adapted,
      total: adapted.length,
    };
  },
  createFestival: async (data: any) => {
    const payload = {
      title: data.title,
      slug: data.slug || data.title.toLowerCase().replace(/[^a-z0-9]+/g, "-"),
      thumbnailUrl: data.thumbnail || data.thumbnailUrl || "",
      summary: data.description || data.summary || "",
      content: data.content || "",
      category: "EVENT",
      authorId: 1,
      viewCount: 0,
      isPublished: data.isVisible !== false,
    };
    const res = await axiosClient.post("/admin/festivals", payload);
    return adaptFestival(res.data?.data);
  },
  updateFestival: async (id: string | number, data: any) => {
    const payload = {
      title: data.title,
      slug: data.slug || data.title.toLowerCase().replace(/[^a-z0-9]+/g, "-"),
      thumbnailUrl: data.thumbnail || data.thumbnailUrl || "",
      summary: data.description || data.summary || "",
      content: data.content || "",
      category: "EVENT",
      authorId: 1,
      viewCount: data.viewCount || 0,
      isPublished: data.isVisible !== false,
    };
    const res = await axiosClient.put(`/admin/festivals/${id}`, payload);
    return adaptFestival(res.data?.data);
  },
  deleteFestival: async (id: string | number) => {
    const res = await axiosClient.delete(`/admin/festivals/${id}`);
    return res.data?.data;
  },
};
