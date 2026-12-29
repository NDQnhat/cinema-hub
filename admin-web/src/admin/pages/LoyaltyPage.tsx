import React, { useEffect, useMemo, useState } from "react";
import { Button, Modal, Tabs, message } from "antd";
import { Award, Coins, Crown, RefreshCw, Save, SlidersHorizontal, Users } from "lucide-react";
import { StatCard } from "../../components/StatCard";
import { getErrorMessage } from "../apis/cores/types";
import {
  type AdminLoyaltyConfig,
  type AdminLoyaltyMember,
  LoyaltyApis,
} from "../apis/cores/loyalty.apis";

const TIER_BADGE: Record<AdminLoyaltyMember["tier"], string> = {
  BRONZE: "bg-amber-900/30 text-amber-300 border-amber-600/30",
  SILVER: "bg-slate-700/40 text-slate-200 border-slate-400/30",
  GOLD: "bg-yellow-900/30 text-yellow-300 border-yellow-500/30",
  PLATINUM: "bg-cyan-900/30 text-cyan-200 border-cyan-400/30",
};

export default function LoyaltyPage() {
  const [config, setConfig] = useState<AdminLoyaltyConfig | null>(null);
  const [members, setMembers] = useState<AdminLoyaltyMember[]>([]);
  const [loading, setLoading] = useState(true);
  const [savingConfig, setSavingConfig] = useState(false);

  const [adjustTarget, setAdjustTarget] = useState<AdminLoyaltyMember | null>(null);
  const [adjustDelta, setAdjustDelta] = useState("50");
  const [adjustReason, setAdjustReason] = useState("");
  const [adjustSaving, setAdjustSaving] = useState(false);

  const loadData = async () => {
    setLoading(true);
    try {
      const [cfg, mems] = await Promise.all([
        LoyaltyApis.getConfig(),
        LoyaltyApis.getMembers(),
      ]);
      setConfig(cfg);
      setMembers(mems);
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Không thể tải dữ liệu khách hàng thân thiết"));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void loadData();
    }, 0);
    return () => window.clearTimeout(timer);
  }, []);

  const stats = useMemo(() => {
    const totalPoints = members.reduce((s, m) => s + m.currentPoints, 0);
    const vipCount = members.filter((m) => m.tier === "GOLD" || m.tier === "PLATINUM").length;
    const totalSpend = members.reduce((s, m) => s + m.totalSpend, 0);
    return { count: members.length, totalPoints, vipCount, totalSpend };
  }, [members]);

  const handleSaveConfig = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!config || savingConfig) return;
    if (config.vndPerPoint <= 0 || config.pointRedeemValueVnd < 0) {
      message.warning("Tỷ lệ tích điểm phải > 0 và giá trị quy đổi không được âm");
      return;
    }
    if (config.maxRedeemPercent < 0 || config.maxRedeemPercent > 100) {
      message.warning("Giới hạn giảm tối đa phải nằm trong khoảng 0% - 100%");
      return;
    }
    if (config.silverMultiplier <= 0 || config.goldMultiplier <= 0 || config.platinumMultiplier <= 0) {
      message.warning("Hệ số nhân điểm các hạng phải lớn hơn 0");
      return;
    }
    if (config.silverMultiplier > config.goldMultiplier || config.goldMultiplier > config.platinumMultiplier) {
      message.warning("Hệ số nhân điểm phải tăng dần theo hạng (Silver ≤ Gold ≤ Platinum)");
      return;
    }
    setSavingConfig(true);
    try {
      const saved = await LoyaltyApis.updateConfig(config);
      setConfig(saved);
      message.success("Đã lưu cấu hình quy đổi điểm & nâng hạng");
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Lưu cấu hình thất bại"));
    } finally {
      setSavingConfig(false);
    }
  };

  const handleAdjustPoints = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!adjustTarget || adjustSaving) return;
    const delta = Number(adjustDelta);
    if (!Number.isInteger(delta) || delta === 0) {
      message.warning("Số điểm điều chỉnh phải là số nguyên khác 0");
      return;
    }
    if (!adjustReason.trim()) {
      message.warning("Vui lòng nhập lý do điều chỉnh");
      return;
    }
    if (adjustReason.trim().length > 247) {
      message.warning("Lý do điều chỉnh tối đa 247 ký tự");
      return;
    }
    setAdjustSaving(true);
    try {
      await LoyaltyApis.adjustPoints(adjustTarget.userId, delta, adjustReason);
      message.success(`Đã cập nhật điểm cho ${adjustTarget.fullName}`);
      setAdjustTarget(null);
      await loadData();
    } catch (err: unknown) {
      message.error(getErrorMessage(err, "Điều chỉnh điểm thất bại"));
    } finally {
      setAdjustSaving(false);
    }
  };

  const numField = (
    label: string,
    key: keyof AdminLoyaltyConfig,
    step = "1"
  ) =>
    config && (
      <div>
        <label className="block text-xs font-semibold text-gray-400 mb-1">{label}</label>
        <input
          type="number"
          step={step}
          value={config[key] as number}
          onChange={(e) =>
            setConfig({ ...config, [key]: Number(e.target.value) })
          }
          className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white focus:border-red-500 focus:outline-none"
        />
      </div>
    );

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-2.5">
            <Crown className="text-red-500" size={24} />
            Khách hàng thân thiết &amp; Hạng thành viên
          </h1>
          <p className="text-sm text-gray-400 mt-1">
            Cấu hình tỷ lệ tích điểm, quy đổi giảm giá, ngưỡng nâng hạng Silver/Gold/Platinum và quản lý điểm hội viên.
          </p>
        </div>
        <Button icon={<RefreshCw size={14} />} onClick={loadData} loading={loading}>
          Làm mới
        </Button>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard title="Tổng hội viên" value={String(stats.count)} valueColor="text-white" icon={<Users size={22} />} />
        <StatCard title="Điểm đang lưu hành" value={stats.totalPoints.toLocaleString("vi-VN")} valueColor="text-amber-400" icon={<Coins size={22} />} />
        <StatCard title="Hạng Gold / Platinum" value={String(stats.vipCount)} valueColor="text-cyan-400" icon={<Award size={22} />} />
        <StatCard title="Tổng chi tiêu hội viên" value={`${stats.totalSpend.toLocaleString("vi-VN")}đ`} valueColor="text-emerald-400" icon={<Crown size={22} />} />
      </div>

      <Tabs
        defaultActiveKey="config"
        items={[
          {
            key: "config",
            label: (
              <span className="inline-flex items-center gap-1.5">
                <SlidersHorizontal size={15} /> Cấu hình quy đổi &amp; Hạng
              </span>
            ),
            children: config ? (
              <form onSubmit={handleSaveConfig} className="space-y-6 rounded-xl border border-dark-100 bg-[#13161c] p-6">
                <div>
                  <h2 className="text-sm font-bold uppercase tracking-wider text-white mb-3">
                    Tỷ lệ tích điểm &amp; Quy đổi thanh toán
                  </h2>
                  <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                    {numField("VNĐ cho 1 điểm thưởng gốc", "vndPerPoint", "1000")}
                    {numField("Giá trị giảm cho 1 điểm (VNĐ)", "pointRedeemValueVnd", "100")}
                    {numField("Giới hạn giảm tối đa (% hóa đơn)", "maxRedeemPercent", "1")}
                  </div>
                </div>

                <div className="grid grid-cols-1 lg:grid-cols-3 gap-4 border-t border-dark-100 pt-5">
                  <div className="rounded-xl border border-slate-500/30 bg-[#0f1115] p-4 space-y-3">
                    <h3 className="text-sm font-bold text-slate-200">Hạng BẠC (SILVER)</h3>
                    {numField("Mốc điểm tích lũy", "silverMinPoints")}
                    {numField("Hoặc tổng chi tiêu (VNĐ)", "silverMinSpend", "100000")}
                    {numField("Hoặc số vé đã đặt", "silverMinTickets")}
                    {numField("Hệ số nhân điểm (VD: 1.10)", "silverMultiplier", "0.05")}
                  </div>

                  <div className="rounded-xl border border-yellow-500/30 bg-[#0f1115] p-4 space-y-3">
                    <h3 className="text-sm font-bold text-yellow-300">Hạng VÀNG (GOLD)</h3>
                    {numField("Mốc điểm tích lũy", "goldMinPoints")}
                    {numField("Hoặc tổng chi tiêu (VNĐ)", "goldMinSpend", "100000")}
                    {numField("Hoặc số vé đã đặt", "goldMinTickets")}
                    {numField("Hệ số nhân điểm (VD: 1.25)", "goldMultiplier", "0.05")}
                  </div>

                  <div className="rounded-xl border border-cyan-500/30 bg-[#0f1115] p-4 space-y-3">
                    <h3 className="text-sm font-bold text-cyan-300">Hạng BẠCH KIM (PLATINUM)</h3>
                    {numField("Mốc điểm tích lũy", "platinumMinPoints")}
                    {numField("Hoặc tổng chi tiêu (VNĐ)", "platinumMinSpend", "100000")}
                    {numField("Hoặc số vé đã đặt", "platinumMinTickets")}
                    {numField("Hệ số nhân điểm (VD: 1.50)", "platinumMultiplier", "0.05")}
                  </div>
                </div>

                <div className="flex justify-end">
                  <Button type="primary" danger htmlType="submit" loading={savingConfig} icon={<Save size={15} />}>
                    Lưu cấu hình thành viên
                  </Button>
                </div>
              </form>
            ) : (
              <div className="p-8 text-center text-gray-400">Đang tải cấu hình...</div>
            ),
          },
          {
            key: "members",
            label: (
              <span className="inline-flex items-center gap-1.5">
                <Users size={15} /> Danh sách hội viên ({members.length})
              </span>
            ),
            children: (
              <div className="overflow-hidden rounded-xl border border-dark-100 bg-[#13161c]">
                <div className="overflow-x-auto">
                  <table className="w-full text-left border-collapse text-sm">
                    <thead>
                      <tr className="border-b border-dark-100 bg-[#0f1115] text-xs uppercase text-gray-400">
                        <th className="py-3 px-4">Hội viên</th>
                        <th className="py-3 px-4">Hạng</th>
                        <th className="py-3 px-4">Điểm khả dụng</th>
                        <th className="py-3 px-4">Tổng tích lũy</th>
                        <th className="py-3 px-4">Tổng chi tiêu</th>
                        <th className="py-3 px-4">Số vé</th>
                        <th className="py-3 px-4 text-right">Thao tác</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-dark-100">
                      {members.map((m) => (
                        <tr key={m.userId} className="hover:bg-[#1a1d24]/60">
                          <td className="py-3 px-4">
                            <p className="font-semibold text-white">{m.fullName}</p>
                            <p className="text-xs text-gray-500">{m.email}</p>
                          </td>
                          <td className="py-3 px-4">
                            <span className={`inline-flex rounded-full border px-2.5 py-0.5 text-xs font-bold ${TIER_BADGE[m.tier]}`}>
                              {m.tier}
                            </span>
                          </td>
                          <td className="py-3 px-4 font-bold text-amber-400 tabular-nums">
                            {m.currentPoints.toLocaleString("vi-VN")}
                          </td>
                          <td className="py-3 px-4 text-gray-300 tabular-nums">
                            {m.totalEarned.toLocaleString("vi-VN")}
                          </td>
                          <td className="py-3 px-4 text-gray-300 tabular-nums">
                            {m.totalSpend.toLocaleString("vi-VN")}đ
                          </td>
                          <td className="py-3 px-4 text-gray-300 tabular-nums">{m.totalTickets}</td>
                          <td className="py-3 px-4 text-right">
                            <Button
                              size="small"
                              onClick={() => {
                                setAdjustTarget(m);
                                setAdjustDelta("50");
                                setAdjustReason("Thưởng ưu đãi thành viên");
                              }}
                            >
                              Điều chỉnh điểm
                            </Button>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            ),
          },
        ]}
      />

      <Modal
        open={Boolean(adjustTarget)}
        onCancel={() => !adjustSaving && setAdjustTarget(null)}
        footer={null}
        title={adjustTarget ? `Điều chỉnh điểm: ${adjustTarget.fullName}` : "Điều chỉnh điểm"}
        destroyOnClose
      >
        {adjustTarget && (
          <form onSubmit={handleAdjustPoints} className="space-y-4 mt-3">
            <p className="text-sm text-gray-300">
              Điểm hiện tại:{" "}
              <span className="font-bold text-amber-400">{adjustTarget.currentPoints}</span>
            </p>
            <div>
              <label className="block text-xs font-semibold uppercase text-gray-400 mb-1">
                Số điểm thay đổi (+ cộng, - trừ)
              </label>
              <input
                type="number"
                required
                value={adjustDelta}
                onChange={(e) => setAdjustDelta(e.target.value)}
                className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white"
              />
            </div>
            <div>
              <label className="block text-xs font-semibold uppercase text-gray-400 mb-1">
                Lý do điều chỉnh *
              </label>
              <input
                type="text"
                required
                maxLength={247}
                value={adjustReason}
                onChange={(e) => setAdjustReason(e.target.value)}
                className="w-full rounded-lg border border-dark-100 bg-[#0f1115] px-3 py-2 text-sm text-white"
              />
            </div>
            <div className="flex justify-end gap-2">
              <Button onClick={() => setAdjustTarget(null)} disabled={adjustSaving}>
                Hủy
              </Button>
              <Button type="primary" danger htmlType="submit" loading={adjustSaving}>
                Xác nhận
              </Button>
            </div>
          </form>
        )}
      </Modal>
    </div>
  );
}
