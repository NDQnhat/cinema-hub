import { useState, useEffect } from 'react';
import { Search, Eye, CheckCircle, Clock, X } from 'lucide-react';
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

const ITEMS_PER_PAGE = 10;

const MoviesPage = () => {
    const [searchQuery, setSearchQuery] = useState('');
    const [allMovies, setAllMovies] = useState<MovieTableData[]>([]);
    const [searchResults, setSearchResults] = useState<MovieTableData[]>([]);
    const [loading, setLoading] = useState(true);
    const [selectedMovie, setSelectedMovie] = useState<MovieTableData | null>(null);
    const [isModalOpen, setIsModalOpen] = useState(false);
    const [currentPage, setCurrentPage] = useState(1);
    const [totalPages, setTotalPages] = useState(1);
    const [isSearching, setIsSearching] = useState(false);

    const fetchMovies = async (page = 1) => {
        setLoading(true);
        try {
            const data = await AdminApis.movies.getAll(page);
            const formatted = data.movies.map((m: Movie) => ({
                ...m,
                key: m.id,
            }));

            setAllMovies(formatted);
            setCurrentPage(page);
            const pages = Math.ceil(data.total / ITEMS_PER_PAGE);
            setTotalPages(pages > 0 ? pages : 1);
        } catch (error) {
            message.error('Không thể tải danh sách phim');
        } finally {
            setLoading(false);
        }
    };

    const handleSearch = async (value: string) => {
        setSearchQuery(value);
        setCurrentPage(1);

        if (value.trim() === '') {
            setIsSearching(false);
            setSearchResults([]);
        } else {
            setIsSearching(true);
            setLoading(true);
            try {
                const data = await AdminApis.movies.search(value);
                const formatted = data.movies.map((m: Movie) => ({
                    ...m,
                    key: m.id,
                }));
                setSearchResults(formatted);
            } catch (error) {
                message.error('Lỗi khi tìm kiếm phim');
                setSearchResults([]);
            } finally {
                setLoading(false);
            }
        }
    };

    useEffect(() => {
        fetchMovies(1);
    }, []);

    const handleViewMovie = (movie: MovieTableData) => {
        setSelectedMovie(movie);
        setIsModalOpen(true);
    };

    const closeModal = () => {
        setIsModalOpen(false);
        setSelectedMovie(null);
    };

    const handlePageChange = (page: number) => {
        if (!isSearching) {
            fetchMovies(page);
        }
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

    const displayMovies = isSearching ? searchResults : allMovies;

    return (
        <div className="space-y-6">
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

            {/* Movies Table */}
            <div className="bg-dark-300 border border-dark-100 rounded-lg overflow-hidden">
                {loading ? (
                    <div className="p-6 text-center text-gray-400">Đang tải dữ liệu...</div>
                ) : displayMovies.length === 0 ? (
                    <div className="p-6 text-center text-gray-400">
                        {isSearching ? 'Không tìm thấy phim nào phù hợp' : 'Không có phim nào'}
                    </div>
                ) : (
                    <>
                        <table className="w-full">
                            <thead className="bg-dark-200 border-b border-dark-100">
                                <tr>
                                    <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Tên phim</th>
                                    <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Thời lượng</th>
                                    <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Ngày phát hành</th>
                                    <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Đạo diễn</th>
                                    <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Trạng thái</th>
                                    <th className="text-center px-6 py-4 text-gray-400 font-semibold text-sm">Thao tác</th>
                                </tr>
                            </thead>
                            <tbody>
                                {displayMovies.map((movie) => (
                                    <tr key={movie.id} className="border-b border-dark-100 hover:bg-dark-200/50 transition-colors">
                                        <td className="px-6 py-4 text-white font-medium">{movie.title}</td>
                                        <td className="px-6 py-4 text-gray-300">{movie.duration} phút</td>
                                        <td className="px-6 py-4 text-gray-300">
                                            {new Date(movie.releaseDate).toLocaleDateString('vi-VN')}
                                        </td>
                                        <td className="px-6 py-4 text-gray-300">{movie.author || '-'}</td>
                                        <td className="px-6 py-4">
                                            <span
                                                className={`inline-flex items-center gap-1 px-3 py-1 rounded-full text-xs font-semibold ${getStatusColor(movie.status) === 'green'
                                                    ? 'bg-green-500/20 text-green-500'
                                                    : getStatusColor(movie.status) === 'yellow'
                                                        ? 'bg-yellow-500/20 text-yellow-500'
                                                        : 'bg-red-500/20 text-red-500'
                                                    }`}
                                            >
                                                {getStatusColor(movie.status) === 'green' ? (
                                                    <CheckCircle size={12} />
                                                ) : (
                                                    <Clock size={12} />
                                                )}
                                                {getStatusLabel(movie.status)}
                                            </span>
                                        </td>
                                        <td className="px-6 py-4">
                                            <div className="flex items-center justify-center gap-2">
                                                <button
                                                    onClick={() => handleViewMovie(movie)}
                                                    className="p-2 hover:bg-dark-100 rounded-lg transition-colors text-blue-500"
                                                    title="View details"
                                                >
                                                    <Eye size={16} />
                                                </button>
                                            </div>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>

                        {/* Pagination */}
                        {!isSearching && totalPages > 1 && (
                            <div className="bg-dark-200 border-t border-dark-100 px-6 py-4 flex justify-between items-center">
                                <span className="text-gray-400 text-sm">
                                    Trang {currentPage} / {totalPages}
                                </span>
                                <div className="flex gap-2">
                                    <button
                                        onClick={() => handlePageChange(currentPage - 1)}
                                        disabled={currentPage === 1}
                                        className="px-4 py-2 bg-dark-100 hover:bg-dark-100/80 disabled:bg-dark-100/50 disabled:cursor-not-allowed text-white rounded-lg font-semibold transition-colors"
                                    >
                                        Trước
                                    </button>
                                    <button
                                        onClick={() => handlePageChange(currentPage + 1)}
                                        disabled={currentPage === totalPages}
                                        className="px-4 py-2 bg-dark-100 hover:bg-dark-100/80 disabled:bg-dark-100/50 disabled:cursor-not-allowed text-white rounded-lg font-semibold transition-colors"
                                    >
                                        Tiếp
                                    </button>
                                </div>
                            </div>
                        )}
                    </>
                )}
            </div>

            {/* Movie Detail Modal */}
            {isModalOpen && selectedMovie && (
                <div className="fixed inset-0 z-50 bg-gray-900/60 flex items-center justify-center p-4">
                    {/* Modal */}
                    <div className="bg-[#202020] border border-[#303030] rounded-lg w-full max-w-3xl h-[90vh] flex flex-col">

                        {/* ================= HEADER ================= */}
                        <div className="flex-shrink-0 bg-dark-200 border-b border-dark-100 px-6 py-4 flex justify-between items-center">
                            <h2 className="text-white font-bold text-xl">
                                Chi tiết phim
                            </h2>
                            <button
                                onClick={closeModal}
                                className="text-gray-400 hover:text-white transition-colors"
                            >
                                <X size={24} />
                            </button>
                        </div>

                        {/* ================= CONTENT (SCROLL) ================= */}
                        <div className="flex-1 overflow-y-auto px-6 py-6 space-y-6">

                            {/* Image + Basic Info */}
                            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
                                {selectedMovie.image && (
                                    <img
                                        src={selectedMovie.image}
                                        alt={selectedMovie.title}
                                        className="w-full rounded-lg object-cover aspect-[2/3]"
                                    />
                                )}

                                <div className="md:col-span-2 space-y-4">
                                    <h3 className="text-white text-2xl font-bold">
                                        {selectedMovie.title}
                                    </h3>

                                    <span
                                        className={`inline-block px-3 py-1 rounded-full text-sm font-semibold
                                ${getStatusColor(selectedMovie.status) === "green"
                                                ? "bg-green-500/20 text-green-500"
                                                : getStatusColor(selectedMovie.status) === "yellow"
                                                    ? "bg-yellow-500/20 text-yellow-500"
                                                    : "bg-red-500/20 text-red-500"
                                            }`}
                                    >
                                        {getStatusLabel(selectedMovie.status)}
                                    </span>

                                    <p className="text-gray-400 text-sm leading-relaxed">
                                        {selectedMovie.description || "-"}
                                    </p>
                                </div>
                            </div>

                            {/* Movie Details */}
                            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                                <InfoItem label="Đạo diễn" value={selectedMovie.author} />
                                <InfoItem
                                    label="Thời lượng"
                                    value={
                                        selectedMovie.duration
                                            ? `${selectedMovie.duration} phút`
                                            : "-"
                                    }
                                />
                                <InfoItem
                                    label="Ngày phát hành"
                                    value={
                                        selectedMovie.releaseDate
                                            ? new Date(selectedMovie.releaseDate).toLocaleDateString("vi-VN")
                                            : "-"
                                    }
                                />
                                <InfoItem
                                    label="Xếp hạng"
                                    value={
                                        selectedMovie.rating
                                            ? selectedMovie.rating.toFixed(1)
                                            : "-"
                                    }
                                />
                                {selectedMovie.country && (
                                    <InfoItem label="Quốc gia" value={selectedMovie.country} />
                                )}
                                {selectedMovie.ageRating && (
                                    <InfoItem label="Xếp hạng tuổi" value={selectedMovie.ageRating} />
                                )}
                            </div>

                            {/* Age Description */}
                            {selectedMovie.ageDescription && (
                                <div className="bg-dark-200 rounded-lg p-4">
                                    <p className="text-gray-400 text-sm mb-2">
                                        Lưu ý về độ tuổi
                                    </p>
                                    <p className="text-gray-300 text-sm leading-relaxed">
                                        {selectedMovie.ageDescription}
                                    </p>
                                </div>
                            )}
                        </div>

                        {/* ================= FOOTER ================= */}
                        <div className="flex-shrink-0 bg-dark-200 border-t border-dark-100 px-6 py-4 flex justify-end">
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

export default MoviesPage;

function InfoItem({ label, value }: { label: string, value: string }) {
    return (
        <div className="bg-dark-200 rounded-lg p-4">
            <p className="text-gray-400 text-sm mb-1">{label}</p>
            <p className="text-white font-semibold">{value || "-"}</p>
        </div>
    );
}
