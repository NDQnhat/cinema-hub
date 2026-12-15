import React, { useState } from 'react';
import { MapPin } from 'lucide-react';
import Input from '../common/Input';
import Button from '../common/Button';

interface CityFilterProps {
  onCitySearch: (city: string) => void;
  onNearbySearch: () => void;
  loading?: boolean;
  suggestions?: string[];
}

const CityFilter: React.FC<CityFilterProps> = ({ onCitySearch, onNearbySearch, loading, suggestions = [] }) => {
  const [city, setCity] = useState('');

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (city.trim()) onCitySearch(city.trim());
  };

  return (
    <div className="glass-card p-4">
      <form onSubmit={handleSubmit} className="flex gap-2 mb-3">
        <Input
          value={city}
          onChange={(e) => setCity(e.target.value)}
          placeholder="Nhập tên thành phố..."
          className="flex-1"
        />
        <Button type="submit" variant="primary" size="md" loading={loading}>
          Tìm
        </Button>
      </form>
      {suggestions.length > 0 && (
        <div className="flex flex-wrap gap-2 mb-3">
          {suggestions.map((c) => (
            <button
              key={c}
              onClick={() => { setCity(c); onCitySearch(c); }}
              className="text-xs px-3 py-1.5 rounded-full bg-dark-800 text-dark-300 hover:bg-dark-700 hover:text-white transition-all border border-dark-700"
            >
              {c}
            </button>
          ))}
        </div>
      )}
      <Button variant="ghost" size="sm" onClick={onNearbySearch} className="text-primary-400 hover:text-primary-300 text-sm">
        <MapPin size={16} aria-hidden="true" />
        Dùng vị trí hiện tại
      </Button>
    </div>
  );
};

export default CityFilter;
