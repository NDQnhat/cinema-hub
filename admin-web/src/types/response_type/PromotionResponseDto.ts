import type { DiscountType } from "../enum_type/DiscountType";

export interface PromotionResponseDTO {
  id: number;
  code: string;
  description: string;
  discountType: DiscountType;
  discountValue: number;
  minOrderValue: number;
  maxDiscount: number;
  usageLimit: number;
  usedCount: number;
  startTime: string;
  endTime: string;
  isActive: boolean;
  createdAt: string;
}
