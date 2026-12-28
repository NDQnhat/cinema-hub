import React, { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { Clapperboard, MessageSquare, Play, Star, Ticket } from 'lucide-react';
import movieService from '../../services/movieService';
import showtimeService from '../../services/showtimeService';
import reviewService from '../../services/reviewService';
import useAuthStore from '../../stores/authStore';
import type { Movie, Showtime, Review } from '../../types';
import { PageLoading } from '../../components/common/Loading';
import ErrorState from '../../components/common/ErrorState';
import DateSelector from '../../components/showtime/DateSelector';
import ShowtimeList from '../../components/showtime/ShowtimeList';
import TrailerModal from '../../components/movie/TrailerModal';
import { formatDuration, getGenreLabel, getAgeRatingLabel, getImageUrl } from '../../utils/cn';
import { format } from 'date-fns';

const StarRating: React.FC<{ rating: number; count?: number }> = ({ rating, count }) => (
  <div className="flex items-center gap-2">
    <div className="flex gap-0.5">
      {[1, 2, 3, 4, 5].map((s) => (
        <Star key={s} size={16} className={s <= Math.round(rating) ? 'text-cinema-gold fill-current' : 'text-dark-600'} aria-hidden="true" />
      ))}
    </div>
    <span className="text-cinema-gold font-bold">{rating.toFixed(1)}</span>
    {count !== undefined && <span className="text-dark-400 text-sm">({count} đánh giá)</span>}
  </div>
);

const MovieDetailPage: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { isAuthenticated } = useAuthStore();

  const [movie, setMovie] = useState<Movie | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [trailerOpen, setTrailerOpen] = useState(false);
  const [selectedDate, setSelectedDate] = useState(format(new Date(), 'yyyy-MM-dd'));
  const [datesReady, setDatesReady] = useState(false);
  const [availableDates, setAvailableDates] = useState<string[]>([]);
  const [showtimes, setShowtimes] = useState<Showtime[]>([]);
  const [showtimesLoading, setShowtimesLoading] = useState(false);
  const [reviews, setReviews] = useState<Review[]>([]);

  useEffect(() => {
    if (!id) return;
    let cancelled = false;
    const timer = window.setTimeout(() => {
      if (cancelled) return;
      setLoading(true);
      setDatesReady(false);
      Promise.all([
        movieService.getMovieById(Number(id)),
        showtimeService.getShowtimeDates(Number(id)),
        reviewService.getMovieReviews(Number(id)),
      ]).then(([m, dates, revs]) => {
        if (cancelled) return;
        setMovie(m);
        const datesArr = Array.isArray(dates) ? dates : [];
        setAvailableDates(datesArr);
        if (datesArr.length > 0) setSelectedDate(datesArr[0]);
        setReviews(Array.isArray(revs) ? revs : []);
        setDatesReady(true);
      }).catch(() => { if (!cancelled) setError('Không thể tải thông tin phim'); })
        .finally(() => { if (!cancelled) setLoading(false); });
    }, 0);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [id]);

  useEffect(() => {
    if (!id || !selectedDate || !datesReady) return;
    let cancelled = false;
    const timer = window.setTimeout(() => {
      if (cancelled) return;
      setShowtimesLoading(true);
      showtimeService.getShowtimesByMovie(Number(id), selectedDate)
        .then((d) => { if (!cancelled) setShowtimes(Array.isArray(d) ? d : []); })
        .catch(() => { if (!cancelled) setShowtimes([]); })
        .finally(() => { if (!cancelled) setShowtimesLoading(false); });
    }, 0);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [id, selectedDate, datesReady]);

  if (loading) return <PageLoading />;
  if (error || !movie) return <ErrorState description={error || 'Không tìm thấy phim'} onRetry={() => window.location.reload()} />;

  return (
    <div className="min-h-screen">
      {/* Banner */}
      <div className="relative h-80 md:h-96 overflow-hidden">
        <img src={getImageUrl(movie.bannerUrl || movie.posterUrl)} alt={movie.title} className="w-full h-full object-cover" />
        <div className="absolute inset-0 bg-gradient-to-t from-dark-950 via-dark-950/60 to-transparent" />
      </div>

      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 -mt-32 relative z-10 pb-16">
        <div className="flex flex-col md:flex-row gap-8">
          {/* Poster */}
          <div className="flex-shrink-0">
            <img
              src={getImageUrl(movie.posterUrl)}
              alt={movie.title}
              className="w-48 md:w-56 rounded-2xl shadow-2xl border-2 border-white/10 mx-auto md:mx-0"
            />
          </div>

          {/* Info */}
          <div className="flex-1 pt-4">
            <div className="flex flex-wrap items-center gap-2 mb-3">
              {movie.status === 'NOW_SHOWING' && (
                <span className="text-xs px-2 py-1 rounded-full bg-green-500/20 text-green-400 border border-green-500/30 font-semibold">Đang chiếu</span>
              )}
              {movie.ageRating && (
                <span className="text-xs px-2 py-1 rounded bg-orange-600 text-white font-bold">{movie.ageRating}</span>
              )}
            </div>
            <h1 className="text-3xl md:text-4xl font-black text-white mb-2">{movie.title}</h1>
            {movie.originalTitle && <p className="text-dark-400 italic mb-3">{movie.originalTitle}</p>}

            {movie.rating != null && movie.rating > 0 && <StarRating rating={movie.rating} count={movie.ratingCount} />}

            <div className="grid grid-cols-2 gap-3 mt-5 text-sm">
              {[
                { label: 'Thể loại', value: getGenreLabel(movie.genre) },
                { label: 'Thời lượng', value: formatDuration(movie.duration) },
                { label: 'Quốc gia', value: movie.country },
                { label: 'Năm', value: movie.year?.toString() },
                { label: 'Đạo diễn', value: movie.director },
                { label: 'Độ tuổi', value: getAgeRatingLabel(movie.ageRating) },
              ].filter((i) => i.value).map((item) => (
                <div key={item.label}>
                  <span className="text-dark-400">{item.label}: </span>
                  <span className="text-white font-medium">{item.value}</span>
                </div>
              ))}
            </div>

            {movie.cast && (
              <div className="mt-3 text-sm">
                <span className="text-dark-400">Diễn viên: </span>
                <span className="text-white">{movie.cast}</span>
              </div>
            )}

            {movie.description && (
              <p className="mt-4 text-dark-300 text-sm leading-relaxed">{movie.description}</p>
            )}

            <div className="flex flex-wrap gap-3 mt-6">
              {movie.status === 'NOW_SHOWING' && (
                <button
                  onClick={() => {
                    if (!isAuthenticated) navigate('/login', { state: { from: { pathname: `/movies/${movie.id}` } } });
                    else document.getElementById('showtimes-section')?.scrollIntoView({ behavior: 'smooth' });
                  }}
                  className="btn-primary px-8 py-3 rounded-xl text-base"
                  id={`book-btn-${movie.id}`}
                >
                  <span className="inline-flex items-center gap-2"><Ticket size={18} aria-hidden="true" />Đặt vé ngay</span>
                </button>
              )}
              {movie.trailerUrl && (
                <button onClick={() => setTrailerOpen(true)} className="btn-secondary px-6 py-3 rounded-xl text-base">
                  <span className="inline-flex items-center gap-2"><Play size={18} aria-hidden="true" />Xem trailer</span>
                </button>
              )}
            </div>
          </div>
        </div>

        {/* Showtimes */}
        {movie.status === 'NOW_SHOWING' && (
          <section id="showtimes-section" className="mt-12">
            <h2 className="text-2xl font-bold text-white mb-6 inline-flex items-center gap-2"><Clapperboard size={24} className="text-primary-400" aria-hidden="true" />Lịch chiếu</h2>
            <div className="mb-4">
              <DateSelector selectedDate={selectedDate} availableDates={availableDates.length > 0 ? availableDates : undefined} onSelect={setSelectedDate} />
            </div>
            {showtimesLoading ? (
              <div className="text-dark-400 py-8 text-center">Đang tải lịch chiếu...</div>
            ) : (
              <ShowtimeList showtimes={showtimes} groupByCinema />
            )}
          </section>
        )}

        {/* Reviews */}
        <section className="mt-12">
          <div className="flex items-center justify-between mb-6">
            <h2 className="text-2xl font-bold text-white inline-flex items-center gap-2"><MessageSquare size={24} className="text-primary-400" aria-hidden="true" />Đánh giá</h2>
            {isAuthenticated && (
              <button
                onClick={() => navigate(`/reviews/create/${movie.id}`)}
                className="btn-secondary text-sm px-4 py-2 rounded-lg"
              >
                + Viết đánh giá
              </button>
            )}
          </div>
          {reviews.length === 0 ? (
            <p className="text-dark-400 text-center py-8">Chưa có đánh giá nào. Hãy là người đầu tiên!</p>
          ) : (
            <div className="space-y-4">
              {reviews.slice(0, 10).map((r) => (
                <div key={r.id} className="glass-card p-4">
                  <div className="flex items-center gap-3 mb-2">
                    <div className="w-8 h-8 rounded-full bg-primary-600 flex items-center justify-center text-xs font-bold text-white">
                      {r.userName?.charAt(0).toUpperCase() || 'U'}
                    </div>
                    <div>
                      <p className="text-white text-sm font-semibold">{r.userName || 'Ẩn danh'}</p>
                      <StarRating rating={r.rating} />
                    </div>
                  </div>
                  <p className="text-dark-300 text-sm">{r.comment}</p>
                </div>
              ))}
            </div>
          )}
        </section>
      </div>

      <TrailerModal isOpen={trailerOpen} onClose={() => setTrailerOpen(false)} trailerUrl={movie.trailerUrl} title={movie.title} />
    </div>
  );
};

export default MovieDetailPage;
