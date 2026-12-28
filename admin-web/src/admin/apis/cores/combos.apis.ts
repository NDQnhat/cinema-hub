import { axiosClient } from "./axios-client";
import { asRecord, type ApiRecord } from "./types";

export type ConcessionCategory = "COMBO" | "POPCORN" | "DRINK" | "SNACK";

export interface AdminCombo {
  id: number;
  name: string;
  description: string;
  price: number;
  imageUrl: string;
  category: ConcessionCategory;
  isActive: boolean;
  stock: number;
}

export interface ComboUpsertPayload {
  name: string;
  description?: string;
  price: number;
  imageUrl?: string;
  category: ConcessionCategory;
  isActive?: boolean;
  stock?: number;
}

const val = (item: ApiRecord, camel: string, snake: string) => item[camel] ?? item[snake];

const toNum = (value: unknown, fallback = 0): number => {
  const n = Number(value);
  return Number.isFinite(n) ? n : fallback;
};

export const adaptCombo = (rawItem: unknown): AdminCombo => {
  const item = asRecord(rawItem);
  return {
    id: toNum(item.id),
    name: String(item.name || ""),
    description: String(item.description || ""),
    price: toNum(item.price),
    imageUrl: String(val(item, "imageUrl", "image_url") || ""),
    category: (String(item.category || "COMBO").toUpperCase() as ConcessionCategory),
    isActive: val(item, "isActive", "is_active") !== false,
    stock: toNum(item.stock, 0),
  };
};

export const CombosApis = {
  getAll: async (): Promise<AdminCombo[]> => {
    const res = await axiosClient.get("/admin/combos");
    const list = res.data?.data ?? [];
    return Array.isArray(list) ? list.map(adaptCombo) : [];
  },

  create: async (payload: ComboUpsertPayload): Promise<AdminCombo> => {
    const body = {
      name: payload.name.trim(),
      description: payload.description?.trim() || "",
      price: payload.price,
      image_url: payload.imageUrl?.trim() || null,
      category: payload.category,
      is_active: payload.isActive !== false,
      stock: payload.stock ?? 0,
    };
    const res = await axiosClient.post("/admin/combos", body);
    return adaptCombo(res.data?.data);
  },

  update: async (id: number, payload: ComboUpsertPayload): Promise<AdminCombo> => {
    const body = {
      name: payload.name.trim(),
      description: payload.description?.trim() || "",
      price: payload.price,
      image_url: payload.imageUrl?.trim() || null,
      category: payload.category,
      is_active: payload.isActive !== false,
      stock: payload.stock,
    };
    const res = await axiosClient.put(`/admin/combos/${id}`, body);
    return adaptCombo(res.data?.data);
  },

  updateStock: async (
    id: number,
    payload: { stock?: number; delta?: number }
  ): Promise<AdminCombo> => {
    const res = await axiosClient.patch(`/admin/combos/${id}/stock`, payload);
    return adaptCombo(res.data?.data);
  },

  remove: async (
    id: number
  ): Promise<{ deleted: boolean; deactivated: boolean; message?: string }> => {
    const res = await axiosClient.delete(`/admin/combos/${id}`);
    return {
      deleted: Boolean(res.data?.data?.deleted),
      deactivated: Boolean(res.data?.data?.deactivated),
      message: res.data?.message,
    };
  },
};
