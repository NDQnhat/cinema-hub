import React, { useState, useEffect } from 'react';
import { useSearchParams } from 'react-router-dom';
import { Building2, CalendarDays, Film } from 'lucide-react';
import showtimeService from '../../services/showtimeService';
import movieService from '../../services/movieService';
import cinemaService from '../../services/cinemaService';
import type { Showtime, Movie, Cinema } from '../../types';
import DateSelector from '../../components/showtime/DateSelector';
import ShowtimeList from '../../components/showtime/ShowtimeList';
import { SectionLoading } from '../../components/common/Loading';
import Select from '../../components/common/Select';
import { format } from 'date-fns';

const ShowtimesPage: React.FC = () => {
  const [searchParams] = useSearchParams();
  const [mode, setMode] = useState<'movie' | 'cinema'>(searchParams.get('cinemaId') ? 'cinema' : 'movie');
  const [selectedDate, setSelectedDate] = useState(format(new Date(), 'yyyy-MM-dd'));
  const [movies, setMovies] = useState<Movie[]>([]);
  const [cinemas, setCinemas] = useState<Cinema[]>([]);
  const [selectedMovieId, setSelectedMovieId] = useState(searchParams.get('movieId') || '');
  const [selectedCinemaId, setSelectedCinemaId] = useState(searchParams.get('cinemaId') || '');
  const [showtimes, setShowtimes] = useState<Showtime[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    movieService.getNowShowing().then((d) => setMovies(Array.isArray(d) ? d : [])).catch(() => {});
    cinemaService.getCinemas().then((d) => setCinemas(Array.isArray(d) ? d : [])).catch(() => {});
  }, []);

  useEffect(() => {
    const fetch = async () => {
      setLoading(true);
      try {
        let data: Showtime[] = [];
        if (mode === 'movie' && selectedMovieId) {
          data = await showtimeService.getShowtimesByMovie(Number(selectedMovieId), selectedDate);
        } else if (mode === 'cinema' && selectedCinemaId) {
          data = await showtimeService.getShowtimesByCinema(Number(selectedCinemaId), selectedDate);
        }
        setShowtimes(Array.isArray(data) ? data : []);
      } catch { setShowtimes([]); }
      finally { setLoading(false); }
    };
    fetch();
  }, [mode, selectedMovieId, selectedCinemaId, selectedDate]);

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <h1 className="text-3xl font-bold text-white mb-8 inline-flex items-center gap-3">
        <CalendarDays size={30} className="text-primary-400" aria-hidden="true" />
        Lịch chiếu phim
      </h1>

      <div className="flex gap-2 mb-6">
        {(['movie', 'cinema'] as const).map((m) => {
          const Icon = m === 'movie' ? Film : Building2;
          return (
            <button key={m} onClick={() => setMode(m)} className={`inline-flex items-center gap-2 px-5 py-2.5 rounded-xl font-semibold text-sm transition-all ${mode === m ? 'bg-primary-600 text-white shadow-lg shadow-primary-950/30' : 'bg-dark-800 text-dark-300 hover:bg-dark-700 hover:text-white'}`}>
              <Icon size={16} aria-hidden="true" />
              {m === 'movie' ? 'Theo phim' : 'Theo rạp'}
            </button>
          );
        })}
      </div>

      <div className="glass-card p-4 flex flex-wrap gap-4 mb-6">
        {mode === 'movie' ? (
          <Select
            placeholder="Chọn phim..."
            value={selectedMovieId}
            onChange={(e) => setSelectedMovieId(e.target.value)}
            options={movies.map((m) => ({ value: m.id, label: m.title }))}
            className="flex-1 min-w-48"
          />
        ) : (
          <Select
            placeholder="Chọn rạp..."
            value={selectedCinemaId}
            onChange={(e) => setSelectedCinemaId(e.target.value)}
            options={cinemas.map((c) => ({ value: c.id, label: c.name }))}
            className="flex-1 min-w-48"
          />
        )}
      </div>

      <div className="mb-6">
        <DateSelector selectedDate={selectedDate} onSelect={setSelectedDate} />
      </div>

      {loading ? <SectionLoading /> : (
        <ShowtimeList showtimes={showtimes} groupByCinema={mode === 'movie'} />
      )}
    </div>
  );
};

export default ShowtimesPage;
