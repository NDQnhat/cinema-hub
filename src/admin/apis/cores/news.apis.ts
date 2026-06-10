import { axiosClient } from "./axios-client";
import type { PostCategory } from "../../../types/enum_type/PostCategory";
import type { News } from "../../../types/models";

type RawNews = Record<string, unknown>;
type NewsPayload = Partial<News> & {
  slug?: string;
  thumbnailUrl?: string;
  description?: string;
  viewCount?: number;
};

const getString = (value: unknown, fallback = "") => (
  typeof value === "string" ? value : fallback
);

const adaptNews = (value: unknown): News | null => {
  const item = value && typeof value === "object" ? value as RawNews : null;
  if (!item) return null;
  return {
    ...item,
    id: String(item.id),
    title: getString(item.title),
    content: getString(item.content),
    image: getString(item.thumbnailUrl || item.image),
    category: getString(item.category, "NEWS") as PostCategory,
    createdAt: getString(item.createdAt),
    updatedAt: getString(item.updatedAt),
  } as News;
};

export const NewsApis = {
  getAllNews: async (): Promise<News[]> => {
    const res = await axiosClient.get("/admin/news");
    const list = (res.data?.data || []) as unknown[];
    return list.map(adaptNews).filter((item): item is News => item !== null);
  },
  createNews: async (data: NewsPayload): Promise<News | null> => {
    const payload = {
      title: data.title,
      slug: data.slug || (data.title || "").toLowerCase().replace(/[^a-z0-9]+/g, "-"),
      thumbnailUrl: data.image || data.thumbnailUrl || "",
      summary: data.description || data.title || "",
      content: data.content || "",
      category: data.category || "NEWS",
      authorId: 1,
      viewCount: 0,
      isPublished: true,
    };
    const res = await axiosClient.post("/admin/news", payload);
    return adaptNews(res.data?.data);
  },
  updateNews: async (id: string | number, data: NewsPayload): Promise<News | null> => {
    const payload = {
      title: data.title,
      slug: data.slug || (data.title || "").toLowerCase().replace(/[^a-z0-9]+/g, "-"),
      thumbnailUrl: data.image || data.thumbnailUrl || "",
      summary: data.description || data.title || "",
      content: data.content || "",
      category: data.category || "NEWS",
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
