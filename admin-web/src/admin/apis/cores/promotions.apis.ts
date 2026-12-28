import { axiosClient } from "./axios-client";
import { asRecord, type ApiRecord } from "./types";

const DEFAULT_IMAGE =
  "https://images.unsplash.com/photo-1489599849927-2ee91cede3ba?w=800&h=600&fit=crop";

const valueOf = (item: ApiRecord, camelKey: string, snakeKey: string) =>
  item[camelKey] ?? item[snakeKey];

const toNumber = (value: unknown, fallback = 0): number => {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : fallback;
};

const toDateInput = (value: unknown): string => {
  if (!value) return "";
  return String(value).split("T")[0];
};

const formatLocalDateTime = (date: Date): string => {
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`;
};

const toDateTimePayload = (value: unknown, endOfDay = false): string => {
  if (!value) return formatLocalDateTime(new Date());
  const raw = String(value).trim();
  if (raw.includes("T")) {
    return raw.replace(/Z$/, "").replace(/\.\d+$/, "");
  }
  const time = endOfDay ? "23:59:59" : "00:00:00";
  return `${raw}T${time}`;
};

const normalizeDiscountType = (value: unknown): string => {
  const upper = String(value || "PERCENT").toUpperCase();
  return upper === "FIXED" ? "FIXED_AMOUNT" : upper;
};

const formatMoney = (value: number) => `${value.toLocaleString("vi-VN")}đ`;

const adaptPromotion = (rawItem: unknown): ApiRecord | null => {
  if (!rawItem || typeof rawItem !== "object") return null;
  const item = asRecord(rawItem);

  const discountType = valueOf(item, "discountType", "discount_type") || "PERCENT";
  const discountValue = toNumber(valueOf(item, "discountValue", "discount_value"));
  const minOrderValue = toNumber(valueOf(item, "minOrderValue", "min_order_value"));
  const maxDiscount = valueOf(item, "maxDiscount", "max_discount");
  const usageLimit = valueOf(item, "usageLimit", "usage_limit");
  const usedCount = valueOf(item, "usedCount", "used_count");
  const startTime = valueOf(item, "startTime", "start_time");
  const endTime = valueOf(item, "endTime", "end_time");
  const isActive = valueOf(item, "isActive", "is_active") !== false;
  const isPercent = discountType === "PERCENT";
  const discount = isPercent ? `${discountValue}%` : formatMoney(discountValue);

  return {
    ...item,
    id: String(item.id),
    title: item.description || `Khuyến mãi ${item.code}`,
    subtitle: isPercent ? `Giảm giá ${discount}` : `Giảm ngay ${discount}`,
    tag: isPercent ? "Phần trăm" : "Cố định",
    code: item.code || "",
    discountType,
    discountValue,
    minOrderValue,
    maxDiscount: maxDiscount == null ? null : toNumber(maxDiscount),
    usageLimit: usageLimit == null ? null : toNumber(usageLimit),
    usedCount: usedCount == null ? 0 : toNumber(usedCount),
    startTime,
    endTime,
    isActive,
    discount,
    discountPercent: isPercent ? discountValue : 0,
    date: toDateInput(startTime),
    endDate: toDateInput(endTime),
    description: item.description || "",
    imageUrl: item.imageUrl || item.image_url || DEFAULT_IMAGE,
  };
};

const buildPayload = (data: ApiRecord, includeUsedCount = false): ApiRecord => {
  const payload: ApiRecord = {
    code: data.code,
    description: data.title || data.description || `Khuyến mãi ${String(data.code ?? "")}`,
    discount_type: normalizeDiscountType(data.discountType),
    discount_value: toNumber(data.discountValue ?? data.discountPercent),
    min_order_value: toNumber(data.minOrderValue),
    max_discount:
      data.maxDiscount === "" || data.maxDiscount == null ? null : toNumber(data.maxDiscount),
    usage_limit:
      data.usageLimit === "" || data.usageLimit == null ? null : toNumber(data.usageLimit),
    start_time: data.date ? toDateTimePayload(data.date) : formatLocalDateTime(new Date()),
    end_time: data.endDate
      ? toDateTimePayload(data.endDate, true)
      : formatLocalDateTime(new Date(Date.now() + 30 * 24 * 3600 * 1000)),
    is_active: data.isActive !== false,
  };
  if (includeUsedCount) {
    payload.used_count = 0;
  }
  return payload;
};

export const PromotionApis = {
  getPromotions: async (_page = 1, _limit = 100) => {
    const res = await axiosClient.get("/admin/promotions");
    const list: unknown[] = Array.isArray(res.data?.data) ? res.data.data : [];
    const adapted = list.map(adaptPromotion).filter((p): p is ApiRecord => p !== null);
    return {
      data: adapted,
      total: adapted.length,
    };
  },
  createPromotion: async (data: ApiRecord) => {
    const res = await axiosClient.post("/admin/promotions", buildPayload(data, true));
    return adaptPromotion(res.data?.data);
  },
  updatePromotion: async (id: string | number, data: ApiRecord) => {
    const res = await axiosClient.put(
      `/admin/promotions/${id}`,
      buildPayload(data, false),
    );
    return adaptPromotion(res.data?.data);
  },
  deletePromotion: async (id: string | number) => {
    const res = await axiosClient.delete(`/admin/promotions/${id}`);
    return res.data?.data;
  },
};
