import React, { useState, useEffect, useCallback } from 'react';
import { useSearchParams } from 'react-router-dom';
import movieService from '../../services/movieService';
import genreService from '../../services/genreService';
import type { Genre, Movie } from '../../types';
import MovieGrid from '../../components/movie/MovieGrid';
import MovieFilter from '../../components/movie/MovieFilter';
import MovieSearchBar from '../../components/movie/MovieSearchBar';
import Pagination from '../../components/common/Pagination';
import { PageLoading } from '../../components/common/Loading';
import ErrorState from '../../components/common/ErrorState';

interface Filters { status?: string; genreId?: string; country?: string; year?: string; sortBy?: string; }

const PAGE_SIZE = 24;

const MoviesPage: React.FC = () => {
  const [searchParams] = useSearchParams();
  const activeVoucher = searchParams.get('voucher');
  const [movies, setMovies] = useState<Movie[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [keyword, setKeyword] = useState('');
  const [filters, setFilters] = useState<Filters>({});
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [genres, setGenres] = useState<Genre[]>([]);
  const [countryOptions, setCountryOptions] = useState<Array<{ value: string; label: string }>>([]);

  useEffect(() => {
    let cancelled = false;
    genreService.getGenres()
      .then((d) => { if (!cancelled) setGenres(Array.isArray(d) ? d : []); })
      .catch(() => { if (!cancelled) setGenres([]); });
    movieService.getMovies({ size: 100 })
      .then((res) => {
        if (cancelled) return;
        const source = Array.isArray(res) ? res : res.content || [];
        setCountryOptions(
          Array.from(new Set(source.map((movie) => movie.country).filter(Boolean) as string[]))
            .sort((a, b) => a.localeCompare(b, 'vi'))
            .map((country) => ({ value: country, label: country }))
        );
      })
      .catch(() => { if (!cancelled) setCountryOptions([]); });
    return () => { cancelled = true; };
  }, []);

  const load = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      let data: Movie[];
      let serverPaged = false;

      if (keyword || filters.country || filters.genreId) {
        const res = await movieService.searchMovies({
          keyword: keyword || undefined,
          genreId: filters.genreId ? Number(filters.genreId) : undefined,
          country: filters.country || undefined,
          size: 100,
        });
        data = Array.isArray(res) ? res : [];
      } else if (filters.sortBy?.startsWith('duration')) {
        const res = await movieService.sortByDuration(filters.sortBy === 'duration_asc' ? 'asc' : 'desc');
        data = Array.isArray(res) ? res : [];
      } else if (filters.sortBy === 'newest' || filters.sortBy === 'rating') {
        const res = await movieService.getMovies({ status: filters.status as never, page: 0, size: 100 });
        data = Array.isArray(res) ? res : res.content || [];
      } else {
        const res = await movieService.getMovies({ status: filters.status as never, page: page - 1, size: PAGE_SIZE });
        if (Array.isArray(res)) {
          data = res;
        } else {
          data = res.content || [];
          setTotalPages(Math.max(1, res.totalPages || 1));
          serverPaged = true;
        }
      }

      if (!serverPaged) {
        let filtered = [...data];
        if (filters.status) {
          filtered = filtered.filter((m) => m.status === filters.status);
        }
        if (filters.country) {
          filtered = filtered.filter((m) => m.country === filters.country);
        }
        if (filters.sortBy === 'duration_asc') {
          filtered.sort((a, b) => (a.duration || 0) - (b.duration || 0));
        } else if (filters.sortBy === 'duration_desc') {
          filtered.sort((a, b) => (b.duration || 0) - (a.duration || 0));
        } else if (filters.sortBy === 'rating') {
          filtered.sort((a, b) => (b.rating || 0) - (a.rating || 0));
        } else if (filters.sortBy === 'newest') {
          filtered.sort((a, b) => {
            const ta = a.releaseDate ? Date.parse(a.releaseDate) : 0;
            const tb = b.releaseDate ? Date.parse(b.releaseDate) : 0;
            return (Number.isNaN(tb) ? 0 : tb) - (Number.isNaN(ta) ? 0 : ta);
          });
        }
        const computedTotalPages = Math.max(1, Math.ceil(filtered.length / PAGE_SIZE));
        setTotalPages(computedTotalPages);
        const start = (page - 1) * PAGE_SIZE;
        data = filtered.slice(start, start + PAGE_SIZE);
      }

      setMovies(data);
    } catch { setError('Không thể tải danh sách phim'); }
    finally { setLoading(false); }
  }, [keyword, filters, page]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void load();
    }, 0);
    return () => window.clearTimeout(timer);
  }, [load]);

  const handleFilterChange = (key: string, value: string) => {
    setFilters((f) => ({ ...f, [key]: value || undefined }));
    setPage(1);
  };

  const handleReset = () => { setFilters({}); setKeyword(''); setPage(1); };

  if (loading && !movies.length) return <PageLoading />;

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <h1 className="text-3xl font-bold text-white mb-6">Danh sách phim</h1>
      {activeVoucher && (
        <div className="mb-4 rounded-xl border border-primary-500/30 bg-primary-500/10 px-4 py-3 text-sm text-primary-200">
          Bạn đang chọn voucher <span className="font-bold text-white">{activeVoucher}</span> — chọn phim và suất chiếu để áp dụng ở bước thanh toán.
        </div>
      )}
      <div className="flex flex-col gap-4 mb-6">
        <MovieSearchBar onSearch={(kw) => { setKeyword(kw); setPage(1); }} placeholder="Tìm kiếm phim..." />
        <MovieFilter
          filters={filters}
          onChange={handleFilterChange}
          onReset={handleReset}
          genreOptions={genres.map((genre) => ({ value: genre.id, label: genre.name }))}
          countryOptions={countryOptions}
        />
      </div>
      {error ? <ErrorState description={error} onRetry={load} /> : (
        <>
          {loading && <div className="text-center py-4 text-dark-400 text-sm">Đang cập nhật...</div>}
          <MovieGrid movies={movies} />
          <Pagination page={page} totalPages={totalPages} onPageChange={setPage} />
        </>
      )}
    </div>
  );
};

export default MoviesPage;
