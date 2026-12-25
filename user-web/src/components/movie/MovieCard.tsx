import React from 'react';
import { useNavigate } from 'react-router-dom';
import { Clock3, Star, Ticket } from 'lucide-react';
import type { Movie } from '../../types';
import { formatDuration, getGenreLabel, getImageUrl } from '../../utils/cn';
import Button from '../common/Button';

interface MovieCardProps {
  movie: Movie;
  showBookBtn?: boolean;
}

const MovieCard: React.FC<MovieCardProps> = ({ movie, showBookBtn = true }) => {
  const navigate = useNavigate();

  return (
    <div
      className="group glass-card overflow-hidden card-hover cursor-pointer"
      onClick={() => navigate(`/movies/${movie.id}`)}
    >
      {/* Poster */}
      <div className="relative aspect-[2/3] overflow-hidden">
        <img
          src={getImageUrl(movie.posterUrl)}
          alt={movie.title}
          className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
          loading="lazy"
        />
        <div className="absolute inset-0 bg-gradient-to-t from-black/70 via-transparent to-transparent" />

        {/* Status badge */}
        <div className="absolute top-2 left-2">
          <span
            className={`text-xs font-semibold px-2.5 py-1 rounded-full shadow-lg shadow-black/20 ${
              movie.status === 'NOW_SHOWING'
                ? 'bg-green-500/90 text-white'
                : movie.status === 'COMING_SOON'
                ? 'bg-blue-500/90 text-white'
                : 'bg-dark-600/90 text-dark-200'
            }`}
          >
            {movie.status === 'NOW_SHOWING'
              ? 'Đang chiếu'
              : movie.status === 'COMING_SOON'
              ? 'Sắp chiếu'
              : 'Ngừng chiếu'}
          </span>
        </div>

        {movie.ageRating && (
          <div className="absolute top-2 right-2">
            <span className="text-xs font-bold px-2 py-1 rounded-lg bg-orange-600/90 text-white">
              {movie.ageRating}
            </span>
          </div>
        )}

        {/* Rating */}
        {movie.rating ? (
          <div className="absolute bottom-2 left-2 flex items-center gap-1">
            <Star size={14} className="text-cinema-gold fill-current" aria-hidden="true" />
            <span className="text-cinema-gold text-xs font-bold">{movie.rating.toFixed(1)}</span>
          </div>
        ) : null}
      </div>

      {/* Info */}
      <div className="p-3.5">
        <h3 className="text-white font-semibold text-sm leading-tight line-clamp-2 mb-1.5 group-hover:text-primary-400 transition-colors">
          {movie.title}
        </h3>
        <div className="flex items-center justify-between gap-2 text-xs text-dark-400">
          <span>{getGenreLabel(movie.genre)}</span>
          <span className="inline-flex items-center gap-1 whitespace-nowrap"><Clock3 size={13} aria-hidden="true" />{formatDuration(movie.duration)}</span>
        </div>
        {showBookBtn && movie.status === 'NOW_SHOWING' && (
          <Button
            variant="primary"
            size="sm"
            fullWidth
            className="mt-3 text-xs"
            leftIcon={<Ticket size={14} aria-hidden="true" />}
            onClick={(e) => {
              e.stopPropagation();
              navigate(`/movies/${movie.id}`);
            }}
          >
            Đặt vé
          </Button>
        )}
      </div>
    </div>
  );
};

export default MovieCard;
