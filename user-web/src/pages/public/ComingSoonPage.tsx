import React, { useEffect, useState } from 'react';
import { CalendarDays } from 'lucide-react';
import movieService from '../../services/movieService';
import type { Movie } from '../../types';
import MovieGrid from '../../components/movie/MovieGrid';
import { PageLoading } from '../../components/common/Loading';
import ErrorState from '../../components/common/ErrorState';

const ComingSoonPage: React.FC = () => {
  const [movies, setMovies] = useState<Movie[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const load = async () => {
    setLoading(true); setError('');
    try {
      const data = await movieService.getComingSoon();
      setMovies(Array.isArray(data) ? data : []);
    } catch { setError('Không thể tải phim sắp chiếu'); }
    finally { setLoading(false); }
  };

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void load();
    }, 0);
    return () => window.clearTimeout(timer);
  }, []);

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <h1 className="text-3xl font-bold text-white mb-8 inline-flex items-center gap-3">
        <CalendarDays size={30} className="text-primary-400" aria-hidden="true" />
        Phim sắp chiếu
      </h1>
      {loading ? <PageLoading /> : error ? <ErrorState description={error} onRetry={load} /> : (
        <MovieGrid movies={movies} showBookBtn={false} />
      )}
    </div>
  );
};

export default ComingSoonPage;
