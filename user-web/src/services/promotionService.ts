import axiosClient from '../api/axiosClient';
import { mapPromotion, unwrapApiResponse, unwrapList, toNumber, valueOf } from '../api/adapters';
import type { ApplyPromotionRequest, ApplyPromotionResponse, Promotion } from '../types';

const promotionService = {
  getSavedPromotions: async (): Promise<Promotion[]> => {
    try {
      const [savedRes, publicRes] = await Promise.all([
        axiosClient.get('/promotions/saved'),
        axiosClient.get('/promotions/public').catch(() => null),
      ]);
      const saved = unwrapList(savedRes.data, mapPromotion);
      const publicList = publicRes ? unwrapList(publicRes.data, mapPromotion) : [];
      const byCode = new Map(publicList.map((p) => [p.code.trim().toUpperCase(), p]));
      return saved.map((item) => {
        const key = item.code.trim().toUpperCase();
        const full = byCode.get(key);
        if (full && item.discountValue === 0) {
          return { ...full, status: item.status || 'USABLE' };
        }
        return item;
      });
    } catch {
      return [];
    }
  },
  applyPromotion: async (data: ApplyPromotionRequest): Promise<ApplyPromotionResponse> => {
    const res = await axiosClient.post('/promotions/apply', null, {
      params: { bookingId: data.bookingId, code: data.code },
    });
    const payload = unwrapApiResponse<unknown>(res.data);
    if (payload && typeof payload === 'object') {
      const raw = payload as Record<string, unknown>;
      return {
        discountAmount: toNumber(valueOf(raw, 'discount_amount', 'discountAmount')),
        finalAmount: toNumber(valueOf(raw, 'final_amount', 'finalAmount')),
        message: raw.message ? String(raw.message) : undefined,
      };
    }
    return { discountAmount: 0, finalAmount: 0, message: res.data?.message };
  },
  savePromotion: async (code: string): Promise<void> => {
    await axiosClient.post('/promotions/save', null, { params: { promoTitle: code } });
  },
  getPublicPromotions: async (): Promise<Promotion[]> => {
    try {
      const res = await axiosClient.get('/promotions/public');
      return unwrapList(res.data, mapPromotion);
    } catch {
      return [];
    }
  },
};

export default promotionService;
