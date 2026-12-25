import React, { useCallback } from 'react'

interface Movie {
    id: string;
    title: string;
    image: string;
    releaseDate: string;
    author?: string;
    duration?: number;
    rating?: number;
}

interface MovieCardProps {
    movie: Movie & { genre?: string }
    onClick: (id: string) => void
}

const MovieCard = React.memo<MovieCardProps>(
    ({ movie, onClick }) => {
        const handleClick = useCallback(() => {
            onClick(movie.id)
        }, [movie.id, onClick])

        const releaseDate = movie.releaseDate ? new Date(movie.releaseDate) : null
        const releaseDateText = releaseDate && !Number.isNaN(releaseDate.getTime())
            ? releaseDate.toLocaleDateString('vi-VN')
            : 'N/A'
        
        return (
            <div
                onClick={handleClick}
                className="flex flex-col gap-3 cursor-pointer group"
                role="button"
                tabIndex={0}
                onKeyDown={(e) => e.key === 'Enter' && handleClick()}
            >
                <div className="relative overflow-hidden rounded-xl h-72.5 bg-gray-800">
                    <img
                        src={movie.image}
                        alt={movie.title}
                        className="w-full h-full object-cover group-hover:scale-110 transition-transform duration-300"
                        loading="lazy"
                    />
                </div>
                <div className="flex flex-col gap-2">
                    <div className="flex items-center gap-5 text-sm text-gray-400">
                        {movie.genre && <span>{movie.genre}</span>}
                        <span>{releaseDateText}</span>
                    </div>
                    <h3 className="text-base font-bold text-white line-clamp-2">
                        {movie.title}
                    </h3>
                    {movie.author && (
                        <p className="text-gray-400 text-sm">{movie.author}</p>
                    )}
                    {movie.duration && (
                        <p className="text-gray-400 text-sm">{movie.duration} phút</p>
                    )}
                    {movie.rating !== undefined && (
                        <div className="flex items-center">
                            <span className="text-yellow-400 font-semibold">★ {movie.rating}</span>
                        </div>
                    )}
                </div>
            </div>
        )
    }
)

MovieCard.displayName = 'MovieCard'

export default MovieCard
