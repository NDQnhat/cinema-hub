import React, { useEffect, useState } from 'react';
import { useParams, useNavigate, useSearchParams } from 'react-router-dom';
import { ArrowLeft, MessageSquare } from 'lucide-react';
import reviewService from '../../services/reviewService';
import bookingService from '../../services/bookingService';
import movieService from '../../services/movieService';
import useUIStore from '../../stores/uiStore';
import type { Movie } from '../../types';
import ReviewForm from '../../components/user/ReviewForm';
import { PageLoading } from '../../components/common/Loading';
import { extractError } from '../../utils/cn';

const CreateReviewPage: React.FC = () => {
  const { movieId } = useParams<{ movieId: string }>();
  const [searchParams] = useSearchParams();
  const bookingIdParam = searchParams.get('bookingId');
  const navigate = useNavigate();
  const { showSuccess, showError } = useUIStore();
  const [movie, setMovie] = useState<Movie | null>(null);
  const [resolvedBookingId, setResolvedBookingId] = useState<number | undefined>(() =>
    bookingIdParam ? Number(bookingIdParam) : undefined
  );
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (!movieId) return;
    let cancelled = false;
    const numId = Number(movieId);
    const load = async () => {
      setLoadError(null);
      try {
        if (bookingIdParam) {
          const parsedBookingId = Number(bookingIdParam);
          if (!Number.isFinite(parsedBookingId) || parsedBookingId <= 0) {
            if (!cancelled) setLoadError('Mã đặt vé không hợp lệ.');
            return;
          }
          const booking = await bookingService.getBookingById(parsedBookingId);
          if (!cancelled) setResolvedBookingId(booking.id);
          const targetMovieId = booking.movieId || numId;
          const m = await movieService.getMovieById(targetMovieId);
          if (!cancelled) setMovie(m);
        } else {
          if (!cancelled) setResolvedBookingId(undefined);
          if (!Number.isFinite(numId) || numId <= 0) {
            if (!cancelled) setLoadError('Mã phim không hợp lệ.');
            return;
          }
          const m = await movieService.getMovieById(numId);
          if (!cancelled) setMovie(m);
        }
      } catch (err) {
        if (!cancelled) setLoadError(extractError(err) || 'Không thể tải thông tin phim để đánh giá.');
      } finally {
        if (!cancelled) setLoading(false);
      }
    };
    void load();
    return () => { cancelled = true; };
  }, [movieId, bookingIdParam]);

  const handleSubmit = async (rating: number, comment: string) => {
    if (!movieId || loadError) return;
    setSubmitting(true);
    try {
      await reviewService.createReview({
        movieId: movie?.id || Number(movieId),
        bookingId: resolvedBookingId,
        rating,
        comment,
      });
      showSuccess('Cảm ơn bạn đã đánh giá!');
      navigate('/my-bookings');
    } catch (err) {
      showError(extractError(err));
      throw err;
    } finally {
      setSubmitting(false);
    }
  };

  if (loading) return <PageLoading />;

  return (
    <div className="max-w-xl mx-auto px-4 sm:px-6 py-8">
      <button
        onClick={() => navigate(-1)}
        className="text-dark-400 hover:text-white text-sm mb-6 flex items-center gap-1 transition-colors"
      >
        <ArrowLeft size={16} aria-hidden="true" /> Quay lại
      </button>

      <div className="glass-card p-6">
        <h1 className="text-2xl font-bold text-white mb-6 inline-flex items-center gap-2"><MessageSquare size={24} className="text-primary-400" aria-hidden="true" />Đánh giá phim</h1>
        {loadError ? (
          <div className="rounded-xl border border-red-500/30 bg-red-500/10 px-4 py-3 text-sm text-red-300">
            {loadError}
          </div>
        ) : (
          <ReviewForm
            movieId={movie?.id || Number(movieId)}
            movieTitle={movie?.title}
            onSubmit={handleSubmit}
            loading={submitting}
          />
        )}
      </div>
    </div>
  );
};

export default CreateReviewPage;
