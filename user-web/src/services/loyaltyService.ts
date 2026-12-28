import axiosClient from '../api/axiosClient';
import { unwrapApiResponse, valueOf } from '../api/adapters';

export type LoyaltyTier = 'BRONZE' | 'SILVER' | 'GOLD' | 'PLATINUM';

export interface LoyaltyConfig {
  id: number;
  vndPerPoint: number;
  pointRedeemValueVnd: number;
  maxRedeemPercent: number;
  silverMinPoints: number;
  silverMinSpend: number;
  silverMinTickets: number;
  silverMultiplier: number;
  goldMinPoints: number;
  goldMinSpend: number;
  goldMinTickets: number;
  goldMultiplier: number;
  platinumMinPoints: number;
  platinumMinSpend: number;
  platinumMinTickets: number;
  platinumMultiplier: number;
}

export interface LoyaltyProfile {
  userId: number;
  currentPoints: number;
  totalEarned: number;
  totalSpend: number;
  totalTickets: number;
  tier: LoyaltyTier;
  tierMultiplier: number;
  nextTier: LoyaltyTier | null;
  nextTierProgressPercent: number;
  pointsToNextTier: number;
  spendToNextTier: number;
  ticketsToNextTier: number;
  config: LoyaltyConfig;
}

export interface PointLogItem {
  id: number;
  bookingId: number | null;
  bookingCode: string | null;
  changeAmount: number;
  actionType: 'EARN' | 'SPEND' | 'REFUND' | 'EXPIRE';
  reason: string;
  createdAt: string;
}

export interface LoyaltyRedeemResult {
  bookingId: number;
  pointsUsed: number;
  pointsDiscount: number;
  finalAmount: number;
  remainingPoints: number;
}

const num = (v: unknown, fallback = 0): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};

const asRecord = (raw: unknown): Record<string, unknown> =>
  raw && typeof raw === 'object' ? (raw as Record<string, unknown>) : {};

const adaptConfig = (rawInput: unknown): LoyaltyConfig => {
  const raw = asRecord(rawInput);
  return {
  id: num(valueOf(raw, 'id'), 1),
  vndPerPoint: num(valueOf(raw, 'vndPerPoint', 'vnd_per_point'), 10000),
  pointRedeemValueVnd: num(valueOf(raw, 'pointRedeemValueVnd', 'point_redeem_value_vnd'), 1000),
  maxRedeemPercent: num(valueOf(raw, 'maxRedeemPercent', 'max_redeem_percent'), 50),
  silverMinPoints: num(valueOf(raw, 'silverMinPoints', 'silver_min_points'), 500),
  silverMinSpend: num(valueOf(raw, 'silverMinSpend', 'silver_min_spend'), 2000000),
  silverMinTickets: num(valueOf(raw, 'silverMinTickets', 'silver_min_tickets'), 5),
  silverMultiplier: num(valueOf(raw, 'silverMultiplier', 'silver_multiplier'), 1.1),
  goldMinPoints: num(valueOf(raw, 'goldMinPoints', 'gold_min_points'), 2000),
  goldMinSpend: num(valueOf(raw, 'goldMinSpend', 'gold_min_spend'), 5000000),
  goldMinTickets: num(valueOf(raw, 'goldMinTickets', 'gold_min_tickets'), 15),
  goldMultiplier: num(valueOf(raw, 'goldMultiplier', 'gold_multiplier'), 1.25),
  platinumMinPoints: num(valueOf(raw, 'platinumMinPoints', 'platinum_min_points'), 5000),
  platinumMinSpend: num(valueOf(raw, 'platinumMinSpend', 'platinum_min_spend'), 10000000),
  platinumMinTickets: num(valueOf(raw, 'platinumMinTickets', 'platinum_min_tickets'), 30),
  platinumMultiplier: num(valueOf(raw, 'platinumMultiplier', 'platinum_multiplier'), 1.5),
  };
};

const adaptProfile = (rawInput: unknown): LoyaltyProfile => {
  const raw = asRecord(rawInput);
  const nextRaw = valueOf(raw, 'nextTier', 'next_tier');
  return {
    userId: num(valueOf(raw, 'userId', 'user_id')),
    currentPoints: num(valueOf(raw, 'currentPoints', 'current_points')),
    totalEarned: num(valueOf(raw, 'totalEarned', 'total_earned')),
    totalSpend: num(valueOf(raw, 'totalSpend', 'total_spend')),
    totalTickets: num(valueOf(raw, 'totalTickets', 'total_tickets')),
    tier: String(valueOf(raw, 'tier') ?? 'BRONZE').toUpperCase() as LoyaltyTier,
    tierMultiplier: num(valueOf(raw, 'tierMultiplier', 'tier_multiplier'), 1),
    nextTier: nextRaw ? (String(nextRaw).toUpperCase() as LoyaltyTier) : null,
    nextTierProgressPercent: num(valueOf(raw, 'nextTierProgressPercent', 'next_tier_progress_percent'), 0),
    pointsToNextTier: num(valueOf(raw, 'pointsToNextTier', 'points_to_next_tier'), 0),
    spendToNextTier: num(valueOf(raw, 'spendToNextTier', 'spend_to_next_tier'), 0),
    ticketsToNextTier: num(valueOf(raw, 'ticketsToNextTier', 'tickets_to_next_tier'), 0),
    config: adaptConfig(valueOf(raw, 'config') ?? {}),
  };
};

const loyaltyService = {
  getMyProfile: async (): Promise<LoyaltyProfile> => {
    const res = await axiosClient.get('/loyalty/me');
    return adaptProfile(unwrapApiResponse(res.data));
  },

  getMyHistory: async (page = 0, size = 30): Promise<PointLogItem[]> => {
    const res = await axiosClient.get('/loyalty/history', { params: { page, size } });
    const list = unwrapApiResponse<unknown[]>(res.data);
    return Array.isArray(list)
      ? list.map((rawItem) => {
          const item = asRecord(rawItem);
          return {
            id: num(valueOf(item, 'id')),
            bookingId: valueOf(item, 'bookingId', 'booking_id') != null ? num(valueOf(item, 'bookingId', 'booking_id')) : null,
            bookingCode: valueOf(item, 'bookingCode', 'booking_code') != null ? String(valueOf(item, 'bookingCode', 'booking_code')) : null,
            changeAmount: num(valueOf(item, 'changeAmount', 'change_amount')),
            actionType: String(valueOf(item, 'actionType', 'action_type') ?? 'EARN').toUpperCase() as PointLogItem['actionType'],
            reason: String(valueOf(item, 'reason') ?? ''),
            createdAt: String(valueOf(item, 'createdAt', 'created_at') ?? ''),
          };
        })
      : [];
  },

  redeemPoints: async (bookingId: number, points: number): Promise<LoyaltyRedeemResult> => {
    const res = await axiosClient.post(`/loyalty/redeem/${bookingId}`, { points });
    const d = asRecord(unwrapApiResponse(res.data));
    return {
      bookingId: num(valueOf(d, 'bookingId', 'booking_id')),
      pointsUsed: num(valueOf(d, 'pointsUsed', 'points_used')),
      pointsDiscount: num(valueOf(d, 'pointsDiscount', 'points_discount')),
      finalAmount: num(valueOf(d, 'finalAmount', 'final_amount')),
      remainingPoints: num(valueOf(d, 'remainingPoints', 'remaining_points')),
    };
  },
};

export default loyaltyService;
