import React, { useEffect, useMemo, useRef, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { Building2, CalendarDays, Clock, Film, LayoutGrid, MapPin } from 'lucide-react';
import { format, parseISO } from 'date-fns';
import showtimeService from '../../services/showtimeService';
import movieService from '../../services/movieService';
import cinemaService from '../../services/cinemaService';
import type { Cinema, Movie, Showtime } from '../../types';
import DateSelector from '../../components/showtime/DateSelector';
import ShowtimeCard from '../../components/showtime/ShowtimeCard';
import { SectionLoading } from '../../components/common/Loading';
import EmptyState from '../../components/common/EmptyState';
import Select from '../../components/common/Select';
import { formatDuration, getAgeRatingLabel, getGenreLabel, getImageUrl } from '../../utils/cn';

type ViewMode = 'all' | 'movie' | 'cinema';

const LAST_CINEMA_STORAGE_KEY = 'cinema_hub_selected_cinema_id';

interface CinemaScheduleGroup {
  cinemaId: number;
  cinemaName: string;
  showtimes: Showtime[];
}

interface MovieScheduleGroup {
  movieId: number;
  movie?: Movie;
  title: string;
  posterUrl?: string;
  duration?: number;
  cinemas: CinemaScheduleGroup[];
}

function getInitialMode(params: URLSearchParams): ViewMode {
  if (params.get('movieId')) return 'movie';
  if (params.get('cinemaId')) return 'cinema';
  return 'all';
}

function formatShortDate(dateStr: string): string {
  try {
    return format(parseISO(dateStr), 'dd/MM/yyyy');
  } catch {
    return dateStr;
  }
}

function groupShowtimesByMovie(showtimes: Showtime[], moviesById: Map<number, Movie>): MovieScheduleGroup[] {
  const movieMap = new Map<number, MovieScheduleGroup>();
  const sorted = [...showtimes].sort((a, b) => a.startTime.localeCompare(b.startTime));

  for (const st of sorted) {
    let movieGroup = movieMap.get(st.movieId);
    if (!movieGroup) {
      const movie = moviesById.get(st.movieId);
      movieGroup = {
        movieId: st.movieId,
        movie,
        title: movie?.title || st.movieTitle || `Phim #${st.movieId}`,
        posterUrl: movie?.posterUrl || st.moviePoster,
        duration: movie?.duration || st.movieDuration,
        cinemas: [],
      };
      movieMap.set(st.movieId, movieGroup);
    }

    let cinemaGroup = movieGroup.cinemas.find((c) => c.cinemaId === st.cinemaId);
    if (!cinemaGroup) {
      cinemaGroup = {
        cinemaId: st.cinemaId,
        cinemaName: st.cinemaName || `Rạp #${st.cinemaId}`,
        showtimes: [],
      };
      movieGroup.cinemas.push(cinemaGroup);
    }
    cinemaGroup.showtimes.push(st);
  }

  return Array.from(movieMap.values());
}

const ShowtimesPage: React.FC = () => {
  const [searchParams] = useSearchParams();
  const [mode, setMode] = useState<ViewMode>(() => getInitialMode(searchParams));
  const [selectedDate, setSelectedDate] = useState(() => format(new Date(), 'yyyy-MM-dd'));
  const [movies, setMovies] = useState<Movie[]>([]);
  const [cinemas, setCinemas] = useState<Cinema[]>([]);
  const [selectedMovieId, setSelectedMovieId] = useState(searchParams.get('movieId') || '');
  const [selectedCinemaId, setSelectedCinemaId] = useState(() => {
    const fromUrl = searchParams.get('cinemaId');
    if (fromUrl) return fromUrl;
    try {
      return localStorage.getItem(LAST_CINEMA_STORAGE_KEY) || '';
    } catch {
      return '';
    }
  });
  const [showtimes, setShowtimes] = useState<Showtime[]>([]);
  const [allUpcomingDates, setAllUpcomingDates] = useState<string[]>([]);
  const [movieAvailableDates, setMovieAvailableDates] = useState<string[]>([]);
  const [catalogLoaded, setCatalogLoaded] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const autoJumpedInitialRef = useRef(false);
  const autoJumpedMovieRef = useRef<string>('');

  const moviesById = useMemo(() => {
    const map = new Map<number, Movie>();
    for (const m of movies) map.set(m.id, m);
    return map;
  }, [movies]);

  useEffect(() => {
    let active = true;
    const loadCatalog = async () => {
      try {
        const [movieList, cinemaList] = await Promise.all([
          movieService.getNowShowing().catch(() => []),
          cinemaService.getCinemas().catch(() => []),
        ]);
        if (!active) return;

        const safeMovies = Array.isArray(movieList) ? movieList : [];
        const safeCinemas = Array.isArray(cinemaList) ? cinemaList : [];
        setMovies(safeMovies);
        setCinemas(safeCinemas);

        if (safeMovies.length > 0 && !selectedMovieId) {
          setSelectedMovieId(String(safeMovies[0].id));
        }
        if (safeCinemas.length > 0) {
          const validSaved = safeCinemas.some((c) => String(c.id) === selectedCinemaId);
          if (!selectedCinemaId || !validSaved) {
            setSelectedCinemaId(String(safeCinemas[0].id));
          }
        }

        const dateArrays = await Promise.all(
          safeMovies.map((m) => showtimeService.getShowtimeDates(m.id).catch(() => []))
        );
        if (!active) return;
        const uniqueDates = Array.from(new Set(dateArrays.flat())).sort();
        setAllUpcomingDates(uniqueDates);

        // If today has no showtimes anywhere, jump once to the nearest upcoming date.
        if (
          mode === 'all' &&
          !autoJumpedInitialRef.current &&
          uniqueDates.length > 0 &&
          !uniqueDates.includes(selectedDate)
        ) {
          autoJumpedInitialRef.current = true;
          setSelectedDate(uniqueDates[0]);
        }
      } finally {
        if (active) setCatalogLoaded(true);
      }
    };
    loadCatalog();
    return () => {
      active = false;
    };
    // Run once on initial mount to load catalog and discover upcoming dates.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const selectedDateRef = useRef(selectedDate);
  useEffect(() => {
    selectedDateRef.current = selectedDate;
  }, [selectedDate]);

  useEffect(() => {
    if (mode !== 'movie' || !selectedMovieId) return;
    let active = true;
    showtimeService
      .getShowtimeDates(Number(selectedMovieId))
      .then((dates) => {
        if (!active) return;
        const sorted = [...dates].sort();
        setMovieAvailableDates(sorted);
        if (
          sorted.length > 0 &&
          autoJumpedMovieRef.current !== selectedMovieId &&
          !sorted.includes(selectedDateRef.current)
        ) {
          autoJumpedMovieRef.current = selectedMovieId;
          setSelectedDate(sorted[0]);
        }
      })
      .catch(() => {
        if (active) setMovieAvailableDates([]);
      });
    return () => {
      active = false;
    };
  }, [mode, selectedMovieId]);

  useEffect(() => {
    if (!catalogLoaded) return;
    let active = true;

    const loadShowtimes = async () => {
      setLoading(true);
      setError(null);
      try {
        let data: Showtime[] = [];
        if (mode === 'all') {
          if (cinemas.length > 0) {
            const results = await Promise.all(
              cinemas.map((c) => showtimeService.getShowtimesByCinema(c.id, selectedDate).catch(() => []))
            );
            const dedup = new Map<number, Showtime>();
            for (const list of results) {
              for (const st of list) dedup.set(st.id, st);
            }
            data = Array.from(dedup.values());
          }
        } else if (mode === 'movie' && selectedMovieId) {
          data = await showtimeService.getShowtimesByMovie(Number(selectedMovieId), selectedDate);
        } else if (mode === 'cinema' && selectedCinemaId) {
          data = await showtimeService.getShowtimesByCinema(Number(selectedCinemaId), selectedDate);
        }
        if (active) setShowtimes(Array.isArray(data) ? data : []);
      } catch {
        if (active) {
          setShowtimes([]);
          setError('Không thể tải lịch chiếu. Vui lòng thử lại.');
        }
      } finally {
        if (active) setLoading(false);
      }
    };

    loadShowtimes();
    return () => {
      active = false;
    };
  }, [catalogLoaded, mode, cinemas, selectedMovieId, selectedCinemaId, selectedDate]);

  const handleCinemaChange = (value: string) => {
    setSelectedCinemaId(value);
    try {
      localStorage.setItem(LAST_CINEMA_STORAGE_KEY, value);
    } catch {
      // Ignore storage errors (private mode / quota).
    }
  };

  const handleMovieChange = (value: string) => {
    autoJumpedMovieRef.current = '';
    setSelectedMovieId(value);
  };

  const highlightedDates = useMemo(() => {
    const source = mode === 'movie' ? movieAvailableDates : allUpcomingDates;
    return new Set(source);
  }, [mode, movieAvailableDates, allUpcomingDates]);

  const nextAvailableDate = useMemo(() => {
    const source = mode === 'movie' ? movieAvailableDates : allUpcomingDates;
    if (!source.length) return undefined;
    return source.find((d) => d > selectedDate) || source[0];
  }, [mode, movieAvailableDates, allUpcomingDates, selectedDate]);

  const groupedMovies = useMemo(
    () => groupShowtimesByMovie(showtimes, moviesById),
    [showtimes, moviesById]
  );

  const tabs: Array<{ key: ViewMode; label: string; icon: React.ComponentType<{ size?: number; className?: string }> }> = [
    { key: 'all', label: 'Tất cả suất chiếu', icon: LayoutGrid },
    { key: 'movie', label: 'Theo phim', icon: Film },
    { key: 'cinema', label: 'Theo rạp', icon: Building2 },
  ];

  const selectedCinema = cinemas.find((c) => String(c.id) === selectedCinemaId);

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-4 mb-6">
        <div>
          <h1 className="text-3xl font-bold text-white inline-flex items-center gap-3">
            <CalendarDays size={30} className="text-primary-400" aria-hidden="true" />
            Lịch chiếu phim
          </h1>
          <p className="text-dark-400 text-sm mt-1">
            Chọn suất chiếu để chuyển thẳng tới sơ đồ ghế. Các ngày có dấu chấm là có lịch chiếu.
          </p>
        </div>
        {!loading && groupedMovies.length > 0 && (
          <div className="text-sm text-dark-300">
            <span className="text-white font-semibold">{groupedMovies.length}</span> phim ·{' '}
            <span className="text-white font-semibold">{showtimes.length}</span> suất chiếu ngày{' '}
            <span className="text-primary-400 font-medium">{formatShortDate(selectedDate)}</span>
          </div>
        )}
      </div>

      <div className="flex flex-wrap gap-2 mb-5">
        {tabs.map((tab) => {
          const Icon = tab.icon;
          const active = mode === tab.key;
          return (
            <button
              key={tab.key}
              type="button"
              onClick={() => setMode(tab.key)}
              className={`inline-flex items-center gap-2 px-5 py-2.5 rounded-xl font-semibold text-sm transition-all ${
                active
                  ? 'bg-primary-600 text-white shadow-lg shadow-primary-950/30'
                  : 'bg-dark-800 text-dark-300 hover:bg-dark-700 hover:text-white'
              }`}
            >
              <Icon size={16} aria-hidden="true" />
              {tab.label}
            </button>
          );
        })}
      </div>

      {mode !== 'all' && (
        <div className="glass-card p-4 flex flex-wrap gap-4 mb-5">
          {mode === 'movie' ? (
            <Select
              label="Chọn phim"
              placeholder="Chọn phim..."
              value={selectedMovieId}
              onChange={(e) => handleMovieChange(e.target.value)}
              options={movies.map((m) => ({ value: String(m.id), label: m.title }))}
              className="flex-1 min-w-56"
            />
          ) : (
            <Select
              label="Chọn rạp"
              placeholder="Chọn rạp..."
              value={selectedCinemaId}
              onChange={(e) => handleCinemaChange(e.target.value)}
              options={cinemas.map((c) => ({ value: String(c.id), label: `${c.name} — ${c.city}` }))}
              className="flex-1 min-w-56"
            />
          )}
        </div>
      )}

      <div className="mb-6">
        <DateSelector
          selectedDate={selectedDate}
          highlightedDates={highlightedDates}
          onSelect={setSelectedDate}
        />
      </div>

      {error ? (
        <EmptyState title="Lỗi tải dữ liệu" description={error} />
      ) : loading ? (
        <SectionLoading />
      ) : groupedMovies.length === 0 ? (
        <EmptyState
          title={`Không có suất chiếu ngày ${formatShortDate(selectedDate)}`}
          description={
            nextAvailableDate && nextAvailableDate !== selectedDate
              ? `Không có lịch chiếu phù hợp trong ngày đã chọn. Ngày gần nhất có suất chiếu là ${formatShortDate(nextAvailableDate)}.`
              : 'Hiện chưa có suất chiếu nào sắp diễn ra cho bộ lọc này.'
          }
          action={
            nextAvailableDate && nextAvailableDate !== selectedDate ? (
              <button
                type="button"
                onClick={() => setSelectedDate(nextAvailableDate)}
                className="px-5 py-2.5 rounded-xl bg-primary-600 hover:bg-primary-500 text-white text-sm font-semibold transition-colors"
              >
                Xem lịch ngày {formatShortDate(nextAvailableDate)}
              </button>
            ) : undefined
          }
        />
      ) : (
        <div className="space-y-4">
          {mode === 'cinema' && selectedCinema && (
            <div className="flex items-center gap-2 text-sm text-dark-300 px-1">
              <MapPin size={15} className="text-primary-400 flex-shrink-0" aria-hidden="true" />
              <span>
                <span className="text-white font-medium">{selectedCinema.name}</span> — {selectedCinema.address}
              </span>
            </div>
          )}

          <div className="grid grid-cols-1 lg:grid-cols-2 gap-5">
            {groupedMovies.map((group) => (
              <article key={group.movieId} className="glass-card p-4 sm:p-5 flex gap-4 h-full">
                <Link
                  to={`/movies/${group.movieId}`}
                  className="w-24 sm:w-28 flex-shrink-0 overflow-hidden rounded-xl bg-dark-800 border border-dark-700 hover:border-primary-500/60 transition-colors self-start"
                >
                  <img
                    src={getImageUrl(group.posterUrl)}
                    alt={group.title}
                    className="w-full aspect-[2/3] object-cover"
                    loading="lazy"
                  />
                </Link>

                <div className="flex-1 min-w-0 flex flex-col">
                  <div className="flex flex-wrap items-center gap-2 mb-1.5">
                    <Link
                      to={`/movies/${group.movieId}`}
                      className="text-lg font-bold text-white hover:text-primary-400 transition-colors line-clamp-2"
                    >
                      {group.title}
                    </Link>
                    {group.movie?.ageRating && (
                      <span className="px-2 py-0.5 text-xs font-semibold rounded-md bg-primary-600/20 text-primary-300 border border-primary-500/30 flex-shrink-0">
                        {getAgeRatingLabel(group.movie.ageRating)}
                      </span>
                    )}
                  </div>

                  <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-dark-400 mb-3">
                    {group.duration ? (
                      <span className="inline-flex items-center gap-1">
                        <Clock size={13} aria-hidden="true" />
                        {formatDuration(group.duration)}
                      </span>
                    ) : null}
                    {group.movie?.genre && <span>{getGenreLabel(group.movie.genre)}</span>}
                    {group.movie?.country && <span>{group.movie.country}</span>}
                  </div>

                  <div className="space-y-2.5 mt-auto">
                    {group.cinemas.map((cinemaGroup) => (
                      <div key={cinemaGroup.cinemaId}>
                        <h3 className="text-xs font-semibold text-dark-200 mb-1.5 inline-flex items-center gap-1.5">
                          <MapPin size={13} className="text-primary-400" aria-hidden="true" />
                          {cinemaGroup.cinemaName}
                        </h3>
                        <div className="flex flex-wrap gap-2">
                          {cinemaGroup.showtimes.map((st) => (
                            <ShowtimeCard key={st.id} showtime={st} />
                          ))}
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              </article>
            ))}
          </div>
        </div>
      )}
    </div>
  );
};

export default ShowtimesPage;
