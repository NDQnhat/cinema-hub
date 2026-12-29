import React, { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { Clapperboard, MapPin } from 'lucide-react';
import cinemaService from '../../services/cinemaService';
import showtimeService from '../../services/showtimeService';
import type { Cinema, Showtime } from '../../types';
import DateSelector from '../../components/showtime/DateSelector';
import ShowtimeList from '../../components/showtime/ShowtimeList';
import { PageLoading } from '../../components/common/Loading';
import ErrorState from '../../components/common/ErrorState';
import { getImageUrl } from '../../utils/cn';
import { format } from 'date-fns';

const CinemaDetailPage: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const [cinema, setCinema] = useState<Cinema | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [selectedDate, setSelectedDate] = useState(format(new Date(), 'yyyy-MM-dd'));
  const [showtimes, setShowtimes] = useState<Showtime[]>([]);
  const [showtimesLoading, setShowtimesLoading] = useState(false);

  useEffect(() => {
    if (!id) return;
    let cancelled = false;
    const timer = window.setTimeout(() => {
      if (cancelled) return;
      setLoading(true);
      setError('');
      cinemaService.getCinemaById(Number(id))
        .then((c) => { if (!cancelled) setCinema(c); })
        .catch(() => { if (!cancelled) setError('Không tìm thấy rạp'); })
        .finally(() => { if (!cancelled) setLoading(false); });
    }, 0);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [id]);

  useEffect(() => {
    if (!id || !selectedDate) return;
    let active = true;
    const timer = window.setTimeout(() => {
      if (!active) return;
      setShowtimesLoading(true);
      showtimeService.getShowtimesByCinema(Number(id), selectedDate)
        .then((d) => { if (active) setShowtimes(Array.isArray(d) ? d : []); })
        .catch(() => { if (active) setShowtimes([]); })
        .finally(() => { if (active) setShowtimesLoading(false); });
    }, 0);
    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [id, selectedDate]);

  if (loading) return <PageLoading />;
  if (error || !cinema) return <ErrorState description={error || 'Không tìm thấy rạp'} onRetry={() => window.location.reload()} />;

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      {/* Cinema info */}
      <div className="glass-card overflow-hidden mb-8">
        {cinema.imageUrl && (
          <div className="h-56 overflow-hidden">
            <img src={getImageUrl(cinema.imageUrl)} alt={cinema.name} className="w-full h-full object-cover" />
          </div>
        )}
        <div className="p-6">
          <div className="flex items-start justify-between gap-4">
            <div>
              <h1 className="text-2xl font-bold text-white mb-2">{cinema.name}</h1>
              <p className="text-dark-300 flex items-center gap-2">
                <MapPin size={16} className="text-primary-400 flex-shrink-0" aria-hidden="true" />
                {cinema.address}, {cinema.city}
              </p>
              {cinema.phone && <p className="text-dark-400 text-sm mt-1">📞 {cinema.phone}</p>}
              {cinema.description && <p className="text-dark-400 text-sm mt-3">{cinema.description}</p>}
            </div>
            <span className={`text-xs px-3 py-1.5 rounded-full font-semibold flex-shrink-0 ${cinema.isActive ? 'bg-green-500/20 text-green-400 border border-green-500/30' : 'bg-dark-700 text-dark-400'}`}>
              {cinema.isActive ? 'Đang hoạt động' : 'Tạm đóng'}
            </span>
          </div>
          {cinema.amenities && cinema.amenities.length > 0 && (
            <div className="mt-4 flex flex-wrap gap-2">
              {cinema.amenities.map((a) => (
                <span key={a} className="text-xs px-2 py-1 rounded-full bg-dark-800 text-dark-300 border border-dark-700">{a}</span>
              ))}
            </div>
          )}
        </div>
      </div>

      {/* Showtimes */}
      <h2 className="text-xl font-bold text-white mb-4 inline-flex items-center gap-2"><Clapperboard size={22} className="text-primary-400" aria-hidden="true" />Lịch chiếu</h2>
      <div className="mb-4">
        <DateSelector selectedDate={selectedDate} onSelect={setSelectedDate} />
      </div>
      {showtimesLoading ? (
        <div className="text-dark-400 text-center py-8">Đang tải lịch chiếu...</div>
      ) : (
        <ShowtimeList showtimes={showtimes} groupByCinema={false} />
      )}
    </div>
  );
};

export default CinemaDetailPage;
