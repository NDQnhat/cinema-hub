import React from 'react';
import { MapPin } from 'lucide-react';
import type { Showtime } from '../../types';
import ShowtimeCard from './ShowtimeCard';
import EmptyState from '../common/EmptyState';

interface ShowtimeListProps {
  showtimes: Showtime[];
  groupByCinema?: boolean;
}

interface CinemaGroup {
  cinemaId: number;
  cinemaName: string;
  showtimes: Showtime[];
}

const ShowtimeList: React.FC<ShowtimeListProps> = ({ showtimes, groupByCinema = true }) => {
  if (!showtimes.length) {
    return (
      <EmptyState
        title="Không có suất chiếu"
        description="Không có suất chiếu nào cho ngày này. Vui lòng chọn ngày khác."
      />
    );
  }

  if (!groupByCinema) {
    return (
      <div className="flex flex-wrap gap-2">
        {showtimes.map((st) => (
          <ShowtimeCard key={st.id} showtime={st} />
        ))}
      </div>
    );
  }

  // Group by cinema
  const groups: CinemaGroup[] = [];
  showtimes.forEach((st) => {
    const existing = groups.find((g) => g.cinemaId === st.cinemaId);
    if (existing) {
      existing.showtimes.push(st);
    } else {
      groups.push({
        cinemaId: st.cinemaId,
        cinemaName: st.cinemaName || `Rạp #${st.cinemaId}`,
        showtimes: [st],
      });
    }
  });

  return (
    <div className="space-y-4">
      {groups.map((group) => (
        <div key={group.cinemaId} className="glass-card p-4">
          <h4 className="text-white font-semibold mb-3 flex items-center gap-2">
            <MapPin size={16} className="text-primary-400" aria-hidden="true" />
            {group.cinemaName}
          </h4>
          <div className="flex flex-wrap gap-2">
            {group.showtimes.map((st) => (
              <ShowtimeCard key={st.id} showtime={st} />
            ))}
          </div>
        </div>
      ))}
    </div>
  );
};

export default ShowtimeList;
