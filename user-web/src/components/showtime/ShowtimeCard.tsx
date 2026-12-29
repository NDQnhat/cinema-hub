import React from 'react';
import { useNavigate } from 'react-router-dom';
import type { Showtime } from '../../types';
import { formatCurrency, formatTime } from '../../utils/cn';

interface ShowtimeCardProps {
  showtime: Showtime;
  onClick?: () => void;
}

const ShowtimeCard: React.FC<ShowtimeCardProps> = ({ showtime, onClick }) => {
  const navigate = useNavigate();
  const [mountTimeMs] = React.useState(() => Date.now());

  const handleClick = () => {
    if (onClick) {
      onClick();
    } else {
      navigate(`/booking/${showtime.id}/seats`);
    }
  };

  const startMs = showtime.startTime ? new Date(showtime.startTime).getTime() : NaN;
  const isPast = !Number.isNaN(startMs) && startMs <= mountTimeMs;
  const isDisabled =
    showtime.status === 'CANCELLED' ||
    showtime.status === 'FULL' ||
    showtime.status === 'ENDED' ||
    showtime.status === 'ONGOING' ||
    isPast;

  return (
    <button
      onClick={handleClick}
      disabled={isDisabled}
      className={`flex flex-col items-center px-4 py-3 rounded-xl border transition-all text-center min-w-[100px] ${
        isDisabled
          ? 'border-dark-700 bg-dark-800/50 text-dark-500 cursor-not-allowed opacity-60'
          : 'border-dark-600 bg-dark-800 text-white hover:border-primary-500 hover:bg-primary-600/10 hover:text-primary-300 active:scale-95'
      }`}
    >
      <span className="text-lg font-bold">{formatTime(showtime.startTime)}</span>
      {showtime.format && (
        <span className="text-xs text-primary-400 font-medium">{showtime.format}</span>
      )}
      <span className="text-xs text-dark-400 mt-0.5">
        {showtime.status === 'FULL' ? 'Hết ghế' : formatCurrency(showtime.basePrice)}
      </span>
      {showtime.availableSeats !== undefined && showtime.status !== 'FULL' && (
        <span className="text-xs text-dark-500">{showtime.availableSeats} ghế trống</span>
      )}
    </button>
  );
};

export default ShowtimeCard;
