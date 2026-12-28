import { useState, useEffect, useCallback } from 'react';
import { useNavigate, useLocation } from 'react-router-dom';
import { Search, ChevronLeft, CheckCircle, Clock, X } from 'lucide-react';
import { AdminApis } from '../apis';
import { message } from 'antd';

interface Movie {
    id: string;
    title: string;
    description: string;
    author: string;
    image: string;
    trailer: string;
    duration: number;
    releaseDate: string;
    rating?: number;
    status: 'COMING_SOON' | 'NOW_SHOWING' | 'ENDED';
    country?: string;
    ageRating?: string;
    ageDescription?: string;
    createdAt: string;
    updatedAt: string;
    format?: string;
    origin?: string;
    ageRestriction?: string;
}

interface MovieTableData extends Movie {
    key: string;
}

interface Genre {
    id: string;
    name: string;
    createdAt: string;
    updatedAt: string;
}

interface GenreDetailPageProps {
    genreId?: string;
}

const GenreDetailPage = ({ genreId }: GenreDetailPageProps) => {
    const navigate = useNavigate();
    const location = useLocation();
    const [genre, setGenre] = useState<Genre | null>(() => (location.state?.genre || null) as Genre | null);
    const [movies, setMovies] = useState<MovieTableData[]>([]);
    const [filteredMovies, setFilteredMovies] = useState<MovieTableData[]>([]);
    const [loading, setLoading] = useState(true);
    const [searchQuery, setSearchQuery] = useState('');
    const [selectedMovie, setSelectedMovie] = useState<MovieTableData | null>(null);
    const [isModalOpen, setIsModalOpen] = useState(false);

    const fetchGenreMovies = useCallback(async () => {
        try {
            setLoading(true);
            const genreIdNum = parseInt(genreId || '0');
            if (!Number.isInteger(genreIdNum) || genreIdNum <= 0) {
                message.error('Thể loại không hợp lệ');
                navigate('/admin/genres', { replace: true });
                return;
            }
            // Lấy 10 phim nổi bật đầu tiên
            let activeGenre = genre;
            if (!activeGenre) {
                try {
                    const loadedGenre = await AdminApis.genres.getById(genreIdNum);
                    if (loadedGenre) {
                        activeGenre = loadedGenre;
                        setGenre(loadedGenre);
                    }
                } catch {
                    // optional fallback if genre metadata endpoint fails
                }
            }
            const data = await AdminApis.movies.getMoviesByGenre(genreIdNum, 1);

            let moviesData: Movie[] = (Array.isArray(data) ? data : data.movies || []).filter(Boolean) as unknown as Movie[];
            if (moviesData.length === 0 && activeGenre?.name) {
                const allMoviesData = await AdminApis.movies.search('');
                const allMovies = (Array.isArray(allMoviesData) ? allMoviesData : allMoviesData.movies || []).filter(Boolean) as unknown as Array<Movie & { genreNames?: string[] }>;
                moviesData = allMovies.filter((movie) =>
                    (movie.genreNames || []).some((name: string) => name.toLowerCase() === activeGenre!.name.toLowerCase())
                );
            }
            // Lấy 10 phim đầu tiên (nổi bật nhất theo popularity)
            const topMovies = moviesData.slice(0, 10);
            const formattedMovies = topMovies.map((movie: Movie) => ({
                ...movie,
                key: movie.id,
            }));
            setMovies(formattedMovies);
            setFilteredMovies(formattedMovies);
        } catch {
            message.error('Không thể tải danh sách phim');
            setMovies([]);
            setFilteredMovies([]);
        } finally {
            setLoading(false);
        }
    }, [genre, genreId, navigate]);

    useEffect(() => {
        const timer = window.setTimeout(() => {
            void fetchGenreMovies();
        }, 0);
        return () => window.clearTimeout(timer);
    }, [fetchGenreMovies]);

    const handleSearch = (value: string) => {
        setSearchQuery(value);
        if (value.trim() === '') {
            setFilteredMovies(movies);
        } else {
            const filtered = movies.filter((movie) =>
                movie.title.toLowerCase().includes(value.toLowerCase())
            );
            setFilteredMovies(filtered);
        }
    };

    const handleViewMovie = (movie: MovieTableData) => {
        setSelectedMovie(movie);
        setIsModalOpen(true);
    };

    const closeModal = () => {
        setIsModalOpen(false);
        setSelectedMovie(null);
    };


    const getStatusLabel = (status: string) => {
        switch (status) {
            case 'NOW_SHOWING':
                return 'Đang chiếu';
            case 'COMING_SOON':
                return 'Sắp chiếu';
            case 'ENDED':
                return 'Đã kết thúc';
            default:
                return status;
        }
    };

    const getStatusColor = (status: string) => {
        switch (status) {
            case 'NOW_SHOWING':
                return 'green';
            case 'COMING_SOON':
                return 'yellow';
            case 'ENDED':
                return 'red';
            default:
                return 'gray';
        }
    };

    const displayMovies = filteredMovies;

    return (
        <div className="space-y-6">
            {/* Header */}
            <div className="flex items-center gap-4">
                <button
                    onClick={() => navigate('/admin/genres')}
                    className="p-2 hover:bg-dark-200 rounded-lg transition-colors"
                >
                    <ChevronLeft className="text-gray-400 hover:text-white" size={24} />
                </button>
                <div>
                    <h1 className="text-white text-2xl font-bold">{genre?.name || 'Chi tiết thể loại'}</h1>
                    <p className="text-gray-400 text-sm">Danh sách phim thuộc thể loại này</p>
                </div>
            </div>

            {/* Actions Bar */}
            <div className="flex flex-col sm:flex-row gap-4 justify-between items-start sm:items-center">
                <div className="relative flex-1 max-w-md">
                    <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400" size={18} />
                    <input
                        type="text"
                        placeholder="Tìm kiếm phim..."
                        value={searchQuery}
                        onChange={(e) => handleSearch(e.target.value)}
                        className="w-full bg-dark-300 border border-dark-100 rounded-lg pl-10 pr-4 py-2.5 text-white placeholder-gray-500 focus:outline-none focus:border-primary"
                    />
                </div>
            </div>

            {/* Movies Grid - Render theo dạng trang home */}
            {loading ? (
                <div className="p-6 text-center text-gray-400">Đang tải dữ liệu...</div>
            ) : displayMovies.length === 0 ? (
                <div className="p-6 text-center text-gray-400">
                    {movies.length === 0 ? 'Không có phim nào' : 'Không tìm thấy phim nào phù hợp'}
                </div>
            ) : (
                <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5 gap-6">
                    {displayMovies.map((movie) => (
                        <div
                            key={movie.id}
                            onClick={() => handleViewMovie(movie)}
                            className="flex flex-col gap-3 cursor-pointer group bg-dark-300 border border-dark-100 rounded-xl overflow-hidden hover:border-primary/50 transition-all"
                        >
                            <div className="relative overflow-hidden rounded-t-xl h-72 bg-gray-800">
                                <img
                                    src={movie.image || 'https://via.placeholder.com/300x450'}
                                    alt={movie.title}
                                    className="w-full h-full object-cover group-hover:scale-110 transition-transform duration-300"
                                    loading="lazy"
                                />
                                {movie.rating && (
                                    <div className="absolute top-2 right-2 bg-black/70 px-2 py-1 rounded text-yellow-400 font-semibold text-sm">
                                        ★ {movie.rating.toFixed(1)}
                                    </div>
                                )}
                            </div>
                            <div className="flex flex-col gap-2 p-4">
                                <div className="flex items-center gap-2 text-sm text-gray-400">
                                    {movie.releaseDate && (
                                        <span>{new Date(movie.releaseDate).toLocaleDateString('vi-VN')}</span>
                                    )}
                                </div>
                                <h3 className="text-base font-bold text-white line-clamp-2 group-hover:text-primary transition-colors">
                                    {movie.title}
                                </h3>
                                {movie.author && (
                                    <p className="text-gray-400 text-sm">Đạo diễn: {movie.author}</p>
                                )}
                                {movie.duration && (
                                    <p className="text-gray-400 text-sm">{movie.duration} phút</p>
                                )}
                                <span
                                    className={`inline-flex items-center gap-1 px-2 py-1 rounded-full text-xs font-semibold w-fit ${
                                        getStatusColor(movie.status) === 'green'
                                            ? 'bg-green-500/20 text-green-500'
                                            : getStatusColor(movie.status) === 'yellow'
                                            ? 'bg-yellow-500/20 text-yellow-500'
                                            : 'bg-red-500/20 text-red-500'
                                    }`}
                                >
                                    {getStatusColor(movie.status) === 'green' ? (
                                        <CheckCircle size={10} />
                                    ) : (
                                        <Clock size={10} />
                                    )}
                                    {getStatusLabel(movie.status)}
                                </span>
                            </div>
                        </div>
                    ))}
                </div>
            )}

            {/* Movie Detail Modal */}
            {isModalOpen && selectedMovie && (
                <div className="fixed inset-0 bg-black/80 flex items-center justify-center z-50 p-4">
                    <div className="bg-dark-300 border border-dark-100 rounded-lg max-w-2xl w-full max-h-[90vh] overflow-y-auto">
                        {/* Modal Header */}
                        <div className="sticky top-0 bg-dark-200 border-b border-dark-100 px-6 py-4 flex justify-between items-center">
                            <h2 className="text-white font-bold text-xl">Chi tiết phim</h2>
                            <button
                                onClick={closeModal}
                                className="text-gray-400 hover:text-white transition-colors"
                            >
                                <X size={24} />
                            </button>
                        </div>

                        {/* Modal Content */}
                        <div className="p-6 space-y-6">
                            {/* Movie Image */}
                            {selectedMovie.image && (
                                <div className="flex justify-center">
                                    <img
                                        src={selectedMovie.image}
                                        alt={selectedMovie.title}
                                        className="w-full max-w-sm h-auto rounded-lg object-cover"
                                    />
                                </div>
                            )}

                            {/* Movie Title */}
                            <div>
                                <h3 className="text-white text-2xl font-bold mb-2">{selectedMovie.title}</h3>
                                <div className="flex items-center gap-2 mb-4">
                                    <span
                                        className={`inline-flex items-center gap-1 px-3 py-1 rounded-full text-sm font-semibold ${
                                            getStatusColor(selectedMovie.status) === 'green'
                                                ? 'bg-green-500/20 text-green-500'
                                                : getStatusColor(selectedMovie.status) === 'yellow'
                                                ? 'bg-yellow-500/20 text-yellow-500'
                                                : 'bg-red-500/20 text-red-500'
                                        }`}
                                    >
                                        {getStatusLabel(selectedMovie.status)}
                                    </span>
                                </div>
                            </div>

                            {/* Movie Details Grid */}
                            <div className="grid grid-cols-2 gap-4">
                                <div className="bg-dark-200 rounded-lg p-4">
                                    <p className="text-gray-400 text-sm mb-1">Đạo diễn</p>
                                    <p className="text-white font-semibold">{selectedMovie.author || '-'}</p>
                                </div>
                                <div className="bg-dark-200 rounded-lg p-4">
                                    <p className="text-gray-400 text-sm mb-1">Thời lượng</p>
                                    <p className="text-white font-semibold">{selectedMovie.duration} phút</p>
                                </div>
                                <div className="bg-dark-200 rounded-lg p-4">
                                    <p className="text-gray-400 text-sm mb-1">Ngày phát hành</p>
                                    <p className="text-white font-semibold">
                                        {new Date(selectedMovie.releaseDate).toLocaleDateString('vi-VN')}
                                    </p>
                                </div>
                                <div className="bg-dark-200 rounded-lg p-4">
                                    <p className="text-gray-400 text-sm mb-1">Xếp hạng</p>
                                    <p className="text-white font-semibold">{selectedMovie.rating ? selectedMovie.rating.toFixed(1) : '-'}</p>
                                </div>
                                {selectedMovie.country && (
                                    <div className="bg-dark-200 rounded-lg p-4">
                                        <p className="text-gray-400 text-sm mb-1">Quốc gia</p>
                                        <p className="text-white font-semibold">{selectedMovie.country}</p>
                                    </div>
                                )}
                                {selectedMovie.ageRating && (
                                    <div className="bg-dark-200 rounded-lg p-4">
                                        <p className="text-gray-400 text-sm mb-1">Xếp hạng tuổi</p>
                                        <p className="text-white font-semibold">{selectedMovie.ageRating}</p>
                                    </div>
                                )}
                            </div>

                            {/* Description */}
                            <div className="bg-dark-200 rounded-lg p-4">
                                <p className="text-gray-400 text-sm mb-2">Mô tả</p>
                                <p className="text-gray-300 text-sm leading-relaxed">{selectedMovie.description || '-'}</p>
                            </div>

                            {/* Age Description */}
                            {selectedMovie.ageDescription && (
                                <div className="bg-dark-200 rounded-lg p-4">
                                    <p className="text-gray-400 text-sm mb-2">Lưu ý về tuổi</p>
                                    <p className="text-gray-300 text-sm leading-relaxed">{selectedMovie.ageDescription}</p>
                                </div>
                            )}
                        </div>

                        {/* Modal Footer */}
                        <div className="sticky bottom-0 bg-dark-200 border-t border-dark-100 px-6 py-4 flex justify-end gap-2">
                            <button
                                onClick={closeModal}
                                className="px-6 py-2 bg-dark-100 hover:bg-dark-100/80 text-white rounded-lg font-semibold transition-colors"
                            >
                                Đóng
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
};

export default GenreDetailPage;
