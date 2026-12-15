import React from 'react';
import { Minus, Plus } from 'lucide-react';
import type { Combo } from '../../types';
import { formatCurrency, getImageUrl } from '../../utils/cn';

interface ComboCardProps {
  combo: Combo;
  quantity: number;
  onIncrease: () => void;
  onDecrease: () => void;
}

const ComboCard: React.FC<ComboCardProps> = ({ combo, quantity, onIncrease, onDecrease }) => (
  <div className="glass-card p-4 flex gap-4 items-center">
    <img
      src={getImageUrl(combo.imageUrl)}
      alt={combo.name}
      className="w-16 h-16 rounded-lg object-cover flex-shrink-0 bg-dark-700"
    />
    <div className="flex-1 min-w-0">
      <h4 className="text-white font-semibold text-sm">{combo.name}</h4>
      {combo.description && (
        <p className="text-dark-400 text-xs mt-0.5 line-clamp-2">{combo.description}</p>
      )}
      <p className="text-primary-400 font-bold mt-1">{formatCurrency(combo.price)}</p>
    </div>
    {/* Quantity control */}
    <div className="flex items-center gap-2 flex-shrink-0">
      <button
        onClick={onDecrease}
        disabled={quantity <= 0}
        className="w-7 h-7 rounded-full border border-dark-600 flex items-center justify-center text-dark-300 hover:border-primary-500 hover:text-white transition-all disabled:opacity-30 disabled:cursor-not-allowed"
        aria-label="Giảm"
      >
        <Minus size={12} strokeWidth={2.5} aria-hidden="true" />
      </button>
      <span className="w-6 text-center text-white font-bold text-sm">{quantity}</span>
      <button
        onClick={onIncrease}
        className="w-7 h-7 rounded-full border border-dark-600 flex items-center justify-center text-dark-300 hover:border-primary-500 hover:text-white transition-all"
        aria-label="Tăng"
      >
        <Plus size={12} strokeWidth={2.5} aria-hidden="true" />
      </button>
    </div>
  </div>
);

export default ComboCard;
