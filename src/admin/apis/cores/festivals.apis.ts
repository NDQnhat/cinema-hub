import { axiosClient } from "./axios-client";

const adaptFestival = (item: any) => {
  if (!item) return null;
  const thumbnail = item.thumbnail_url || item.thumbnailUrl || item.thumbnail || "";
  const createdAt = item.created_at || item.createdAt || "";
  const updatedAt = item.updated_at || item.updatedAt || "";
  const isPublished = item.is_published ?? item.isPublished;
  return {
    ...item,
    id: String(item.id),
    thumbnail,
    thumbnailUrl: thumbnail,
    description: item.summary || item.description || "",
    viewCount: item.view_count ?? item.viewCount ?? 0,
    isVisible: typeof isPublished === "boolean" ? isPublished : true,
    createdAt,
    updatedAt,
    date: item.date || createdAt || new Date().toISOString(),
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
    const slugSource = data.slug || String(data.title || "").toLowerCase().replace(/[^a-z0-9]+/g, "-");
    const payload = {
      title: data.title,
      slug: slugSource,
      thumbnail_url: data.thumbnail || data.thumbnailUrl || "",
      summary: data.description || data.summary || "",
      content: data.content || "",
      category: "EVENT",
      author_id: data.authorId || 1,
      view_count: 0,
      is_published: data.isVisible !== false,
    };
    const res = await axiosClient.post("/admin/festivals", payload);
    return adaptFestival(res.data?.data);
  },
  updateFestival: async (id: string | number, data: any) => {
    const slugSource = data.slug || String(data.title || "").toLowerCase().replace(/[^a-z0-9]+/g, "-");
    const payload = {
      title: data.title,
      slug: slugSource,
      thumbnail_url: data.thumbnail || data.thumbnailUrl || "",
      summary: data.description || data.summary || "",
      content: data.content || "",
      category: "EVENT",
      author_id: data.authorId || 1,
      view_count: data.viewCount || 0,
      is_published: data.isVisible !== false,
    };
    const res = await axiosClient.put(`/admin/festivals/${id}`, payload);
    return adaptFestival(res.data?.data);
  },
  deleteFestival: async (id: string | number) => {
    const res = await axiosClient.delete(`/admin/festivals/${id}`);
    return res.data?.data;
  },
};
