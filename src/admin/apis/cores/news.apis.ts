import { axiosClient } from "./axios-client";

const adaptNews = (item: any) => {
  if (!item) return null;
  return {
    ...item,
    id: String(item.id),
    image: item.thumbnailUrl || item.image || "",
    description: item.summary || "",
  };
};

export const NewsApis = {
  getAllNews: async () => {
    const res = await axiosClient.get("/admin/news");
    const list = res.data?.data || [];
    return list.map(adaptNews);
  },
  createNews: async (data: any) => {
    const payload = {
      title: data.title,
      slug: data.slug || data.title.toLowerCase().replace(/[^a-z0-9]+/g, "-"),
      thumbnailUrl: data.image || data.thumbnailUrl || "",
      summary: data.description || data.title,
      content: data.content || "",
      category: "NEWS",
      authorId: 1,
      viewCount: 0,
      isPublished: true,
    };
    const res = await axiosClient.post("/admin/news", payload);
    return adaptNews(res.data?.data);
  },
  updateNews: async (id: string | number, data: any) => {
    const payload = {
      title: data.title,
      slug: data.slug || data.title.toLowerCase().replace(/[^a-z0-9]+/g, "-"),
      thumbnailUrl: data.image || data.thumbnailUrl || "",
      summary: data.description || data.title,
      content: data.content || "",
      category: "NEWS",
      authorId: 1,
      viewCount: data.viewCount || 0,
      isPublished: true,
    };
    const res = await axiosClient.put(`/admin/news/${id}`, payload);
    return adaptNews(res.data?.data);
  },
  deleteNews: async (id: string | number) => {
    const res = await axiosClient.delete(`/admin/news/${id}`);
    return res.data?.data;
  },
};
