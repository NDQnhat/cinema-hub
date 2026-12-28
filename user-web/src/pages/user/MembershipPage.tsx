import React, { useEffect, useState } from 'react';
import { Award, Coins, Crown, History, Sparkles, Ticket, TrendingUp } from 'lucide-react';
import loyaltyService, { type LoyaltyProfile, type LoyaltyTier, type PointLogItem } from '../../services/loyaltyService';
import { formatCurrency } from '../../utils/cn';
import { PageLoading } from '../../components/common/Loading';
import ErrorState from '../../components/common/ErrorState';

const TIER_STYLES: Record<LoyaltyTier, { label: string; gradient: string; badge: string }> = {
  BRONZE: {
    label: 'Hạng Đồng (Bronze)',
    gradient: 'from-amber-900/40 via-dark-900 to-dark-900 border-amber-700/40',
    badge: 'bg-amber-900/40 text-amber-300 border-amber-600/40',
  },
  SILVER: {
    label: 'Hạng Bạc (Silver)',
    gradient: 'from-slate-700/40 via-dark-900 to-dark-900 border-slate-400/40',
    badge: 'bg-slate-700/50 text-slate-200 border-slate-400/40',
  },
  GOLD: {
    label: 'Hạng Vàng (Gold)',
    gradient: 'from-yellow-700/35 via-dark-900 to-dark-900 border-yellow-500/40',
    badge: 'bg-yellow-900/40 text-yellow-300 border-yellow-500/40',
  },
  PLATINUM: {
    label: 'Hạng Bạch Kim (Platinum)',
    gradient: 'from-cyan-800/40 via-dark-900 to-dark-900 border-cyan-400/40',
    badge: 'bg-cyan-900/40 text-cyan-200 border-cyan-400/40',
  },
};

const ACTION_BADGE: Record<PointLogItem['actionType'], { label: string; cls: string }> = {
  EARN: { label: 'Cộng điểm', cls: 'text-emerald-400 bg-emerald-900/20 border-emerald-500/30' },
  SPEND: { label: 'Đổi điểm', cls: 'text-amber-400 bg-amber-900/20 border-amber-500/30' },
  REFUND: { label: 'Hoàn / Thu hồi', cls: 'text-sky-400 bg-sky-900/20 border-sky-500/30' },
  EXPIRE: { label: 'Hết hạn', cls: 'text-dark-400 bg-dark-800 border-dark-700' },
};

const MembershipPage: React.FC = () => {
  const [profile, setProfile] = useState<LoyaltyProfile | null>(null);
  const [history, setHistory] = useState<PointLogItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const loadData = async () => {
    setLoading(true);
    try {
      const [p, h] = await Promise.all([
        loyaltyService.getMyProfile(),
        loyaltyService.getMyHistory(0, 30),
      ]);
      setProfile(p);
      setHistory(h);
      setError('');
    } catch {
      setError('Không thể tải thông tin thành viên & điểm thưởng');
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

  if (loading) return <PageLoading />;
  if (error || !profile) return <ErrorState description={error} onRetry={loadData} />;

  const tierStyle = TIER_STYLES[profile.tier] || TIER_STYLES.BRONZE;
  const cfg = profile.config;

  return (
    <div className="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 py-10 space-y-8">
      <div>
        <h1 className="text-2xl font-bold text-white flex items-center gap-2.5">
          <Crown className="text-primary-400" size={26} />
          Tích điểm &amp; Hạng thành viên
        </h1>
        <p className="text-sm text-dark-400 mt-1">
          Tích lũy điểm sau mỗi giao dịch thanh toán thành công và dùng điểm để giảm giá trực tiếp khi đặt vé.
        </p>
      </div>

      {/* Membership Card */}
      <div className={`rounded-2xl border bg-gradient-to-br p-6 shadow-xl ${tierStyle.gradient}`}>
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div>
            <span className={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-bold ${tierStyle.badge}`}>
              <Award size={14} /> {tierStyle.label}
            </span>
            <div className="mt-4 flex items-baseline gap-2">
              <span className="text-4xl font-black text-white tabular-nums">
                {profile.currentPoints.toLocaleString('vi-VN')}
              </span>
              <span className="text-sm text-dark-300 font-medium">điểm khả dụng</span>
            </div>
            <p className="text-xs text-dark-400 mt-1">
              Tương đương giảm giá tối đa {formatCurrency(profile.currentPoints * cfg.pointRedeemValueVnd)} (tối đa {cfg.maxRedeemPercent}% giá trị đơn)
            </p>
          </div>

          <div className="grid grid-cols-3 gap-4 text-center">
            <div className="rounded-xl bg-white/5 px-4 py-3 border border-white/10">
              <p className="text-[11px] uppercase text-dark-400">Hệ số điểm</p>
              <p className="text-lg font-bold text-primary-400 mt-0.5">x{profile.tierMultiplier}</p>
            </div>
            <div className="rounded-xl bg-white/5 px-4 py-3 border border-white/10">
              <p className="text-[11px] uppercase text-dark-400">Tổng chi tiêu</p>
              <p className="text-lg font-bold text-white mt-0.5">{formatCurrency(profile.totalSpend)}</p>
            </div>
            <div className="rounded-xl bg-white/5 px-4 py-3 border border-white/10">
              <p className="text-[11px] uppercase text-dark-400">Số vé đã đặt</p>
              <p className="text-lg font-bold text-white mt-0.5">{profile.totalTickets}</p>
            </div>
          </div>
        </div>

        {/* Next tier progress */}
        <div className="mt-6 pt-5 border-t border-white/10">
          {profile.nextTier ? (
            <>
              <div className="flex flex-wrap items-center justify-between gap-2 text-xs mb-2">
                <span className="text-dark-200 font-medium flex items-center gap-1.5">
                  <TrendingUp size={14} className="text-primary-400" />
                  Tiến độ lên hạng <strong className="text-white">{profile.nextTier}</strong>
                </span>
                <span className="text-primary-300 font-bold">{profile.nextTierProgressPercent}%</span>
              </div>
              <div className="h-2.5 w-full rounded-full bg-dark-800 overflow-hidden">
                <div
                  className="h-full rounded-full bg-gradient-to-r from-primary-600 to-amber-500 transition-all duration-500"
                  style={{ width: `${Math.min(100, Math.max(4, profile.nextTierProgressPercent))}%` }}
                />
              </div>
              <p className="text-xs text-dark-400 mt-2">
                Đạt một trong các mốc: còn <strong className="text-white">{profile.pointsToNextTier} điểm tích lũy</strong>, hoặc{' '}
                <strong className="text-white">{formatCurrency(profile.spendToNextTier)} chi tiêu</strong>, hoặc{' '}
                <strong className="text-white">{profile.ticketsToNextTier} vé nữa</strong>.
              </p>
            </>
          ) : (
            <p className="text-xs text-cyan-300 font-medium flex items-center gap-1.5">
              <Sparkles size={14} /> Bạn đang ở hạng thành viên cao nhất tại Cinema Hub!
            </p>
          )}
        </div>
      </div>

      {/* Rules Grid */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <div className="card p-4">
          <p className="text-xs uppercase text-dark-400 font-semibold flex items-center gap-1.5">
            <Coins size={14} className="text-primary-400" /> Quy tắc tích &amp; đổi
          </p>
          <p className="text-sm text-white font-semibold mt-2">
            {formatCurrency(cfg.vndPerPoint)} = 1 điểm gốc
          </p>
          <p className="text-xs text-dark-400 mt-1">
            1 điểm đổi được {formatCurrency(cfg.pointRedeemValueVnd)} (tối đa {cfg.maxRedeemPercent}% hóa đơn).
          </p>
        </div>

        <div className="card p-4">
          <p className="text-xs uppercase text-slate-300 font-semibold">SILVER (x{cfg.silverMultiplier})</p>
          <p className="text-xs text-dark-300 mt-2">
            • {cfg.silverMinPoints} điểm tích lũy<br />
            • Hoặc {formatCurrency(cfg.silverMinSpend)}<br />
            • Hoặc {cfg.silverMinTickets} vé đã đặt
          </p>
        </div>

        <div className="card p-4">
          <p className="text-xs uppercase text-yellow-400 font-semibold">GOLD (x{cfg.goldMultiplier})</p>
          <p className="text-xs text-dark-300 mt-2">
            • {cfg.goldMinPoints} điểm tích lũy<br />
            • Hoặc {formatCurrency(cfg.goldMinSpend)}<br />
            • Hoặc {cfg.goldMinTickets} vé đã đặt
          </p>
        </div>

        <div className="card p-4">
          <p className="text-xs uppercase text-cyan-300 font-semibold">PLATINUM (x{cfg.platinumMultiplier})</p>
          <p className="text-xs text-dark-300 mt-2">
            • {cfg.platinumMinPoints} điểm tích lũy<br />
            • Hoặc {formatCurrency(cfg.platinumMinSpend)}<br />
            • Hoặc {cfg.platinumMinTickets} vé đã đặt
          </p>
        </div>
      </div>

      {/* History */}
      <div className="card p-6">
        <h2 className="text-base font-bold text-white flex items-center gap-2 mb-4">
          <History size={18} className="text-primary-400" />
          Lịch sử biến động điểm
        </h2>

        {history.length === 0 ? (
          <div className="py-10 text-center text-sm text-dark-400 flex flex-col items-center gap-2">
            <Ticket size={28} className="text-dark-600" />
            <span>Chưa có giao dịch điểm thưởng nào.</span>
          </div>
        ) : (
          <div className="divide-y divide-white/5">
            {history.map((log) => {
              const badge = ACTION_BADGE[log.actionType] || ACTION_BADGE.EARN;
              return (
                <div key={log.id} className="py-3 flex items-center justify-between gap-4 text-sm">
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      <span className={`text-[11px] px-2 py-0.5 rounded border font-medium ${badge.cls}`}>
                        {badge.label}
                      </span>
                      <span className="text-white font-medium truncate">{log.reason}</span>
                    </div>
                    <p className="text-xs text-dark-500 mt-1">
                      {log.createdAt ? new Date(log.createdAt).toLocaleString('vi-VN') : ''}
                    </p>
                  </div>
                  <span
                    className={`font-bold tabular-nums shrink-0 ${
                      log.changeAmount >= 0 ? 'text-emerald-400' : 'text-amber-400'
                    }`}
                  >
                    {log.changeAmount >= 0 ? `+${log.changeAmount}` : log.changeAmount} điểm
                  </span>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
};

export default MembershipPage;
