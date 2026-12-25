import React from 'react';
import type { Seat } from '../../types';
import SeatItem from './SeatItem';

interface SeatMapProps {
  seats: Seat[];
  selectedSeats: Seat[];
  onToggle: (seat: Seat) => void;
}

const SeatMap: React.FC<SeatMapProps> = ({ seats, selectedSeats, onToggle }) => {
  // Group seats by row
  const rows: Record<string, Seat[]> = {};
  seats.forEach((seat) => {
    if (!rows[seat.row]) rows[seat.row] = [];
    rows[seat.row].push(seat);
  });

  // Sort rows alphabetically, sort seats within row by column
  const sortedRows = Object.keys(rows).sort();

  const isSelected = (seat: Seat) => selectedSeats.some((s) => s.id === seat.id);

  return (
    <div className="select-none bg-dark-900 border border-dark-700 rounded-lg p-5 sm:p-8">
      <div className="w-full max-w-xl mx-auto mb-12 text-center relative">
        <div className="w-full h-2 bg-gradient-to-r from-primary-600/10 via-primary-500 to-primary-600/10 rounded-full shadow-[0_0_25px_rgba(237,21,21,0.5)]" />
        <div className="text-dark-400 text-[10px] tracking-[0.35em] uppercase mt-3 font-bold">Màn hình chiếu phim</div>
      </div>

      {/* Seat grid */}
      <div className="space-y-2.5 overflow-x-auto pb-2">
        {sortedRows.map((row) => (
          <div key={row} className="flex items-center gap-2.5 min-w-fit mx-auto w-fit">
            {/* Row label */}
            <span className="w-6 text-center text-xs font-bold text-dark-400 flex-shrink-0">{row}</span>

            {/* Seats */}
            <div className="flex gap-1.5">
              {rows[row]
                .sort((a, b) => a.column - b.column)
                .map((seat) => (
                  <SeatItem
                    key={seat.id}
                    seat={seat}
                    isSelected={isSelected(seat)}
                    onToggle={onToggle}
                  />
                ))}
            </div>

            {/* Row label right */}
            <span className="w-6 text-center text-xs font-bold text-dark-400 flex-shrink-0">{row}</span>
          </div>
        ))}
      </div>

      {/* Legend */}
      <div className="flex flex-wrap justify-center gap-x-6 gap-y-3 mt-10 text-xs text-dark-300">
        {[
          { cls: 'seat-empty', label: 'Trống' },
          { cls: 'seat-selected', label: 'Đang chọn' },
          { cls: 'seat-booked', label: 'Đã đặt' },
          { cls: 'seat-held', label: 'Đang giữ' },
          { cls: 'seat-vip', label: 'VIP' },
          { cls: 'seat-couple', label: 'Đôi' },
        ].map(({ cls, label }) => (
          <div key={label} className="flex items-center gap-1.5">
            <div className={`w-5 h-5 rounded ${cls} border`} />
            <span>{label}</span>
          </div>
        ))}
      </div>
    </div>
  );
};

export default SeatMap;
