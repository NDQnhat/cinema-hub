import { axiosClient } from "./axios-client";

const adaptPromotion = (item: any) => {
  if (!item) return null;
  const discountVal = item.discountValue || 0;
  const isPercent = item.discountType === "PERCENT";
  const discountStr = isPercent ? `${discountVal}%` : `${discountVal.toLocaleString("vi-VN")}đ`;
  return {
    ...item,
    id: String(item.id),
    title: item.description || `Khuyến mại ${item.code}`,
    subtitle: isPercent ? `Giảm giá ${discountStr}` : `Giảm ngay ${discountStr}`,
    tag: isPercent ? "Phần trăm" : "Cố định",
    code: item.code,
    discount: discountStr,
    discountPercent: isPercent ? discountVal : 0,
    date: item.startTime ? item.startTime.split("T")[0] : "",
    endDate: item.endTime ? item.endTime.split("T")[0] : "",
    description: item.description || "",
    imageUrl: "https://images.unsplash.com/photo-1489599849927-2ee91cede3ba?w=800&h=600&fit=crop",
  };
};

export const PromotionApis = {
  getPromotions: async (_page = 1, _limit = 100) => {
    const res = await axiosClient.get("/admin/promotions");
    const list = res.data?.data || [];
    const adapted = list.map(adaptPromotion);
    return {
      data: adapted,
      total: adapted.length,
    };
  },
  createPromotion: async (data: any) => {
    const payload = {
      code: data.code,
      description: data.title || data.description || `Khuyến mại ${data.code}`,
      discount_type: "PERCENT",
      discount_value: typeof data.discountPercent === "string" ? parseInt(data.discountPercent, 10) : (data.discountPercent || 20),
      min_order_value: 100000,
      max_discount: 50000,
      usage_limit: 1000,
      used_count: 0,
      start_time: data.date ? new Date(data.date).toISOString() : new Date().toISOString(),
      end_time: data.endDate ? new Date(data.endDate).toISOString() : new Date(Date.now() + 30 * 24 * 3600 * 1000).toISOString(),
      is_active: true,
    };
    const res = await axiosClient.post("/admin/promotions", payload);
    return adaptPromotion(res.data?.data);
  },
  updatePromotion: async (id: string | number, data: any) => {
    const payload = {
      code: data.code,
      description: data.title || data.description || `Khuyến mại ${data.code}`,
      discount_type: "PERCENT",
      discount_value: typeof data.discountPercent === "string" ? parseInt(data.discountPercent, 10) : (data.discountPercent || 20),
      min_order_value: 100000,
      max_discount: 50000,
      usage_limit: 1000,
      used_count: data.usedCount || 0,
      start_time: data.date ? new Date(data.date).toISOString() : new Date().toISOString(),
      end_time: data.endDate ? new Date(data.endDate).toISOString() : new Date(Date.now() + 30 * 24 * 3600 * 1000).toISOString(),
      is_active: data.isActive !== false,
    };
    const res = await axiosClient.put(`/admin/promotions/${id}`, payload);
    return adaptPromotion(res.data?.data);
  },
  deletePromotion: async (id: string | number) => {
    const res = await axiosClient.delete(`/admin/promotions/${id}`);
    return res.data?.data;
  },
};
