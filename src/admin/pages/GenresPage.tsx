import { useEffect, useState } from 'react';
import { Search, Tag, ChevronRight } from 'lucide-react';
import { useNavigate } from 'react-router-dom';
import { AdminApis } from '../apis';
import { message } from 'antd';

interface Genre {
    id: string;
    name: string;
    createdAt: string;
    updatedAt: string;
    movieCount?: number;
}

const GenresPage = () => {
    const navigate = useNavigate();
    const [genres, setGenres] = useState<Genre[]>([]);
    const [filteredGenres, setFilteredGenres] = useState<Genre[]>([]);
    const [searchQuery, setSearchQuery] = useState('');
    const [loading, setLoading] = useState(true);

    const fetchGenres = async () => {
        try {
            setLoading(true);
            const data = await AdminApis.genres.getAlls();
            const genresData = data.genres || [];
            const allMoviesData = await AdminApis.movies.search("");
            const allMovies = allMoviesData.movies || [];
            
            // Fetch movie count for each genre
            const genresWithCounts = await Promise.all(
                genresData.map(async (genre: any) => {
                    try {
                        // Convert id to number if it's a string from TMDB
                        const genreId = typeof genre.id === 'string' ? parseInt(genre.id) : genre.id;
                        const genreMovies = await AdminApis.movies.getMoviesByGenre(genreId, 1);
                        const fallbackCount = allMovies.filter((movie: any) =>
                            (movie.genreNames || []).some((name: string) => name.toLowerCase() === genre.name.toLowerCase())
                        ).length;
                        return {
                            ...genre,
                            id: genreId,
                            movieCount: genreMovies.total || fallbackCount,
                        };
                    } catch (error) {
                        console.error(`Error fetching movies for genre ${genre.id}:`, error);
                        return {
                            ...genre,
                            movieCount: 0,
                        };
                    }
                })
            );
            
            setGenres(genresWithCounts);
            setFilteredGenres(genresWithCounts);
        } catch (error) {
            message.error('Failed to fetch genres');
            setGenres([]);
            setFilteredGenres([]);
        } finally {
            setLoading(false);
        }
    }

    useEffect(() => {
        fetchGenres();
    }, []);

    const handleSearch = (value: string) => {
        setSearchQuery(value);
        const filtered = genres.filter(genre =>
            genre.name.toLowerCase().includes(value.toLowerCase())
        );
        setFilteredGenres(filtered);
    }

    const handleGenreClick = (genre: Genre) => {
        navigate(`/admin/genres/${genre.id}`, { state: { genre } });
    }

    return (
        <div className="space-y-6">
            <div className="flex justify-between items-center">
                <div className="relative flex-1 max-w-md">
                    <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400" size={18} />
                    <input
                        type="text"
                        placeholder="Tìm kiếm thể loại..."
                        value={searchQuery}
                        onChange={(e) => handleSearch(e.target.value)}
                        className="w-full bg-dark-300 border border-dark-100 rounded-lg pl-10 pr-4 py-2.5 text-white placeholder-gray-500 focus:outline-none focus:border-primary"
                    />
                </div>
            </div>

            {loading ? (
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
                    {[1, 2, 3, 4, 5, 6, 7, 8].map((i) => (
                        <div key={i} className="bg-dark-300 border border-dark-100 rounded-lg p-6 animate-pulse">
                            <div className="w-12 h-12 bg-primary/20 rounded-lg mb-4"></div>
                            <div className="h-4 bg-gray-700 rounded w-3/4 mb-2"></div>
                            <div className="h-4 bg-gray-700 rounded w-1/2"></div>
                        </div>
                    ))}
                </div>
            ) : (
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
                    {filteredGenres.length > 0 ? (
                        filteredGenres.map((genre) => (
                            <button
                                key={genre.id}
                                onClick={() => handleGenreClick(genre)}
                                className="bg-dark-300 border border-gray-100 rounded-lg p-6 hover:border-primary/50 transition-all text-left group cursor-pointer"
                            >
                                <div className="flex items-start justify-between mb-4">
                                    <div className="w-12 h-12 bg-primary/20 rounded-lg flex items-center justify-center">
                                        <Tag className="text-gray-400" size={20} />
                                    </div>
                                    <ChevronRight className="text-gray-400 group-hover:text-primary transition-colors" size={20} />
                                </div>
                                <h3 className="text-white font-semibold text-lg mb-2">{genre.name}</h3>
                                <p className="text-gray-400 text-sm font-semibold">
                                    {genre.movieCount || 0} phim
                                </p>
                            </button>
                        ))
                    ) : (
                        <div className="col-span-full text-center text-gray-400 py-8">
                            Không tìm thấy thể loại nào
                        </div>
                    )}
                </div>
            )}
        </div>
    );
};

export default GenresPage;
