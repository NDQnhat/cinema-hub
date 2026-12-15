import React from 'react';
import { LoaderCircle } from 'lucide-react';
import type { Seat, ComboOrderItem, Combo, Promotion } from '../../types';
import { formatCurrency } from '../../utils/cn';

interface BookingSummaryProps {
  movieTitle?: string;
  cinemaName?: string;
  roomName?: string;
  date?: string;
  time?: string;
  selectedSeats: Seat[];
  selectedCombos?: ComboOrderItem[];
  combos?: Combo[];
  appliedPromotion?: Promotion | null;
  discountAmount?: number;
  ticketTotal: number;
  comboTotal?: number;
  totalPrice: number;
  onContinue?: () => void;
  continueLabel?: string;
  continueLoading?: boolean;
  continueDisabled?: boolean;
  extraActions?: React.ReactNode;
}

const BookingSummary: React.FC<BookingSummaryProps> = ({
  movieTitle,
  cinemaName,
  roomName,
  date,
  time,
  selectedSeats,
  selectedCombos = [],
  combos = [],
  appliedPromotion,
  discountAmount = 0,
  ticketTotal,
  comboTotal = 0,
  totalPrice,
  onContinue,
  continueLabel = 'Tiếp tục',
  continueLoading = false,
  continueDisabled = false,
  extraActions,
}) => {
  const getComboName = (comboId: number) =>
    combos.find((c) => c.id === comboId)?.name || `Combo #${comboId}`;

  return (
    <div className="glass-card p-4 space-y-4">
      {/* Movie info */}
      {movieTitle && (
        <div className="border-b border-white/10 pb-4">
          <h3 className="text-white font-bold text-base">{movieTitle}</h3>
          {cinemaName && <p className="text-dark-400 text-sm mt-1">{cinemaName}</p>}
          {(roomName || date || time) && (
            <p className="text-dark-400 text-xs mt-0.5">
              {[roomName, date, time].filter(Boolean).join(' · ')}
            </p>
          )}
        </div>
      )}

      {/* Seats */}
      {selectedSeats.length > 0 && (
        <div>
          <p className="text-dark-400 text-xs font-medium uppercase tracking-wider mb-2">Ghế đã chọn</p>
          <div className="flex flex-wrap gap-1.5">
            {selectedSeats.map((s) => (
              <span
                key={s.id}
                className="text-xs px-2 py-0.5 rounded bg-primary-600/20 text-primary-300 border border-primary-500/30"
              >
                {s.seatNumber}
              </span>
            ))}
          </div>
        </div>
      )}

      {/* Combos */}
      {selectedCombos.filter((c) => c.quantity > 0).length > 0 && (
        <div>
          <p className="text-dark-400 text-xs font-medium uppercase tracking-wider mb-2">Combo</p>
          <div className="space-y-1">
            {selectedCombos
              .filter((c) => c.quantity > 0)
              .map((c) => (
                <div key={c.comboId} className="flex justify-between text-sm">
                  <span className="text-dark-300">{c.quantity}x {getComboName(c.comboId)}</span>
                  <span className="text-white">
                    {formatCurrency((combos.find((cb) => cb.id === c.comboId)?.price || 0) * c.quantity)}
                  </span>
                </div>
              ))}
          </div>
        </div>
      )}

      {/* Price breakdown */}
      <div className="border-t border-white/10 pt-4 space-y-2 text-sm">
        <div className="flex justify-between text-dark-300">
          <span>Giá vé</span>
          <span>{formatCurrency(ticketTotal)}</span>
        </div>
        {comboTotal > 0 && (
          <div className="flex justify-between text-dark-300">
            <span>Combo</span>
            <span>{formatCurrency(comboTotal)}</span>
          </div>
        )}
        {discountAmount > 0 && (
          <div className="flex justify-between text-green-400">
            <span>Giảm giá {appliedPromotion ? `(${appliedPromotion.code})` : ''}</span>
            <span>-{formatCurrency(discountAmount)}</span>
          </div>
        )}
        <div className="flex justify-between text-white font-bold text-base border-t border-white/10 pt-2 mt-2">
          <span>Tổng cộng</span>
          <span className="text-primary-400">{formatCurrency(totalPrice)}</span>
        </div>
      </div>

      {/* Actions */}
      {onContinue && (
        <button
          onClick={onContinue}
          disabled={continueDisabled || continueLoading}
          className="btn-primary w-full"
        >
          {continueLoading ? (
            <span className="flex items-center justify-center gap-2">
              <LoaderCircle size={16} className="animate-spin" aria-hidden="true" />
              Đang xử lý...
            </span>
          ) : continueLabel}
        </button>
      )}
      {extraActions}
    </div>
  );
};

export default BookingSummary;
