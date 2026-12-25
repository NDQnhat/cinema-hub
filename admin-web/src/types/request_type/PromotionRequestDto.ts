import type { DiscountType } from "../enum_type/DiscountType";

export interface PromotionRequestDTO {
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
}
