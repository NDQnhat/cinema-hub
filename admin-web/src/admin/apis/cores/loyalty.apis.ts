import { axiosClient } from "./axios-client";
import { asRecord, type ApiRecord } from "./types";

const val = (item: ApiRecord, camel: string, snake: string) => item[camel] ?? item[snake];
const num = (v: unknown, fallback = 0): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};

export interface AdminLoyaltyConfig {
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
  updatedAt?: string;
}

export interface AdminLoyaltyMember {
  userId: number;
  fullName: string;
  email: string;
  currentPoints: number;
  totalEarned: number;
  totalSpend: number;
  totalTickets: number;
  tier: "BRONZE" | "SILVER" | "GOLD" | "PLATINUM";
  updatedAt?: string;
}

const adaptConfig = (rawInput: unknown): AdminLoyaltyConfig => {
  const raw = asRecord(rawInput);
  return {
    id: num(val(raw, "id", "id"), 1),
    vndPerPoint: num(val(raw, "vndPerPoint", "vnd_per_point"), 10000),
    pointRedeemValueVnd: num(val(raw, "pointRedeemValueVnd", "point_redeem_value_vnd"), 1000),
    maxRedeemPercent: num(val(raw, "maxRedeemPercent", "max_redeem_percent"), 50),
    silverMinPoints: num(val(raw, "silverMinPoints", "silver_min_points"), 500),
    silverMinSpend: num(val(raw, "silverMinSpend", "silver_min_spend"), 2000000),
    silverMinTickets: num(val(raw, "silverMinTickets", "silver_min_tickets"), 5),
    silverMultiplier: num(val(raw, "silverMultiplier", "silver_multiplier"), 1.1),
    goldMinPoints: num(val(raw, "goldMinPoints", "gold_min_points"), 2000),
    goldMinSpend: num(val(raw, "goldMinSpend", "gold_min_spend"), 5000000),
    goldMinTickets: num(val(raw, "goldMinTickets", "gold_min_tickets"), 15),
    goldMultiplier: num(val(raw, "goldMultiplier", "gold_multiplier"), 1.25),
    platinumMinPoints: num(val(raw, "platinumMinPoints", "platinum_min_points"), 5000),
    platinumMinSpend: num(val(raw, "platinumMinSpend", "platinum_min_spend"), 10000000),
    platinumMinTickets: num(val(raw, "platinumMinTickets", "platinum_min_tickets"), 30),
    platinumMultiplier: num(val(raw, "platinumMultiplier", "platinum_multiplier"), 1.5),
    updatedAt: val(raw, "updatedAt", "updated_at") as string | undefined,
  };
};

const adaptMember = (rawInput: unknown): AdminLoyaltyMember => {
  const raw = asRecord(rawInput);
  return {
    userId: num(val(raw, "userId", "user_id")),
    fullName: String(val(raw, "fullName", "full_name") || "Khách hàng"),
    email: String(raw.email || ""),
    currentPoints: num(val(raw, "currentPoints", "current_points")),
    totalEarned: num(val(raw, "totalEarned", "total_earned")),
    totalSpend: num(val(raw, "totalSpend", "total_spend")),
    totalTickets: num(val(raw, "totalTickets", "total_tickets")),
    tier: String(raw.tier || "BRONZE").toUpperCase() as AdminLoyaltyMember["tier"],
    updatedAt: val(raw, "updatedAt", "updated_at") as string | undefined,
  };
};

export const LoyaltyApis = {
  getConfig: async (): Promise<AdminLoyaltyConfig> => {
    const res = await axiosClient.get("/admin/loyalty/config");
    return adaptConfig(res.data?.data ?? {});
  },

  updateConfig: async (cfg: AdminLoyaltyConfig): Promise<AdminLoyaltyConfig> => {
    const res = await axiosClient.put("/admin/loyalty/config", {
      vnd_per_point: cfg.vndPerPoint,
      point_redeem_value_vnd: cfg.pointRedeemValueVnd,
      max_redeem_percent: cfg.maxRedeemPercent,
      silver_min_points: cfg.silverMinPoints,
      silver_min_spend: cfg.silverMinSpend,
      silver_min_tickets: cfg.silverMinTickets,
      silver_multiplier: cfg.silverMultiplier,
      gold_min_points: cfg.goldMinPoints,
      gold_min_spend: cfg.goldMinSpend,
      gold_min_tickets: cfg.goldMinTickets,
      gold_multiplier: cfg.goldMultiplier,
      platinum_min_points: cfg.platinumMinPoints,
      platinum_min_spend: cfg.platinumMinSpend,
      platinum_min_tickets: cfg.platinumMinTickets,
      platinum_multiplier: cfg.platinumMultiplier,
    });
    return adaptConfig(res.data?.data ?? {});
  },

  getMembers: async (): Promise<AdminLoyaltyMember[]> => {
    const res = await axiosClient.get("/admin/loyalty/members");
    const list = res.data?.data ?? [];
    return Array.isArray(list) ? list.map(adaptMember) : [];
  },

  adjustPoints: async (
    userId: number,
    delta: number,
    reason: string
  ): Promise<AdminLoyaltyMember> => {
    const res = await axiosClient.post(`/admin/loyalty/members/${userId}/adjust`, {
      delta,
      reason: reason.trim(),
    });
    return adaptMember(res.data?.data);
  },
};
