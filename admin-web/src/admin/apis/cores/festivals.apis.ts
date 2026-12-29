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

const parseImages = (value: unknown): string[] => {
  if (Array.isArray(value)) return value.map(String).map((s) => s.trim()).filter(Boolean);
  if (typeof value === "string" && value.trim() !== "") {
    try {
      const parsed = JSON.parse(value);
      if (Array.isArray(parsed)) return parsed.map(String).map((s) => s.trim()).filter(Boolean);
    } catch {
      return value.split(",").map((s) => s.trim()).filter(Boolean);
    }
  }
  return [];
};

const adaptFestival = (rawItem: unknown): ApiRecord | null => {
  if (!rawItem || typeof rawItem !== "object") return null;
  const item = asRecord(rawItem);
  const thumbnail = String(item.thumbnail_url || item.thumbnailUrl || item.thumbnail || "");
  const createdAt = String(item.created_at || item.createdAt || "");
  const updatedAt = String(item.updated_at || item.updatedAt || "");
  const eventDate = String(item.event_date || item.eventDate || item.date || createdAt || "");
  const location = String(item.location || "");
  const images = parseImages(item.images);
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
    date: eventDate,
    eventDate,
    location,
    images,
  };
};

export const FestivalApis = {
  getFestivals: async (_page = 1, _limit = 100) => {
    const res = await axiosClient.get("/admin/festivals");
    const list: unknown[] = Array.isArray(res.data?.data) ? res.data.data : [];
    const adapted = list.map(adaptFestival).filter((item): item is ApiRecord => item !== null);
    return {
      data: adapted,
      total: adapted.length,
    };
  },
  createFestival: async (data: ApiRecord) => {
    const slugSource = slugifyVietnamese(String(data.slug || data.title || ""));
    const images = parseImages(data.images);
    const payload = {
      title: data.title,
      slug: slugSource,
      thumbnail_url: data.thumbnail || data.thumbnailUrl || "",
      summary: data.description || data.summary || "",
      content: data.content || "",
      category: "EVENT",
      view_count: 0,
      is_published: data.isVisible !== false,
      event_date: data.date ? String(data.date).slice(0, 10) : null,
      location: typeof data.location === "string" ? data.location.trim() : "",
      images,
    };
    const res = await axiosClient.post("/admin/festivals", payload);
    return adaptFestival(res.data?.data);
  },
  updateFestival: async (id: string | number, data: ApiRecord) => {
    const slugSource = slugifyVietnamese(String(data.slug || data.title || ""));
    const images = parseImages(data.images);
    const payload = {
      title: data.title,
      slug: slugSource,
      thumbnail_url: data.thumbnail || data.thumbnailUrl || "",
      summary: data.description || data.summary || "",
      content: data.content || "",
      category: "EVENT",
      view_count: data.viewCount || 0,
      is_published: data.isVisible !== false,
      event_date: data.date ? String(data.date).slice(0, 10) : null,
      location: typeof data.location === "string" ? data.location.trim() : "",
      images,
    };
    const res = await axiosClient.put(`/admin/festivals/${id}`, payload);
    return adaptFestival(res.data?.data);
  },
  deleteFestival: async (id: string | number) => {
    const res = await axiosClient.delete(`/admin/festivals/${id}`);
    return res.data?.data;
  },
};
