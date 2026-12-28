import { useCallback, useEffect, useState } from 'react';
import { AlertTriangle, ChevronRight, Edit, Plus, Search, Tag, Trash2, X } from 'lucide-react';
import { useNavigate } from 'react-router-dom';
import { message } from 'antd';
import { AdminApis } from '../apis';

interface Genre {
    id: number;
    name: string;
    slug?: string;
    createdAt?: string;
    updatedAt?: string;
    movieCount?: number;
}

type ApiError = {
    response?: {
        data?: {
            message?: string;
            errors?: string[];
        };
    };
};

const getApiErrorMessage = (error: unknown, fallback: string) => {
    const data = (error as ApiError).response?.data;
    return data?.errors?.join(', ') || data?.message || fallback;
};

const GenresPage = () => {
    const navigate = useNavigate();
    const [genres, setGenres] = useState<Genre[]>([]);
    const [filteredGenres, setFilteredGenres] = useState<Genre[]>([]);
    const [searchQuery, setSearchQuery] = useState('');
    const [loading, setLoading] = useState(true);
    const [isModalOpen, setIsModalOpen] = useState(false);
    const [editingGenre, setEditingGenre] = useState<Genre | null>(null);
    const [deleteTarget, setDeleteTarget] = useState<Genre | null>(null);
    const [genreName, setGenreName] = useState('');

    const applySearch = (items: Genre[], query: string) => {
        const keyword = query.trim().toLowerCase();
        return keyword ? items.filter((genre) => genre.name.toLowerCase().includes(keyword)) : items;
    };

    const fetchGenres = useCallback(async () => {
        try {
            setLoading(true);
            const [data, allMoviesData] = await Promise.all([
                AdminApis.genres.getAlls(),
                AdminApis.movies.search(''),
            ]);
            const genresData: unknown[] = data.genres || [];
            const allMovies: unknown[] = allMoviesData.movies || [];

            const countByGenreName = new Map<string, number>();
            allMovies.forEach((rawMovie) => {
                const movie = (rawMovie && typeof rawMovie === 'object' ? rawMovie : {}) as { genreNames?: string[] };
                (movie.genreNames || []).forEach((name: string) => {
                    const key = String(name).trim().toLowerCase();
                    if (key) countByGenreName.set(key, (countByGenreName.get(key) || 0) + 1);
                });
            });

            const genresWithCounts = genresData.map((rawGenre) => {
                const genre = (rawGenre && typeof rawGenre === 'object' ? rawGenre : {}) as Genre;
                const genreId = Number(genre.id);
                const key = String(genre.name || '').trim().toLowerCase();
                return {
                    ...genre,
                    id: genreId,
                    movieCount: countByGenreName.get(key) || 0,
                };
            });

            setGenres(genresWithCounts);
            setFilteredGenres(applySearch(genresWithCounts, searchQuery));
        } catch (error) {
            message.error(getApiErrorMessage(error, 'Failed to fetch genres'));
            setGenres([]);
            setFilteredGenres([]);
        } finally {
            setLoading(false);
        }
    }, [searchQuery]);

    useEffect(() => {
        const timer = window.setTimeout(() => {
            void fetchGenres();
        }, 0);
        return () => window.clearTimeout(timer);
    // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    const handleSearch = (value: string) => {
        setSearchQuery(value);
        setFilteredGenres(applySearch(genres, value));
    };

    const openCreateModal = () => {
        setEditingGenre(null);
        setGenreName('');
        setIsModalOpen(true);
    };

    const openEditModal = (genre: Genre) => {
        setEditingGenre(genre);
        setGenreName(genre.name);
        setIsModalOpen(true);
    };

    const closeModal = () => {
        setIsModalOpen(false);
        setEditingGenre(null);
        setGenreName('');
    };

    const handleSubmit = async (event: React.FormEvent) => {
        event.preventDefault();

        const name = genreName.trim();
        if (!name) {
            message.warning('name is required');
            return;
        }

        try {
            if (editingGenre) {
                await AdminApis.genres.update(editingGenre.id, { name });
                message.success('Cập nhật thể loại thành công');
            } else {
                await AdminApis.genres.create({ name });
                message.success('Tạo thể loại thành công');
            }
            closeModal();
            await fetchGenres();
        } catch (error) {
            message.error(getApiErrorMessage(error, 'Không thể lưu thể loại'));
        }
    };

    const handleDelete = async () => {
        if (!deleteTarget) return;

        try {
            await AdminApis.genres.delete(deleteTarget.id);
            message.success('Xóa thể loại thành công');
            setDeleteTarget(null);
            await fetchGenres();
        } catch (error) {
            message.error(getApiErrorMessage(error, 'Không thể xóa thể loại'));
        }
    };

    const handleGenreClick = (genre: Genre) => {
        navigate(`/admin/genres/${genre.id}`, { state: { genre } });
    };

    return (
        <div className="space-y-6">
            <div className="flex flex-col sm:flex-row gap-4 justify-between items-start sm:items-center">
                <button
                    onClick={openCreateModal}
                    className="bg-[#e50914] hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all flex items-center gap-2 shadow-lg shadow-red-900/30"
                >
                    <Plus size={18} />
                    Thêm thể loại
                </button>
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
                            <div className="w-12 h-12 bg-primary/20 rounded-lg mb-4" />
                            <div className="h-4 bg-gray-700 rounded w-3/4 mb-2" />
                            <div className="h-4 bg-gray-700 rounded w-1/2" />
                        </div>
                    ))}
                </div>
            ) : (
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
                    {filteredGenres.length > 0 ? (
                        filteredGenres.map((genre) => (
                            <div
                                key={genre.id}
                                role="button"
                                tabIndex={0}
                                onClick={() => handleGenreClick(genre)}
                                onKeyDown={(event) => {
                                    if (event.key === 'Enter') handleGenreClick(genre);
                                }}
                                className="bg-dark-300 border border-gray-100 rounded-lg p-6 hover:border-primary/50 transition-all text-left group cursor-pointer"
                            >
                                <div className="flex items-start justify-between mb-4">
                                    <div className="w-12 h-12 bg-primary/20 rounded-lg flex items-center justify-center">
                                        <Tag className="text-gray-400" size={20} />
                                    </div>
                                    <div className="flex items-center gap-1">
                                        <button
                                            onClick={(event) => {
                                                event.stopPropagation();
                                                openEditModal(genre);
                                            }}
                                            className="p-2 hover:bg-dark-100 rounded-lg transition-colors text-yellow-500"
                                            title="Sửa thể loại"
                                        >
                                            <Edit size={16} />
                                        </button>
                                        <button
                                            onClick={(event) => {
                                                event.stopPropagation();
                                                setDeleteTarget(genre);
                                            }}
                                            className="p-2 hover:bg-dark-100 rounded-lg transition-colors text-red-500"
                                            title="Xóa thể loại"
                                        >
                                            <Trash2 size={16} />
                                        </button>
                                        <ChevronRight className="text-gray-400 group-hover:text-primary transition-colors" size={20} />
                                    </div>
                                </div>
                                <h3 className="text-white font-semibold text-lg mb-2">{genre.name}</h3>
                                <p className="text-gray-400 text-sm font-semibold">
                                    {genre.movieCount || 0} phim
                                </p>
                            </div>
                        ))
                    ) : (
                        <div className="col-span-full text-center text-gray-400 py-8">
                            Không tìm thấy thể loại nào
                        </div>
                    )}
                </div>
            )}

            {isModalOpen && (
                <div className="fixed inset-0 z-50 bg-[#0f1115]/90 flex items-center justify-center p-4">
                    <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-md">
                        <div className="flex items-center justify-between p-6 border-b border-dark-100">
                            <h2 className="text-xl font-bold text-white">{editingGenre ? 'Sửa thể loại' : 'Thêm thể loại'}</h2>
                            <button onClick={closeModal} className="p-2 hover:bg-dark-200 rounded-lg transition-colors text-gray-400 hover:text-white">
                                <X size={20} />
                            </button>
                        </div>
                        <form onSubmit={handleSubmit} className="p-6 space-y-4">
                            <div>
                                <label className="block text-white font-medium mb-2">
                                    Tên thể loại <span className="text-red-500">*</span>
                                </label>
                                <input
                                    value={genreName}
                                    onChange={(event) => setGenreName(event.target.value)}
                                    className="w-full bg-dark-200 border border-dark-100 rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914]"
                                    autoFocus
                                />
                            </div>
                            <div className="flex gap-4 pt-4 border-t border-dark-100">
                                <button type="button" onClick={closeModal} className="flex-1 bg-dark-200 hover:bg-dark-100 text-white px-6 py-2.5 rounded-lg font-semibold transition-all">
                                    Hủy
                                </button>
                                <button type="submit" className="flex-1 bg-[#e50914] hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all">
                                    {editingGenre ? 'Cập nhật' : 'Tạo mới'}
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}

            {deleteTarget && (
                <div className="fixed inset-0 z-50 bg-[#0f1115]/90 flex items-center justify-center p-4">
                    <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-md p-6">
                        <div className="flex items-center gap-3 mb-4">
                            <AlertTriangle className="text-red-500" size={24} />
                            <h3 className="text-xl font-bold text-white">Xác nhận xóa</h3>
                        </div>
                        <p className="text-gray-300 mb-6">Bạn có chắc chắn muốn xóa thể loại "{deleteTarget.name}"?</p>
                        <div className="flex gap-4">
                            <button onClick={() => setDeleteTarget(null)} className="flex-1 bg-dark-200 hover:bg-dark-100 text-white px-6 py-2.5 rounded-lg font-semibold transition-all">
                                Hủy
                            </button>
                            <button onClick={handleDelete} className="flex-1 bg-red-600 hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all">
                                Xóa
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
};

export default GenresPage;
