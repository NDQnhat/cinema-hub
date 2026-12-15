import React from 'react';
import { useNavigate } from 'react-router-dom';
import { CalendarDays, MapPin, Navigation } from 'lucide-react';
import type { Cinema } from '../../types';
import Button from '../common/Button';

interface CinemaCardProps {
  cinema: Cinema;
}

const CinemaCard: React.FC<CinemaCardProps> = ({ cinema }) => {
  const navigate = useNavigate();

  return (
    <div className="glass-card p-5 card-hover">
      <div className="flex items-start gap-4">
        <div className="w-12 h-12 rounded-2xl bg-primary-600/20 border border-primary-500/30 flex items-center justify-center flex-shrink-0">
          <MapPin size={24} className="text-primary-400" aria-hidden="true" />
        </div>
        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-2 mb-1">
            <h3 className="text-white font-semibold truncate">{cinema.name}</h3>
            <span className={`flex-shrink-0 text-xs px-2 py-1 rounded-full ${cinema.isActive ? 'bg-green-500/20 text-green-400' : 'bg-dark-600 text-dark-400'}`}>
              {cinema.isActive ? 'Hoạt động' : 'Tạm đóng'}
            </span>
          </div>
          <p className="text-dark-400 text-sm line-clamp-2">{cinema.address}</p>
          <p className="text-dark-500 text-xs mt-1">{cinema.city}</p>
          {cinema.distance !== undefined && (
            <p className="text-primary-400 text-xs mt-1 inline-flex items-center gap-1">
              <Navigation size={13} aria-hidden="true" />
              {cinema.distance.toFixed(1)} km
            </p>
          )}
        </div>
      </div>
      <div className="flex gap-2 mt-4">
        <Button
          variant="secondary"
          size="sm"
          className="flex-1 text-xs"
          leftIcon={<MapPin size={14} aria-hidden="true" />}
          onClick={() => navigate(`/cinemas/${cinema.id}`)}
        >
          Xem chi tiết
        </Button>
        <Button
          variant="primary"
          size="sm"
          className="flex-1 text-xs"
          leftIcon={<CalendarDays size={14} aria-hidden="true" />}
          onClick={() => navigate(`/showtimes?cinemaId=${cinema.id}`)}
        >
          Lịch chiếu
        </Button>
      </div>
    </div>
  );
};

export default CinemaCard;
