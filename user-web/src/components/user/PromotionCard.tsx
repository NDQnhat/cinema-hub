import React from 'react';
import { ArrowRight, CalendarClock, ReceiptText } from 'lucide-react';
import type { Promotion } from '../../types';
import { formatCurrency } from '../../utils/cn';

interface PromotionCardProps {
  promotion: Promotion;
  onUse?: (code: string) => void;
}

const statusStyles: Record<string, string> = {
  USABLE: 'border-green-500/40 bg-green-500/5',
  USED: 'border-dark-600 bg-dark-800/50 opacity-60',
  EXPIRED: 'border-dark-600 bg-dark-800/50 opacity-60',
  INELIGIBLE: 'border-yellow-500/30 bg-yellow-500/5 opacity-70',
};

const PromotionCard: React.FC<PromotionCardProps> = ({ promotion, onUse }) => {
  const isUsable = promotion.status === 'USABLE' || !promotion.status;
  const statusStyle = statusStyles[promotion.status || 'USABLE'] || statusStyles.USABLE;

  return (
    <div className={`rounded-2xl border p-4 flex gap-4 transition-all duration-200 hover:-translate-y-0.5 ${statusStyle}`}>
      <div className="flex-shrink-0 w-16 flex flex-col items-center justify-center bg-primary-600/20 rounded-xl border border-primary-500/30 p-2">
        <ReceiptText size={18} className="text-primary-300 mb-1" aria-hidden="true" />
        <span className="text-primary-300 font-black text-lg leading-none">
          {promotion.discountType === 'PERCENT'
            ? `${promotion.discountValue}%`
            : formatCurrency(promotion.discountValue).replace('₫', '')}
        </span>
        <span className="text-primary-400 text-xs">OFF</span>
      </div>

      <div className="flex-1 min-w-0">
        <div className="flex items-start justify-between gap-2">
          <div>
            <p className="text-white font-bold text-sm">{promotion.name}</p>
            <p className="text-primary-400 font-mono text-xs mt-0.5">{promotion.code}</p>
          </div>
          {promotion.status && (
            <span className={`text-xs px-2 py-1 rounded-full flex-shrink-0 ${
              promotion.status === 'USABLE' ? 'bg-green-500/20 text-green-400'
              : promotion.status === 'USED' ? 'bg-dark-600 text-dark-400'
              : promotion.status === 'EXPIRED' ? 'bg-red-500/20 text-red-400'
              : 'bg-yellow-500/20 text-yellow-400'
            }`}>
              {promotion.status === 'USABLE' ? 'Có thể dùng'
                : promotion.status === 'USED' ? 'Đã dùng'
                : promotion.status === 'EXPIRED' ? 'Hết hạn'
                : 'Không đủ điều kiện'}
            </span>
          )}
        </div>
        {promotion.description && (
          <p className="text-dark-400 text-xs mt-1 line-clamp-2">{promotion.description}</p>
        )}
        {promotion.minOrderAmount != null && promotion.minOrderAmount > 0 && (
          <p className="text-dark-500 text-xs mt-1">Đơn tối thiểu: {formatCurrency(promotion.minOrderAmount)}</p>
        )}
        {promotion.expiresAt && (
          <p className="text-dark-500 text-xs mt-0.5 inline-flex items-center gap-1">
            <CalendarClock size={13} aria-hidden="true" />
            HSD: {new Date(promotion.expiresAt).toLocaleDateString('vi-VN')}
          </p>
        )}
        {isUsable && onUse && (
          <button onClick={() => onUse(promotion.code)} className="mt-2 text-xs text-primary-400 hover:text-primary-300 font-semibold transition-colors inline-flex items-center gap-1">
            Dùng ngay
            <ArrowRight size={14} aria-hidden="true" />
          </button>
        )}
      </div>
    </div>
  );
};

export default PromotionCard;
