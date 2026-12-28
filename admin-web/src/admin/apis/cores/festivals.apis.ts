import { axiosClient } from "./axios-client";
import { asRecord, type ApiRecord } from "./types";

const slugifyVietnamese = (value: string): string =>
  value
    .trim()
    .replace(/đ/g, "d")
    .replace(/Đ/g, "D")
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "") || `festival-${Date.now()}`;

const adaptFestival = (rawItem: unknown): ApiRecord | null => {
  if (!rawItem || typeof rawItem !== "object") return null;
  const item = asRecord(rawItem);
  const thumbnail = String(item.thumbnail_url || item.thumbnailUrl || item.thumbnail || "");
  const createdAt = String(item.created_at || item.createdAt || "");
  const updatedAt = String(item.updated_at || item.updatedAt || "");
  const isPublished = item.is_published ?? item.isPublished;
  return {
    ...item,
    id: String(item.id),
    thumbnail,
    thumbnailUrl: thumbnail,
    description: String(item.summary || item.description || ""),
    viewCount: Number(item.view_count ?? item.viewCount ?? 0),
    isVisible: typeof isPublished === "boolean" ? isPublished : true,
    createdAt,
    updatedAt,
    date: String(item.date || createdAt || new Date().toISOString()),
  };
};

export const FestivalApis = {
  getFestivals: async (_page = 1, _limit = 100) => {
    const res = await axiosClient.get("/admin/festivals");
    const list: unknown[] = Array.isArray(res.data?.data) ? res.data.data : [];
    const adapted = list.map(adaptFestival);
    return {
      data: adapted,
      total: adapted.length,
    };
  },
  createFestival: async (data: ApiRecord) => {
    const slugSource = slugifyVietnamese(String(data.slug || data.title || ""));
    const payload = {
      title: data.title,
      slug: slugSource,
      thumbnail_url: data.thumbnail || data.thumbnailUrl || "",
      summary: data.description || data.summary || "",
      content: data.content || "",
      category: "EVENT",
      view_count: 0,
      is_published: data.isVisible !== false,
    };
    const res = await axiosClient.post("/admin/festivals", payload);
    return adaptFestival(res.data?.data);
  },
  updateFestival: async (id: string | number, data: ApiRecord) => {
    const slugSource = slugifyVietnamese(String(data.slug || data.title || ""));
    const payload = {
      title: data.title,
      slug: slugSource,
      thumbnail_url: data.thumbnail || data.thumbnailUrl || "",
      summary: data.description || data.summary || "",
      content: data.content || "",
      category: "EVENT",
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
