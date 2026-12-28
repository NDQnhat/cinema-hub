import React, { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { Search, X } from 'lucide-react';
import movieService from '../../services/movieService';
import genreService from '../../services/genreService';
import type { Genre, Movie } from '../../types';
import MovieGrid from '../../components/movie/MovieGrid';
import MovieSearchBar from '../../components/movie/MovieSearchBar';
import { PageLoading } from '../../components/common/Loading';
import Select from '../../components/common/Select';
import Button from '../../components/common/Button';

const SearchPage: React.FC = () => {
  const [searchParams, setSearchParams] = useSearchParams();
  const [movies, setMovies] = useState<Movie[]>([]);
  const [loading, setLoading] = useState(false);
  const [keyword, setKeyword] = useState(searchParams.get('keyword') || '');
  const [genreId, setGenreId] = useState('');
  const [country, setCountry] = useState('');
  const [genres, setGenres] = useState<Genre[]>([]);
  const [countryOptions, setCountryOptions] = useState<Array<{ value: string; label: string }>>([]);

  const search = async (kw: string, g: string, c: string) => {
    setLoading(true);
    try {
      const res = await movieService.searchMovies({ keyword: kw, genreId: g ? Number(g) : undefined, country: c });
      setMovies(Array.isArray(res) ? res : []);
    } catch { setMovies([]); }
    finally { setLoading(false); }
  };

  useEffect(() => {
    let cancelled = false;
    const kw = searchParams.get('keyword') || '';
    const timer = window.setTimeout(() => {
      if (cancelled) return;
      setKeyword(kw);
      if (kw) void search(kw, genreId, country);
    }, 0);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [searchParams]);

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
    return () => {
      cancelled = true;
    };
  }, []);

  const handleSearch = (kw: string) => {
    setKeyword(kw);
    setSearchParams(kw ? { keyword: kw } : {});
    search(kw, genreId, country);
  };

  const handleFilter = (g: string, c: string) => {
    setGenreId(g); setCountry(c);
    search(keyword, g, c);
  };

  const handleReset = () => { setGenreId(''); setCountry(''); setKeyword(''); setMovies([]); setSearchParams({}); };

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <h1 className="text-3xl font-bold text-white mb-8 inline-flex items-center gap-3">
        <Search size={30} className="text-primary-400" aria-hidden="true" />
        Tìm kiếm phim
      </h1>
      <div className="glass-card p-5 sm:p-6 mb-8">
        <MovieSearchBar onSearch={handleSearch} placeholder="Nhập tên phim, đạo diễn, diễn viên..." initialValue={keyword} />
        <div className="flex flex-wrap gap-3 mt-4">
          <Select
            placeholder="Thể loại"
            value={genreId}
            onChange={(e) => handleFilter(e.target.value, country)}
            options={genres.map((genre) => ({ value: genre.id, label: genre.name }))}
            className="w-36"
          />
          <Select
            placeholder="Quốc gia"
            value={country}
            onChange={(e) => handleFilter(genreId, e.target.value)}
            options={countryOptions}
            className="w-36"
          />
          {(genreId || country || keyword) && (
            <Button variant="ghost" size="sm" onClick={handleReset} className="text-dark-400" leftIcon={<X size={15} aria-hidden="true" />}>Xóa bộ lọc</Button>
          )}
        </div>
      </div>

      {loading ? <PageLoading /> : (
        <>
          {keyword && <p className="text-dark-400 text-sm mb-4">Kết quả tìm kiếm cho: <span className="text-white font-semibold">"{keyword}"</span> — {movies.length} phim</p>}
          <MovieGrid movies={movies} />
        </>
      )}
    </div>
  );
};

export default SearchPage;
