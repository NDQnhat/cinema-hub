import React, { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { Building2 } from 'lucide-react';
import cinemaService from '../../services/cinemaService';
import type { Cinema } from '../../types';
import CinemaList from '../../components/cinema/CinemaList';
import CityFilter from '../../components/cinema/CityFilter';
import { PageLoading } from '../../components/common/Loading';
import ErrorState from '../../components/common/ErrorState';

const CinemasPage: React.FC = () => {
  const { city: cityParam } = useParams<{ city?: string }>();
  const [cinemas, setCinemas] = useState<Cinema[]>([]);
  const [citySuggestions, setCitySuggestions] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const load = async (city?: string) => {
    setLoading(true); setError('');
    try {
      const data = city
        ? await cinemaService.getCinemasByCity(city)
        : await cinemaService.getCinemas();
      setCinemas(Array.isArray(data) ? data : []);
      if (!city) setCitySuggestions(uniqueCities(Array.isArray(data) ? data : []));
    } catch { setError('Không thể tải danh sách rạp'); }
    finally { setLoading(false); }
  };

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void load(cityParam ? decodeURIComponent(cityParam) : undefined);
    }, 0);
    return () => window.clearTimeout(timer);
  }, [cityParam]);

  const handleNearby = () => {
    if (!navigator.geolocation) return;
    setLoading(true);
    navigator.geolocation.getCurrentPosition(async (pos) => {
      try {
        const data = await cinemaService.getNearbyCinemas(pos.coords.latitude, pos.coords.longitude);
        setCinemas(Array.isArray(data) ? data : []);
      } catch { setCinemas([]); }
      finally { setLoading(false); }
    }, () => setLoading(false));
  };

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <h1 className="text-3xl font-bold text-white mb-8 inline-flex items-center gap-3">
        <Building2 size={30} className="text-primary-400" aria-hidden="true" />
        Hệ thống rạp
      </h1>
      <div className="max-w-lg mb-8">
        <CityFilter onCitySearch={load} onNearbySearch={handleNearby} loading={loading} suggestions={citySuggestions} />
      </div>
      {loading ? <PageLoading /> : error ? <ErrorState description={error} onRetry={() => load()} /> : (
        <CinemaList cinemas={cinemas} />
      )}
    </div>
  );
};

const uniqueCities = (cinemas: Cinema[]) =>
  Array.from(new Set(cinemas.map((cinema) => cinema.city).filter(Boolean))).sort((a, b) => a.localeCompare(b, 'vi'));

export default CinemasPage;
