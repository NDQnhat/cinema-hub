import React from 'react';
import Select from '../common/Select';
import Button from '../common/Button';

interface Filters {
  status?: string;
  genreId?: string;
  country?: string;
  year?: string;
  sortBy?: string;
}

interface MovieFilterProps {
  filters: Filters;
  onChange: (key: string, value: string) => void;
  onReset: () => void;
  genreOptions?: Array<{ value: string | number; label: string }>;
  countryOptions?: Array<{ value: string | number; label: string }>;
}

const MovieFilter: React.FC<MovieFilterProps> = ({ filters, onChange, onReset, genreOptions = [], countryOptions = [] }) => (
  <div className="glass-card p-4 flex flex-wrap gap-3 items-end">
    <Select
      placeholder="Trạng thái"
      value={filters.status || ''}
      onChange={(e) => onChange('status', e.target.value)}
      options={[
        { value: 'NOW_SHOWING', label: 'Đang chiếu' },
        { value: 'COMING_SOON', label: 'Sắp chiếu' },
        { value: 'ENDED', label: 'Ngừng chiếu' },
      ]}
      className="w-36"
    />
    <Select
      placeholder="Thể loại"
      value={filters.genreId || ''}
      onChange={(e) => onChange('genreId', e.target.value)}
      options={genreOptions}
      className="w-36"
    />
    <Select
      placeholder="Quốc gia"
      value={filters.country || ''}
      onChange={(e) => onChange('country', e.target.value)}
      options={countryOptions}
      className="w-36"
    />
    <Select
      placeholder="Sắp xếp"
      value={filters.sortBy || ''}
      onChange={(e) => onChange('sortBy', e.target.value)}
      options={[
        { value: 'newest', label: 'Mới nhất' },
        { value: 'duration_asc', label: 'Thời lượng tăng dần' },
        { value: 'duration_desc', label: 'Thời lượng giảm dần' },
        { value: 'rating', label: 'Đánh giá cao' },
      ]}
      className="w-40"
    />
    <Button variant="ghost" size="sm" onClick={onReset} className="text-dark-400 hover:text-white">
      Đặt lại
    </Button>
  </div>
);

export default MovieFilter;
