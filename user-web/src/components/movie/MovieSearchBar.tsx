import React, { useEffect, useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Search, X } from 'lucide-react';

interface MovieSearchBarProps {
  onSearch?: (keyword: string) => void;
  placeholder?: string;
  navigateOnSearch?: boolean;
  initialValue?: string;
}

const MovieSearchBar: React.FC<MovieSearchBarProps> = ({
  onSearch,
  placeholder = 'Tìm kiếm phim...',
  navigateOnSearch = false,
  initialValue = '',
}) => {
  const [value, setValue] = useState(initialValue);
  const [prevInitial, setPrevInitial] = useState(initialValue);
  if (initialValue !== prevInitial) {
    setPrevInitial(initialValue);
    setValue(initialValue);
  }

  const navigate = useNavigate();
  const onSearchRef = useRef(onSearch);
  const timerRef = useRef<number | undefined>(undefined);

  useEffect(() => {
    onSearchRef.current = onSearch;
  }, [onSearch]);

  useEffect(() => () => {
    if (timerRef.current !== undefined) {
      window.clearTimeout(timerRef.current);
    }
  }, []);

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const nextValue = e.target.value;
    setValue(nextValue);
    if (timerRef.current !== undefined) {
      window.clearTimeout(timerRef.current);
    }
    timerRef.current = window.setTimeout(() => {
      onSearchRef.current?.(nextValue);
    }, 400);
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (timerRef.current !== undefined) {
      window.clearTimeout(timerRef.current);
    }
    if (navigateOnSearch) {
      navigate(`/movies/search?keyword=${encodeURIComponent(value)}`);
    } else {
      onSearchRef.current?.(value);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="relative">
      <input
        type="text"
        value={value}
        onChange={handleChange}
        placeholder={placeholder}
        className="w-full input-field pl-11 pr-10"
        aria-label="Tìm kiếm phim"
        id="movie-search-input"
      />
      <div className="absolute inset-y-0 left-0 pl-3.5 flex items-center pointer-events-none text-dark-400">
        <Search size={20} aria-hidden="true" />
      </div>
      {value && (
        <button
          type="button"
          onClick={() => {
            if (timerRef.current !== undefined) {
              window.clearTimeout(timerRef.current);
            }
            setValue('');
            onSearchRef.current?.('');
          }}
          className="absolute inset-y-0 right-3 flex items-center text-dark-400 hover:text-white transition-colors"
          aria-label="Xóa"
        >
          <X size={16} aria-hidden="true" />
        </button>
      )}
    </form>
  );
};

export default MovieSearchBar;
