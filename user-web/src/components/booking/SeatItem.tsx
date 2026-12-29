import React from 'react';
import { Heart } from 'lucide-react';
import type { Seat } from '../../types';
import { cn } from '../../utils/cn';

interface SeatItemProps {
  seat: Seat;
  isSelected: boolean;
  onToggle: (seat: Seat) => void;
}

const SeatItem: React.FC<SeatItemProps> = ({ seat, isSelected, onToggle }) => {
  const isDisabled =
    seat.status === 'BOOKED' ||
    seat.status === 'UNAVAILABLE' ||
    seat.status === 'MAINTENANCE' ||
    seat.status === 'HELD';

  const handleClick = () => {
    if (!isDisabled) onToggle(seat);
  };

  const getClasses = () => {
    if (isDisabled) {
      if (seat.status === 'HELD') return 'seat-held';
      return 'seat-booked';
    }
    if (isSelected) {
      if (seat.type === 'VIP') return 'seat-vip-selected';
      return 'seat-selected';
    }
    if (seat.type === 'VIP') return 'seat-vip';
    if (seat.type === 'COUPLE') return 'seat-couple';
    return 'seat-empty';
  };

  return (
    <button
      onClick={handleClick}
      disabled={isDisabled}
      title={`${seat.seatNumber} - ${seat.type} - ${seat.status}`}
      className={cn(
        'h-9 rounded-md text-[11px] font-bold flex items-center justify-center transition-all duration-200 ease-in-out border',
        seat.type === 'COUPLE' ? 'w-[4.5rem]' : 'w-9',
        getClasses()
      )}
      aria-label={`Ghế ${seat.seatNumber}`}
    >
      {seat.type === 'COUPLE' ? (
        <span className="text-xs inline-flex items-center gap-1">
          <Heart size={12} className="fill-current" aria-hidden="true" />
          {seat.seatNumber}
        </span>
      ) : (
        <span>{seat.column}</span>
      )}
    </button>
  );
};

export default SeatItem;
