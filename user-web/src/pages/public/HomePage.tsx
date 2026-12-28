import React, { useEffect, useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { ArrowRight, CalendarDays, Clapperboard, Film, MapPin, Newspaper, Star, Ticket } from 'lucide-react';
import movieService from '../../services/movieService';
import newsService from '../../services/newsService';
import cinemaService from '../../services/cinemaService';
import genreService from '../../services/genreService';
import type { Movie, News, Cinema, Genre } from '../../types';
import MovieCard from '../../components/movie/MovieCard';
import NewsCard from '../../components/news/NewsCard';
import CinemaCard from '../../components/cinema/CinemaCard';
import CityFilter from '../../components/cinema/CityFilter';
import { SectionLoading } from '../../components/common/Loading';
import { getImageUrl, formatDuration, getGenreLabel } from '../../utils/cn';

const HomePage: React.FC = () => {
  const navigate = useNavigate();
  const [featured, setFeatured] = useState<Movie[]>([]);
  const [nowShowing, setNowShowing] = useState<Movie[]>([]);
  const [comingSoon, setComingSoon] = useState<Movie[]>([]);
  const [genreMovies, setGenreMovies] = useState<Movie[]>([]);
  const [genres, setGenres] = useState<Genre[]>([]);
  const [selectedGenreId, setSelectedGenreId] = useState('');
  const [news, setNews] = useState<News[]>([]);
  const [cinemas, setCinemas] = useState<Cinema[]>([]);
  const [citySuggestions, setCitySuggestions] = useState<string[]>([]);
  const [heroIndex, setHeroIndex] = useState(0);
  const [loadingCinemas, setLoadingCinemas] = useState(false);
  const [loadingNowShowing, setLoadingNowShowing] = useState(true);
  const [loadingComingSoon, setLoadingComingSoon] = useState(true);
  const [loadingGenreMovies, setLoadingGenreMovies] = useState(false);

  // Loaders
  useEffect(() => {
    let cancelled = false;
    movieService.getFeatured()
      .then((d) => { if (!cancelled) setFeatured(Array.isArray(d) ? d.slice(0, 5) : []); })
      .catch(() => {});
    movieService.getNowShowing()
      .then((d) => { if (!cancelled) setNowShowing(Array.isArray(d) ? d.slice(0, 12) : []); })
      .catch(() => { if (!cancelled) setNowShowing([]); })
      .finally(() => { if (!cancelled) setLoadingNowShowing(false); });
    movieService.getComingSoon()
      .then((d) => { if (!cancelled) setComingSoon(Array.isArray(d) ? d.slice(0, 8) : []); })
      .catch(() => { if (!cancelled) setComingSoon([]); })
      .finally(() => { if (!cancelled) setLoadingComingSoon(false); });
    newsService.getNews({ size: 6 })
      .then((d) => { if (!cancelled) setNews(Array.isArray(d) ? d.slice(0, 6) : []); })
      .catch(() => {});
    genreService.getGenres()
      .then((d) => { if (!cancelled) setGenres(Array.isArray(d) ? d : []); })
      .catch(() => { if (!cancelled) setGenres([]); });
    cinemaService.getCinemas()
      .then((d) => { if (!cancelled) setCitySuggestions(uniqueCities(Array.isArray(d) ? d : [])); })
      .catch(() => { if (!cancelled) setCitySuggestions([]); });
    return () => { cancelled = true; };
  }, []);

  // Hero auto-advance
  useEffect(() => {
    if (featured.length <= 1) return;
    const t = setInterval(() => setHeroIndex((i) => (i + 1) % featured.length), 5000);
    return () => clearInterval(t);
  }, [featured.length]);

  // Genre movies
  useEffect(() => {
    if (!selectedGenreId) {
      const timer = window.setTimeout(() => setGenreMovies(nowShowing.slice(0, 8)), 0);
      return () => window.clearTimeout(timer);
    }
    let active = true;
    const timer = window.setTimeout(() => {
      if (!active) return;
      setLoadingGenreMovies(true);
      movieService.getMoviesByGenre(Number(selectedGenreId))
        .then((d) => { if (active) setGenreMovies(Array.isArray(d) ? d.slice(0, 8) : []); })
        .catch(() => { if (active) setGenreMovies([]); })
        .finally(() => { if (active) setLoadingGenreMovies(false); });
    }, 0);
    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [selectedGenreId, nowShowing]);

  const handleCitySearch = async (city: string) => {
    setLoadingCinemas(true);
    try {
      const data = await cinemaService.getCinemasByCity(city);
      setCinemas(Array.isArray(data) ? data.slice(0, 6) : []);
    } catch { setCinemas([]); }
    finally { setLoadingCinemas(false); }
  };

  const handleNearbySearch = () => {
    if (!navigator.geolocation) { alert('Trình duyệt không hỗ trợ vị trí.'); return; }
    setLoadingCinemas(true);
    navigator.geolocation.getCurrentPosition(async (pos) => {
      try {
        const data = await cinemaService.getNearbyCinemas(pos.coords.latitude, pos.coords.longitude);
        setCinemas(Array.isArray(data) ? data.slice(0, 6) : []);
      } catch { setCinemas([]); }
      finally { setLoadingCinemas(false); }
    }, () => { setLoadingCinemas(false); });
  };

  const hero = featured[heroIndex];

  return (
    <div className="min-h-screen">
      {/* ── Hero Banner ── */}
      <section className="relative h-[85vh] min-h-[500px] overflow-hidden">
        {hero ? (
          <>
            <img
              key={hero.id}
              src={getImageUrl(hero.bannerUrl || hero.posterUrl)}
              alt={hero.title}
              className="absolute inset-0 w-full h-full object-cover animate-fade-in"
            />
            <div className="absolute inset-0 hero-gradient" />
            <div className="absolute inset-0 bg-gradient-to-t from-dark-950 via-transparent to-transparent" />

            <div className="relative h-full flex items-center">
              <div className="max-w-7xl mx-auto px-6 lg:px-8 pb-20">
                <div className="max-w-xl animate-slide-up">
                  <div className="flex items-center gap-3 mb-4">
                    <span className="text-xs px-3 py-1 rounded-full bg-primary-600 text-white font-semibold">Đang chiếu</span>
                    {hero.ageRating && <span className="text-xs px-2 py-1 rounded bg-orange-600/80 text-white font-bold">{hero.ageRating}</span>}
                  </div>
                  <h1 className="text-4xl md:text-5xl font-black text-white leading-tight mb-3 text-shadow">
                    {hero.title}
                  </h1>
                  <div className="flex items-center gap-4 text-dark-300 text-sm mb-4">
                    <span>{getGenreLabel(hero.genre)}</span>
                    <span>•</span>
                    <span>{formatDuration(hero.duration)}</span>
                    {hero.rating && (
                      <>
                        <span>•</span>
                        <span className="flex items-center gap-1 text-cinema-gold">
                          <Star size={16} fill="currentColor" aria-hidden="true" />
                          {hero.rating.toFixed(1)}
                        </span>
                      </>
                    )}
                  </div>
                  {hero.description && (
                    <p className="text-dark-300 text-sm leading-relaxed line-clamp-3 mb-6">{hero.description}</p>
                  )}
                  <div className="flex gap-3">
                    <button
                      onClick={() => navigate(`/movies/${hero.id}`)}
                      className="btn-primary inline-flex items-center gap-2 text-base px-6 py-3 rounded-xl"
                      id={`hero-book-btn-${hero.id}`}
                    >
                      <Ticket size={18} aria-hidden="true" />
                      Đặt vé ngay
                    </button>
                    <button
                      onClick={() => navigate(`/movies/${hero.id}`)}
                      className="btn-secondary text-base px-6 py-3 rounded-xl"
                    >
                      Xem chi tiết
                    </button>
                  </div>
                </div>
              </div>
            </div>

            {/* Dots */}
            {featured.length > 1 && (
              <div className="absolute bottom-8 left-1/2 -translate-x-1/2 flex gap-2">
                {featured.map((_, i) => (
                  <button
                    key={i}
                    onClick={() => setHeroIndex(i)}
                    className={`rounded-full transition-all ${i === heroIndex ? 'w-8 h-2 bg-primary-500' : 'w-2 h-2 bg-white/40 hover:bg-white/60'}`}
                  />
                ))}
              </div>
            )}
          </>
        ) : (
          <div className="absolute inset-0 bg-gradient-to-br from-dark-900 to-dark-950 flex items-center justify-center">
            <div className="text-center">
              <div className="w-16 h-16 bg-primary-600/20 rounded-2xl flex items-center justify-center mx-auto mb-4">
                <Clapperboard size={32} className="text-primary-400" aria-hidden="true" />
              </div>
              <h1 className="text-4xl font-black text-white mb-3">Cinema Hub</h1>
              <p className="text-dark-400">Đặt vé xem phim nhanh chóng & tiện lợi</p>
              <button onClick={() => navigate('/movies')} className="btn-primary mt-6 px-8 py-3 rounded-xl text-base">
                Khám phá phim
              </button>
            </div>
          </div>
        )}
      </section>

      {/* ── Now Showing ── */}
      <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16">
        <div className="flex items-center justify-between mb-8">
          <h2 className="section-title flex items-center gap-3"><Film size={26} className="text-primary-400" aria-hidden="true" />Phim đang chiếu</h2>
          <Link to="/movies" className="inline-flex items-center gap-1.5 text-primary-400 hover:text-primary-300 text-sm font-medium transition-colors">Xem tất cả <ArrowRight size={16} aria-hidden="true" /></Link>
        </div>
        {loadingNowShowing ? (
          <SectionLoading />
        ) : nowShowing.length === 0 ? (
          <div className="rounded-lg border border-white/10 bg-dark-900/70 p-8 text-center text-dark-300">
            Hiện chưa có phim đang chiếu.
          </div>
        ) : (
          <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4">
            {nowShowing.map((m) => <MovieCard key={m.id} movie={m} />)}
          </div>
        )}
      </section>

      {/* ── Coming Soon ── */}
      <section className="bg-dark-900/50 py-16">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-center justify-between mb-8">
            <h2 className="section-title flex items-center gap-3"><CalendarDays size={26} className="text-primary-400" aria-hidden="true" />Phim sắp chiếu</h2>
            <Link to="/movies/coming-soon" className="inline-flex items-center gap-1.5 text-primary-400 hover:text-primary-300 text-sm font-medium transition-colors">Xem tất cả <ArrowRight size={16} aria-hidden="true" /></Link>
          </div>
          {loadingComingSoon ? (
            <SectionLoading />
          ) : comingSoon.length === 0 ? (
            <div className="rounded-lg border border-white/10 bg-dark-950/40 p-8 text-center text-dark-300">
              Hiện chưa có phim sắp chiếu.
            </div>
          ) : (
            <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-8 gap-4">
              {comingSoon.map((m) => <MovieCard key={m.id} movie={m} showBookBtn={false} />)}
            </div>
          )}
        </div>
      </section>

      {/* ── By Genre ── */}
      <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16">
        <h2 className="section-title mb-6 flex items-center gap-3"><Clapperboard size={26} className="text-primary-400" aria-hidden="true" />Phim theo thể loại</h2>
        <div className="flex gap-2 overflow-x-auto pb-3 mb-6">
          {[{ id: 0, name: 'Tất cả' }, ...genres].map((g) => (
            <button
              key={g.id}
              onClick={() => setSelectedGenreId(g.id ? String(g.id) : '')}
              className={`flex-shrink-0 px-4 py-2 rounded-full text-sm font-medium transition-all ${
                selectedGenreId === (g.id ? String(g.id) : '')
                  ? 'bg-primary-600 text-white'
                  : 'bg-dark-800 text-dark-300 hover:bg-dark-700 hover:text-white border border-dark-700'
              }`}
            >
              {g.name}
            </button>
          ))}
        </div>
        {loadingGenreMovies ? <SectionLoading /> : genreMovies.length === 0 ? (
          <div className="rounded-lg border border-white/10 bg-dark-900/70 p-8 text-center text-dark-300">
            Không có phim phù hợp.
          </div>
        ) : (
          <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-8 gap-4">
            {genreMovies.map((m) => <MovieCard key={m.id} movie={m} />)}
          </div>
        )}
      </section>

      {/* ── Find Cinema ── */}
      <section className="bg-dark-900/50 py-16">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-center justify-between mb-8">
            <h2 className="section-title flex items-center gap-3"><MapPin size={26} className="text-primary-400" aria-hidden="true" />Tìm rạp gần bạn</h2>
            <Link to="/cinemas" className="inline-flex items-center gap-1.5 text-primary-400 hover:text-primary-300 text-sm font-medium transition-colors">Tất cả rạp <ArrowRight size={16} aria-hidden="true" /></Link>
          </div>
          <div className="max-w-lg mb-8">
            <CityFilter onCitySearch={handleCitySearch} onNearbySearch={handleNearbySearch} loading={loadingCinemas} suggestions={citySuggestions} />
          </div>
          {loadingCinemas ? <SectionLoading /> : cinemas.length > 0 ? (
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
              {cinemas.map((c) => <CinemaCard key={c.id} cinema={c} />)}
            </div>
          ) : null}
        </div>
      </section>

      {/* ── Latest News ── */}
      {news.length > 0 && (
        <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16">
          <div className="flex items-center justify-between mb-8">
            <h2 className="section-title flex items-center gap-3"><Newspaper size={26} className="text-primary-400" aria-hidden="true" />Tin tức mới nhất</h2>
            <Link to="/news" className="inline-flex items-center gap-1.5 text-primary-400 hover:text-primary-300 text-sm font-medium transition-colors">Xem tất cả <ArrowRight size={16} aria-hidden="true" /></Link>
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
            {news.map((n) => <NewsCard key={n.id} news={n} />)}
          </div>
        </section>
      )}
    </div>
  );
};

const uniqueCities = (cinemas: Cinema[]) =>
  Array.from(new Set(cinemas.map((cinema) => cinema.city).filter(Boolean))).sort((a, b) => a.localeCompare(b, 'vi'));

export default HomePage;
