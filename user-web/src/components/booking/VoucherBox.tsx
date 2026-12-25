import React, { useState } from 'react';
import { CheckCircle2 } from 'lucide-react';
import type { Promotion } from '../../types';
import { formatCurrency } from '../../utils/cn';
import Input from '../common/Input';
import Button from '../common/Button';

interface VoucherBoxProps {
  savedPromotions: Promotion[];
  appliedCode?: string;
  onApply: (code: string) => Promise<void>;
  onRemove: () => void;
  loading?: boolean;
}

const VoucherBox: React.FC<VoucherBoxProps> = ({
  savedPromotions,
  appliedCode,
  onApply,
  onRemove,
  loading,
}) => {
  const [code, setCode] = useState('');
  const [error, setError] = useState('');

  const handleApply = async () => {
    const trimmed = code.trim() || appliedCode;
    if (!trimmed) {
      setError('Vui lòng nhập mã voucher');
      return;
    }
    setError('');
    try {
      await onApply(trimmed);
    } catch (e: unknown) {
      const err = e as { message?: string };
      setError(err?.message || 'Mã voucher không hợp lệ');
    }
  };

  return (
    <div className="space-y-3">
      {/* Input section */}
      {!appliedCode ? (
        <div className="flex gap-2">
          <Input
            value={code}
            onChange={(e) => setCode(e.target.value.toUpperCase())}
            placeholder="Nhập mã voucher..."
            error={error}
            className="flex-1 uppercase"
            id="voucher-input"
          />
          <Button variant="secondary" size="md" onClick={handleApply} loading={loading} className="flex-shrink-0">
            Áp dụng
          </Button>
        </div>
      ) : (
        <div className="flex items-center gap-3 px-4 py-3 bg-green-900/20 border border-green-500/30 rounded-lg">
          <CheckCircle2 size={20} className="text-green-400 flex-shrink-0" aria-hidden="true" />
          <div className="flex-1">
            <p className="text-green-400 font-semibold text-sm">{appliedCode}</p>
            <p className="text-dark-400 text-xs">Đã áp dụng</p>
          </div>
          <button
            onClick={onRemove}
            className="text-dark-400 hover:text-red-400 transition-colors text-xs"
          >
            Xóa
          </button>
        </div>
      )}

      {/* Saved vouchers */}
      {savedPromotions.length > 0 && !appliedCode && (
        <div>
          <p className="text-dark-400 text-xs font-medium uppercase tracking-wider mb-2">Voucher của bạn</p>
          <div className="space-y-2 max-h-48 overflow-y-auto pr-1">
            {savedPromotions.map((promo) => (
              <button
                key={promo.id}
                type="button"
                disabled={loading}
                onClick={() => {
                  setError('');
                  void onApply(promo.code).catch((e: unknown) => {
                    const err = e as { message?: string };
                    setError(err?.message || 'Mã voucher không hợp lệ');
                  });
                }}
                className="w-full text-left p-3 rounded-lg border border-dark-700 hover:border-primary-500 bg-dark-800 hover:bg-primary-600/10 transition-all group disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <div className="flex items-center justify-between mb-1">
                  <span className="text-primary-400 font-bold text-sm group-hover:text-primary-300">{promo.code}</span>
                  <span className="text-xs text-green-400 font-semibold">
                    {promo.discountType === 'PERCENT'
                      ? `Giảm ${promo.discountValue}%`
                      : `Giảm ${formatCurrency(promo.discountValue)}`}
                  </span>
                </div>
                <p className="text-dark-400 text-xs line-clamp-1">{promo.name}</p>
                {promo.expiresAt && (
                  <p className="text-dark-500 text-xs mt-0.5">
                    HSD: {new Date(promo.expiresAt).toLocaleDateString('vi-VN')}
                  </p>
                )}
              </button>
            ))}
          </div>
        </div>
      )}
    </div>
  );
};

export default VoucherBox;
