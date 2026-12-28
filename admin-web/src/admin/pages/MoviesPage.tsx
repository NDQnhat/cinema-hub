import { useCallback, useEffect, useRef, useState } from 'react';
import { AlertTriangle, CheckCircle, Clock, Edit, Eye, Plus, Search, Trash2, X } from 'lucide-react';
import { message } from 'antd';
import { AdminApis } from '../apis';
import type { MovieStatus } from '../../types/enum_type/MovieStatus';

interface Movie {
  id: string;
  title: string;
  description: string;
  author: string;
  directorName?: string;
  image: string;
  posterUrl?: string;
  trailer: string;
  trailerUrl?: string;
  duration: number;
  durationMinutes?: number;
  releaseDate: string;
  endDate?: string;
  rating?: number;
  status: MovieStatus;
  country?: string;
  ageLimit?: number;
  ageRating?: string;
  ageDescription?: string;
  directorId?: number;
  genreIds?: number[];
  actorIds?: number[];
  genreNames?: string[];
  actorNames?: string[];
  createdAt?: string;
  updatedAt?: string;
}

interface MovieTableData extends Movie {
  key: string;
}

type ModalMode = 'view' | 'add' | 'edit' | '';

type ApiError = {
  response?: {
    data?: {
      message?: string;
    };
  };
};

interface MovieFormData {
  title: string;
  description: string;
  durationMinutes: number;
  releaseDate: string;
  endDate: string;
  ageLimit: number;
  posterUrl: string;
  trailerUrl: string;
  status: MovieStatus;
  country: string;
  directorId: string;
  genreIds: number[];
  actorIds: number[];
}

interface SelectOption {
  label: string;
  value: number;
}

const ITEMS_PER_PAGE = 10;

const defaultFormData: MovieFormData = {
  title: '',
  description: '',
  durationMinutes: 90,
  releaseDate: '',
  endDate: '',
  ageLimit: 0,
  posterUrl: '',
  trailerUrl: '',
  status: 'COMING_SOON',
  country: '',
  directorId: '',
  genreIds: [],
  actorIds: [],
};

const formatDate = (value?: string) => {
  if (!value) return '-';
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? '-' : date.toLocaleDateString('vi-VN');
};

const toLocalDate = (value?: string) => {
  if (!value) return null;
  const date = new Date(`${value.split('T')[0]}T00:00:00`);
  return Number.isNaN(date.getTime()) ? null : date;
};

const getMovieStatusByDates = (releaseDate?: string, endDate?: string): MovieStatus => {
  const today = new Date();
  today.setHours(0, 0, 0, 0);
  const start = toLocalDate(releaseDate);
  const end = toLocalDate(endDate);

  if (end && today > end) return 'ENDED';
  if (start && today < start) return 'COMING_SOON';
  return 'NOW_SHOWING';
};

const getApiErrorMessage = (error: unknown, fallback: string) =>
  (error as ApiError).response?.data?.message || fallback;

const MoviesPage = () => {
  const [searchQuery, setSearchQuery] = useState('');
  const [allMovies, setAllMovies] = useState<MovieTableData[]>([]);
  const [searchResults, setSearchResults] = useState<MovieTableData[]>([]);
  const [loading, setLoading] = useState(true);
  const [selectedMovie, setSelectedMovie] = useState<MovieTableData | null>(null);
  const [modalMode, setModalMode] = useState<ModalMode>('');
  const [currentPage, setCurrentPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [isSearching, setIsSearching] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<MovieTableData | null>(null);
  const [formData, setFormData] = useState<MovieFormData>(defaultFormData);
  const [statusFilter, setStatusFilter] = useState<MovieStatus | 'ALL'>('ALL');
  const [genreOptions, setGenreOptions] = useState<SelectOption[]>([]);
  const [directorOptions, setDirectorOptions] = useState<SelectOption[]>([]);
  const [actorOptions, setActorOptions] = useState<SelectOption[]>([]);
  const searchTimerRef = useRef<number | undefined>(undefined);
  const searchReqIdRef = useRef(0);

  const mapMovie = useCallback((movie: Movie): MovieTableData => ({
    ...movie,
    key: movie.id,
    author: movie.directorName || movie.author || '',
    duration: movie.durationMinutes || movie.duration || 0,
    image: movie.posterUrl || movie.image || '',
    trailer: movie.trailerUrl || movie.trailer || '',
    status: getMovieStatusByDates(movie.releaseDate, movie.endDate),
  }), []);

  const fetchMovies = useCallback(async (page = 1) => {
    setLoading(true);
    try {
      const data = await AdminApis.movies.getAll(page);
      setAllMovies((data.movies.filter(Boolean) as unknown as Movie[]).map(mapMovie));
      setCurrentPage(page);
      const pages = Math.ceil(data.total / ITEMS_PER_PAGE);
      setTotalPages(pages > 0 ? pages : 1);
    } catch {
      message.error('Không thể tải danh sách phim');
    } finally {
      setLoading(false);
    }
  }, [mapMovie]);

  const fetchMovieOptions = useCallback(async () => {
    try {
      const [genreData, directors, actors] = await Promise.all([
        AdminApis.genres.getAlls(),
        AdminApis.directors.getAll(),
        AdminApis.actors.getAll(),
      ]);

      setGenreOptions((genreData.genres || []).map((genre: { id: number | string; name: string }) => ({
        label: genre.name,
        value: Number(genre.id),
      })).filter((option: SelectOption) => Number.isFinite(option.value) && option.label));
      setDirectorOptions((directors || []).map((director: { id: number | string; name?: string; fullName?: string }) => ({
        label: director.name || director.fullName || '',
        value: Number(director.id),
      })).filter((option: SelectOption) => Number.isFinite(option.value) && option.label));
      setActorOptions((actors || []).map((actor: { id: number | string; name?: string; fullName?: string }) => ({
        label: actor.name || actor.fullName || '',
        value: Number(actor.id),
      })).filter((option: SelectOption) => Number.isFinite(option.value) && option.label));
    } catch {
      message.error('Khong the tai danh sach dao dien, dien vien hoac the loai');
    }
  }, []);

  const runSearch = useCallback(async (value: string) => {
    const reqId = ++searchReqIdRef.current;
    setIsSearching(true);
    setLoading(true);
    try {
      const data = await AdminApis.movies.search(value.trim());
      if (reqId !== searchReqIdRef.current) return;
      setSearchResults((data.movies.filter(Boolean) as unknown as Movie[]).map(mapMovie));
    } catch {
      if (reqId !== searchReqIdRef.current) return;
      message.error('Lỗi khi tìm kiếm phim');
      setSearchResults([]);
    } finally {
      if (reqId === searchReqIdRef.current) {
        setLoading(false);
      }
    }
  }, [mapMovie]);

  const handleSearch = (value: string) => {
    setSearchQuery(value);
    setCurrentPage(1);

    if (searchTimerRef.current !== undefined) {
      window.clearTimeout(searchTimerRef.current);
    }

    if (value.trim() === '' && statusFilter === 'ALL') {
      searchReqIdRef.current += 1;
      setIsSearching(false);
      setSearchResults([]);
      return;
    }

    searchTimerRef.current = window.setTimeout(() => {
      void runSearch(value);
    }, 350);
  };

  useEffect(() => {
    const timer = window.setTimeout(() => {
      if (statusFilter !== 'ALL') {
        void runSearch(searchQuery);
      } else if (searchQuery.trim() === '') {
        setIsSearching(false);
        setSearchResults([]);
      }
    }, 0);
    return () => window.clearTimeout(timer);
  }, [statusFilter, runSearch, searchQuery]);

  useEffect(() => {
    const timeoutId = window.setTimeout(() => {
      void fetchMovies(1);
      void fetchMovieOptions();
    }, 0);

    return () => {
      window.clearTimeout(timeoutId);
      if (searchTimerRef.current !== undefined) {
        window.clearTimeout(searchTimerRef.current);
      }
    };
  }, [fetchMovies, fetchMovieOptions]);

  const openViewModal = async (movie: MovieTableData) => {
    try {
      const detail = await AdminApis.movies.getById(movie.id);
      setSelectedMovie(mapMovie((detail || movie) as unknown as Movie));
    } catch {
      setSelectedMovie(movie);
    }
    setModalMode('view');
  };

  const openAddModal = () => {
    setSelectedMovie(null);
    setFormData(defaultFormData);
    setModalMode('add');
  };

  const openEditModal = async (movie: MovieTableData) => {
    let editableMovie = movie;
    try {
      const detail = await AdminApis.movies.getById(movie.id);
      editableMovie = mapMovie((detail || movie) as unknown as Movie);
    } catch {
      message.warning('Không thể tải chi tiết phim, đang dùng dữ liệu hiện tại');
    }

    setSelectedMovie(editableMovie);
    setFormData({
      title: editableMovie.title || '',
      description: editableMovie.description || '',
      durationMinutes: editableMovie.durationMinutes || editableMovie.duration || 90,
      releaseDate: editableMovie.releaseDate || '',
      endDate: editableMovie.endDate || '',
      ageLimit: editableMovie.ageLimit ?? 0,
      posterUrl: editableMovie.posterUrl || editableMovie.image || '',
      trailerUrl: editableMovie.trailerUrl || editableMovie.trailer || '',
      status: getMovieStatusByDates(editableMovie.releaseDate, editableMovie.endDate),
      country: editableMovie.country || '',
      directorId: editableMovie.directorId ? String(editableMovie.directorId) : '',
      genreIds: editableMovie.genreIds?.map(Number).filter(Number.isFinite) || [],
      actorIds: editableMovie.actorIds?.map(Number).filter(Number.isFinite) || [],
    });
    setModalMode('edit');
  };

  const closeModal = () => {
    setModalMode('');
    setSelectedMovie(null);
    setFormData(defaultFormData);
  };

  const handleSubmit = async (event: React.FormEvent) => {
    event.preventDefault();

    if (
      !formData.title.trim()
      || !formData.description.trim()
      || !formData.releaseDate
      || !formData.endDate
      || formData.durationMinutes <= 0
      || formData.ageLimit < 0
      || !formData.posterUrl.trim()
      || !formData.trailerUrl.trim()
      || !formData.country.trim()
      || !formData.directorId
      || formData.genreIds.length === 0
      || formData.actorIds.length === 0
    ) {
      message.warning('Vui lòng nhập đầy đủ thông tin phim hợp lệ');
      return;
    }

    const releaseDate = toLocalDate(formData.releaseDate);
    const endDate = toLocalDate(formData.endDate);
    if (!releaseDate || !endDate || endDate < releaseDate) {
      message.warning('Ngày kết thúc chiếu phải sau hoặc bằng ngày bắt đầu chiếu');
      return;
    }

    const payload = {
      ...formData,
      status: getMovieStatusByDates(formData.releaseDate, formData.endDate),
      directorId: Number(formData.directorId),
      genreIds: formData.genreIds,
      actorIds: formData.actorIds,
    };

    try {
      if (modalMode === 'edit' && selectedMovie) {
        await AdminApis.movies.update(selectedMovie.id, payload);
        message.success('Cập nhật phim thành công');
      } else {
        await AdminApis.movies.create(payload);
        message.success('Thêm phim thành công');
      }

      closeModal();
      await fetchMovies(currentPage);
      if (isSearching || statusFilter !== 'ALL') {
        await runSearch(searchQuery);
      }
    } catch (error: unknown) {
      message.error(getApiErrorMessage(error, 'Không thể lưu thông tin phim'));
    }
  };

  const handleDelete = async () => {
    if (!deleteTarget) return;

    try {
      await AdminApis.movies.delete(deleteTarget.id);
      message.success('Xóa phim thành công');
      setDeleteTarget(null);
      const nextPage = allMovies.length === 1 && currentPage > 1 ? currentPage - 1 : currentPage;
      await fetchMovies(nextPage);
      if (isSearching || statusFilter !== 'ALL') {
        await runSearch(searchQuery);
      }
    } catch (error: unknown) {
      message.error(getApiErrorMessage(error, 'Không thể xóa phim'));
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
        return 'bg-green-500/20 text-green-500';
      case 'COMING_SOON':
        return 'bg-yellow-500/20 text-yellow-500';
      case 'ENDED':
        return 'bg-red-500/20 text-red-500';
      default:
        return 'bg-red-500/20 text-red-500';
    }
  };

  const displayMovies = (isSearching ? searchResults : allMovies).filter(
    (movie) => statusFilter === 'ALL' || movie.status === statusFilter,
  );

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row gap-4 justify-between items-start sm:items-center">
        <button
          onClick={openAddModal}
          className="bg-[#e50914] hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all flex items-center gap-2 shadow-lg shadow-red-900/30"
        >
          <Plus size={18} />
          Thêm phim mới
        </button>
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
        <select
          value={statusFilter}
          onChange={(e) => setStatusFilter(e.target.value as MovieStatus | 'ALL')}
          className="bg-dark-300 border border-dark-100 rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-primary"
        >
          <option value="ALL">Tất cả trạng thái</option>
          <option value="COMING_SOON">Sắp chiếu</option>
          <option value="NOW_SHOWING">Đang chiếu</option>
          <option value="ENDED">Đã kết thúc</option>
        </select>
      </div>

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
                  <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Ngày bắt đầu chiếu</th>
                  <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Ngày kết thúc</th>
                  <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Đạo diễn</th>
                  <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">Trạng thái</th>
                  <th className="text-center px-6 py-4 text-gray-400 font-semibold text-sm">Thao tác</th>
                </tr>
              </thead>
              <tbody>
                {displayMovies.map((movie) => (
                  <tr key={movie.id} className="border-b border-dark-100 hover:bg-dark-200/50 transition-colors">
                    <td className="px-6 py-4 text-white font-medium">{movie.title}</td>
                    <td className="px-6 py-4 text-gray-300">{movie.duration || '-'} phút</td>
                    <td className="px-6 py-4 text-gray-300">{formatDate(movie.releaseDate)}</td>
                    <td className="px-6 py-4 text-gray-300">{formatDate(movie.endDate)}</td>
                    <td className="px-6 py-4 text-gray-300">{movie.directorName || movie.author || '-'}</td>
                    <td className="px-6 py-4">
                      <span className={`inline-flex items-center gap-1 px-3 py-1 rounded-full text-xs font-semibold ${getStatusColor(movie.status)}`}>
                        {movie.status === 'NOW_SHOWING' ? <CheckCircle size={12} /> : <Clock size={12} />}
                        {getStatusLabel(movie.status)}
                      </span>
                    </td>
                    <td className="px-6 py-4">
                      <div className="flex items-center justify-center gap-2">
                        <button onClick={() => openViewModal(movie)} className="p-2 hover:bg-dark-100 rounded-lg transition-colors text-blue-500" title="Xem chi tiết">
                          <Eye size={16} />
                        </button>
                        <button onClick={() => openEditModal(movie)} className="p-2 hover:bg-dark-100 rounded-lg transition-colors text-yellow-500" title="Sửa phim">
                          <Edit size={16} />
                        </button>
                        <button onClick={() => setDeleteTarget(movie)} className="p-2 hover:bg-dark-100 rounded-lg transition-colors text-red-500" title="Xóa phim">
                          <Trash2 size={16} />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>

            {!isSearching && totalPages > 1 && (
              <div className="bg-dark-200 border-t border-dark-100 px-6 py-4 flex justify-between items-center">
                <span className="text-gray-400 text-sm">Trang {currentPage} / {totalPages}</span>
                <div className="flex gap-2">
                  <button
                    onClick={() => fetchMovies(currentPage - 1)}
                    disabled={currentPage === 1}
                    className="px-4 py-2 bg-dark-100 hover:bg-dark-100/80 disabled:bg-dark-100/50 disabled:cursor-not-allowed text-white rounded-lg font-semibold transition-colors"
                  >
                    Trước
                  </button>
                  <button
                    onClick={() => fetchMovies(currentPage + 1)}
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

      {modalMode === 'view' && selectedMovie && (
        <MovieDetailModal movie={selectedMovie} onClose={closeModal} getStatusLabel={getStatusLabel} getStatusColor={getStatusColor} />
      )}

      {(modalMode === 'add' || modalMode === 'edit') && (
        <MovieFormModal
          mode={modalMode}
          formData={formData}
          onClose={closeModal}
          onSubmit={handleSubmit}
          onChange={(name, value) => setFormData((prev) => ({ ...prev, [name]: value }))}
          genreOptions={genreOptions}
          directorOptions={directorOptions}
          actorOptions={actorOptions}
        />
      )}

      {deleteTarget && (
        <div className="fixed inset-0 z-50 bg-[#0f1115]/90 flex items-center justify-center p-4">
          <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-md p-6">
            <div className="flex items-center gap-3 mb-4">
              <AlertTriangle className="text-red-500" size={24} />
              <h3 className="text-xl font-bold text-white">Xác nhận xóa</h3>
            </div>
            <p className="text-gray-300 mb-6">Bạn có chắc chắn muốn xóa phim "{deleteTarget.title}"?</p>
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

const MovieDetailModal = ({
  movie,
  onClose,
  getStatusLabel,
  getStatusColor,
}: {
  movie: MovieTableData;
  onClose: () => void;
  getStatusLabel: (status: string) => string;
  getStatusColor: (status: string) => string;
}) => (
  <div className="fixed inset-0 z-50 bg-gray-900/70 flex items-center justify-center p-4">
    <div className="bg-[#202020] border border-[#303030] rounded-lg w-full max-w-4xl h-[90vh] flex flex-col">
      <div className="flex-shrink-0 bg-dark-200 border-b border-dark-100 px-6 py-4 flex justify-between items-center">
        <h2 className="text-white font-bold text-xl">Chi tiết phim</h2>
        <button onClick={onClose} className="text-gray-400 hover:text-white transition-colors">
          <X size={24} />
        </button>
      </div>
      <div className="flex-1 overflow-y-auto px-6 py-6 space-y-6">
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          {movie.image && <img src={movie.image} alt={movie.title} className="w-full rounded-lg object-cover aspect-[2/3]" />}
          <div className="md:col-span-2 space-y-4">
            <h3 className="text-white text-2xl font-bold">{movie.title}</h3>
            <span className={`inline-block px-3 py-1 rounded-full text-sm font-semibold ${getStatusColor(movie.status)}`}>
              {getStatusLabel(movie.status)}
            </span>
            <p className="text-gray-300 text-sm leading-relaxed whitespace-pre-wrap">{movie.description || '-'}</p>
          </div>
        </div>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <InfoItem label="Đạo diễn" value={movie.directorName || movie.author} />
          <InfoItem label="Diễn viên" value={movie.actorNames?.join(', ')} />
          <InfoItem label="Thể loại" value={movie.genreNames?.join(', ')} />
          <InfoItem label="Thời lượng" value={movie.duration ? `${movie.duration} phút` : '-'} />
          <InfoItem label="Ngày bắt đầu chiếu" value={formatDate(movie.releaseDate)} />
          <InfoItem label="Ngày kết thúc chiếu" value={formatDate(movie.endDate)} />
          <InfoItem label="Quốc gia" value={movie.country} />
          <InfoItem label="Giới hạn tuổi" value={movie.ageLimit !== undefined ? `${movie.ageLimit}+` : movie.ageRating} />
          <InfoItem label="Trailer" value={movie.trailer || movie.trailerUrl} />
          <InfoItem label="Ngày tạo" value={formatDate(movie.createdAt)} />
          <InfoItem label="Ngày cập nhật" value={formatDate(movie.updatedAt)} />
        </div>
      </div>
      <div className="flex-shrink-0 bg-dark-200 border-t border-dark-100 px-6 py-4 flex justify-end">
        <button onClick={onClose} className="px-6 py-2 bg-dark-100 hover:bg-dark-100/80 text-white rounded-lg font-semibold transition-colors">
          Đóng
        </button>
      </div>
    </div>
  </div>
);

const MovieFormModal = ({
  mode,
  formData,
  onClose,
  onSubmit,
  onChange,
  genreOptions,
  directorOptions,
  actorOptions,
}: {
  mode: 'add' | 'edit';
  formData: MovieFormData;
  onClose: () => void;
  onSubmit: (event: React.FormEvent) => void;
  onChange: (name: keyof MovieFormData, value: string | number | number[]) => void;
  genreOptions: SelectOption[];
  directorOptions: SelectOption[];
  actorOptions: SelectOption[];
}) => (
  <div className="fixed inset-0 z-50 bg-[#0f1115]/90 flex items-center justify-center p-4">
    <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-3xl max-h-[90vh] overflow-y-auto">
      <div className="flex items-center justify-between p-6 border-b border-dark-100">
        <h2 className="text-2xl font-bold text-white">{mode === 'add' ? 'Thêm phim mới' : 'Sửa phim'}</h2>
        <button onClick={onClose} className="p-2 hover:bg-dark-200 rounded-lg transition-colors text-gray-400 hover:text-white">
          <X size={20} />
        </button>
      </div>
      <form onSubmit={onSubmit} className="p-6 space-y-5">
        <FormInput label="Tên phim" value={formData.title} required onChange={(value) => onChange('title', value)} />
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <FormInput label="Thời lượng (phút)" type="number" value={formData.durationMinutes} required onChange={(value) => onChange('durationMinutes', Number(value))} />
          <FormInput label="Ngày bắt đầu chiếu" type="date" value={formData.releaseDate} required onChange={(value) => onChange('releaseDate', value)} />
          <FormInput label="Ngày kết thúc chiếu" type="date" value={formData.endDate} required onChange={(value) => onChange('endDate', value)} />
          <FormInput label="Quốc gia" value={formData.country} required onChange={(value) => onChange('country', value)} />
          <FormInput label="Giới hạn tuổi" type="number" value={formData.ageLimit} required onChange={(value) => onChange('ageLimit', Number(value))} />
          <SelectInput label="Đạo diễn" value={formData.directorId} options={directorOptions} required onChange={(value) => onChange('directorId', value)} />
        </div>
        <FormInput label="Poster URL" value={formData.posterUrl} required onChange={(value) => onChange('posterUrl', value)} />
        <FormInput label="Trailer URL" value={formData.trailerUrl} required onChange={(value) => onChange('trailerUrl', value)} />
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <MultiSelectInput label="Thể loại" value={formData.genreIds} options={genreOptions} required onChange={(value) => onChange('genreIds', value)} />
          <MultiSelectInput label="Diễn viên" value={formData.actorIds} options={actorOptions} required onChange={(value) => onChange('actorIds', value)} />
        </div>
        <div>
          <label className="block text-white font-medium mb-2">Mô tả</label>
          <textarea
            value={formData.description}
            onChange={(event) => onChange('description', event.target.value)}
            required
            rows={4}
            className="w-full bg-dark-200 border border-dark-100 rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914] resize-none"
          />
        </div>
        <div className="flex gap-4 pt-4 border-t border-dark-100">
          <button type="button" onClick={onClose} className="flex-1 bg-dark-200 hover:bg-dark-100 text-white px-6 py-2.5 rounded-lg font-semibold transition-all">
            Hủy
          </button>
          <button type="submit" className="flex-1 bg-[#e50914] hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all">
            {mode === 'add' ? 'Thêm phim' : 'Cập nhật'}
          </button>
        </div>
      </form>
    </div>
  </div>
);

const FormInput = ({
  label,
  value,
  onChange,
  type = 'text',
  required = false,
  placeholder = '',
}: {
  label: string;
  value: string | number;
  onChange: (value: string) => void;
  type?: string;
  required?: boolean;
  placeholder?: string;
}) => (
  <div>
    <label className="block text-white font-medium mb-2">
      {label} {required && <span className="text-red-500">*</span>}
    </label>
    <input
      type={type}
      value={value}
      required={required}
      placeholder={placeholder}
      onChange={(event) => onChange(event.target.value)}
      className="w-full bg-dark-200 border border-dark-100 rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914]"
    />
  </div>
);

const SelectInput = ({
  label,
  value,
  options,
  onChange,
  required = false,
}: {
  label: string;
  value: string;
  options: SelectOption[];
  onChange: (value: string) => void;
  required?: boolean;
}) => (
  <div>
    <label className="block text-white font-medium mb-2">
      {label} {required && <span className="text-red-500">*</span>}
    </label>
    <select
      value={value}
      required={required}
      onChange={(event) => onChange(event.target.value)}
      className="w-full bg-dark-200 border border-dark-100 rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914]"
    >
      <option value="">Chọn {label.toLowerCase()}</option>
      {options.map((option) => (
        <option key={option.value} value={option.value}>
          {option.label}
        </option>
      ))}
    </select>
  </div>
);

const MultiSelectInput = ({
  label,
  value,
  options,
  onChange,
  required = false,
}: {
  label: string;
  value: number[];
  options: SelectOption[];
  onChange: (value: number[]) => void;
  required?: boolean;
}) => (
  <div>
    <label className="block text-white font-medium mb-2">
      {label} {required && <span className="text-red-500">*</span>}
    </label>
    <select
      multiple
      value={value.map(String)}
      onChange={(event) => {
        const selected = Array.from(event.target.selectedOptions)
          .map((option) => Number(option.value))
          .filter((item) => Number.isFinite(item) && item > 0);
        onChange(selected);
      }}
      className="w-full min-h-32 bg-dark-200 border border-dark-100 rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914]"
    >
      {options.map((option) => (
        <option key={option.value} value={option.value}>
          {option.label}
        </option>
      ))}
    </select>
    <p className="text-xs text-gray-400 mt-1">Giữ Ctrl để chọn nhiều mục</p>
  </div>
);

function InfoItem({ label, value }: { label: string; value?: string }) {
  return (
    <div className="bg-dark-200 rounded-lg p-4">
      <p className="text-gray-400 text-sm mb-1">{label}</p>
      <p className="text-white font-semibold break-words">{value || '-'}</p>
    </div>
  );
}

export default MoviesPage;
