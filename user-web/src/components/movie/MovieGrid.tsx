import React from 'react';
import type { Movie } from '../../types';
import MovieCard from './MovieCard';
import EmptyState from '../common/EmptyState';

interface MovieGridProps {
  movies: Movie[];
  showBookBtn?: boolean;
}

const MovieGrid: React.FC<MovieGridProps> = ({ movies, showBookBtn = true }) => {
  if (!movies.length) {
    return (
      <EmptyState
        title="Không có phim nào"
        description="Chưa có phim phù hợp với bộ lọc của bạn"
      />
    );
  }

  return (
    <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-4">
      {movies.map((m) => (
        <MovieCard key={m.id} movie={m} showBookBtn={showBookBtn} />
      ))}
    </div>
  );
};

export default MovieGrid;
