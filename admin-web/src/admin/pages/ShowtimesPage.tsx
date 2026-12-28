import React, { useState, useEffect } from "react";
import {
  Plus,
  Search,
  Edit,
  Trash2,
  Calendar,
  Clock,
  X,
  AlertTriangle,
} from "lucide-react";
import type { Showtime } from "../../types/models";
import type { ShowtimeStatus } from "../../types/enum_type/ShowtimeStatus";
import { createPortal } from "react-dom";
import { ShowtimeApis } from "../apis/cores/movies.apis";
import { AdminApis } from "../apis";
import { message } from "antd";

interface MovieOption {
  id: string;
  title: string;
  releaseDate?: string;
  endDate?: string;
}

type MovieApiItem = {
  id: string | number;
  title: string;
  releaseDate?: string;
  endDate?: string;
  end_date?: string;
};

type ScreenroomOption = {
  id: string;
  name: string;
  theaterId: string;
};

type TheaterApiItem = {
  id: string | number;
  name: string;
};

const SHOWTIME_STATUS_LABELS: Record<ShowtimeStatus, string> = {
  SCHEDULED: "Sắp chiếu",
  ONGOING: "Đang chiếu",
  ENDED: "Đã kết thúc",
  CANCELLED: "Đã hủy",
};

const getShowtimeStatusClass = (status?: ShowtimeStatus) => {
  switch (status) {
    case "ONGOING":
      return "bg-green-900/20 text-green-400 border-green-900/30";
    case "SCHEDULED":
      return "bg-blue-900/20 text-blue-400 border-blue-900/30";
    case "CANCELLED":
      return "bg-red-900/20 text-red-400 border-red-900/30";
    default:
      return "bg-gray-800 text-gray-300 border-gray-700";
  }
};

const parseLocalDate = (value: string): Date => {
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(value.trim());
  if (m) {
    return new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]), 0, 0, 0, 0);
  }
  const parsed = new Date(value);
  parsed.setHours(0, 0, 0, 0);
  return parsed;
};

interface AddShowtimeModalProps {
  isOpen: boolean;
  isEditMode: boolean;
  formData: {
    startDate: string;
    movieId: string;
    screenroomId: string;
    theaterId: string;
    timeSlot: string;
    basePrice: string;
    status: ShowtimeStatus;
  };
  errors: Record<string, string>;
  movies: MovieOption[];
  screenrooms: { id: string; name: string }[];
  theaters: { id: string; name: string }[];
  isLoadingMovies: boolean;
  submitting: boolean;
  onClose: () => void;
  onChange: (
    e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>
  ) => void;
  onSubmit: (e: React.FormEvent) => void;
}

const AddShowtimeModal = ({
  isOpen,
  isEditMode,
  formData,
  errors,
  movies,
  screenrooms,
  theaters,
  isLoadingMovies,
  submitting,
  onClose,
  onChange,
  onSubmit,
}: AddShowtimeModalProps) => {
  if (!isOpen) return null;

  return createPortal(
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115]">
      <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-2xl mx-4 max-h-[90vh] overflow-y-auto">
        {/* Header */}
        <div className="flex items-center justify-between p-6 border-b border-dark-100">
          <h2 className="text-2xl font-bold text-white flex items-center gap-2">
            <Calendar className="text-[#e50914]" size={24} />
            {isEditMode ? "Sửa lịch chiếu" : "Thêm lịch chiếu mới"}
          </h2>
          <button
            onClick={onClose}
            className="p-2 hover:bg-dark-200 rounded-lg transition-colors text-gray-400 hover:text-white"
          >
            <X size={20} />
          </button>
        </div>

        {/* Form */}
        <form onSubmit={onSubmit} className="p-6 space-y-6">
          {/* Ngày bắt đầu và kết thúc */}
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-white font-medium mb-2">
                Ngày bắt đầu <span className="text-red-500">*</span>
              </label>
              <input
                type="date"
                name="startDate"
                value={formData.startDate}
                onChange={onChange}
                className={`w-full bg-dark-200 border ${
                  errors.startDate ? "border-red-500" : "border-dark-100"
                } rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914]`}
              />
              {errors.startDate && (
                <p className="mt-1 text-sm text-red-500">{errors.startDate}</p>
              )}
            </div>
            <div>
              <label className="block text-white font-medium mb-2">
                Giá vé nền (VNĐ) <span className="text-red-500">*</span>
              </label>
              <input
                type="number"
                name="basePrice"
                value={formData.basePrice}
                onChange={onChange}
                min="0"
                step="1000"
                className={`w-full bg-dark-200 border ${
                  errors.basePrice ? "border-red-500" : "border-dark-100"
                } rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914]`}
                placeholder="Nhập giá vé nền"
              />
              {errors.basePrice && (
                <p className="mt-1 text-sm text-red-500">{errors.basePrice}</p>
              )}
            </div>
          </div>

          {/* Phim */}
          <div>
            <label className="block text-white font-medium mb-2">
              Phim <span className="text-red-500">*</span>
            </label>
            <select
              name="movieId"
              value={formData.movieId}
              onChange={onChange}
              disabled={isLoadingMovies}
              className={`w-full bg-white border ${
                errors.movieId ? "border-red-500" : "border-gray-300"
              } rounded-lg px-4 py-2.5 text-black focus:outline-none focus:border-[#e50914]`}
            >
              <option value="">-- Chọn phim --</option>
              {movies.map((movie) => (
                <option key={movie.id} value={movie.id} className="text-black">
                  {movie.title}
                </option>
              ))}
            </select>
            {errors.movieId && (
              <p className="mt-1 text-sm text-red-500">{errors.movieId}</p>
            )}
          </div>

          {/* Rạp chiếu */}
          <div>
            <label className="block text-white font-medium mb-2">
              Rạp chiếu <span className="text-red-500">*</span>
            </label>
            <select
              name="theaterId"
              value={formData.theaterId}
              onChange={onChange}
              className={`w-full bg-white border ${
                errors.theaterId ? "border-red-500" : "border-gray-300"
              } rounded-lg px-4 py-2.5 text-black focus:outline-none focus:border-[#e50914]`}
            >
              <option value="">-- Chọn rạp chiếu --</option>
              {theaters.map((theater) => (
                <option key={theater.id} value={theater.id} className="text-black">
                  {theater.name}
                </option>
              ))}
            </select>
            {errors.theaterId && (
              <p className="mt-1 text-sm text-red-500">{errors.theaterId}</p>
            )}
          </div>

          {/* Phòng chiếu */}
          <div>
            <label className="block text-white font-medium mb-2">
              Phòng chiếu <span className="text-red-500">*</span>
            </label>
            <select
              name="screenroomId"
              value={formData.screenroomId}
              onChange={onChange}
              disabled={!formData.theaterId}
              className={`w-full bg-white border ${
                errors.screenroomId ? "border-red-500" : "border-gray-300"
              } rounded-lg px-4 py-2.5 text-black focus:outline-none focus:border-[#e50914] disabled:bg-gray-100 disabled:cursor-not-allowed`}
            >
              <option value="">
                {formData.theaterId ? "-- Chọn phòng chiếu --" : "-- Vui lòng chọn rạp chiếu trước --"}
              </option>
              {screenrooms.map((room) => (
                <option key={room.id} value={room.id} className="text-black">
                  {room.name}
                </option>
              ))}
            </select>
            {errors.screenroomId && (
              <p className="mt-1 text-sm text-red-500">{errors.screenroomId}</p>
            )}
          </div>

          {/* Khung giờ */}
          <div>
            <label className="block text-white font-medium mb-2">
              Khung giờ <span className="text-red-500">*</span>
            </label>
            <input
              type="time"
              name="timeSlot"
              value={formData.timeSlot}
              onChange={onChange}
              className={`w-full bg-dark-200 border ${
                errors.timeSlot ? "border-red-500" : "border-dark-100"
              } rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914]`}
            />
            {errors.timeSlot && (
              <p className="mt-1 text-sm text-red-500">{errors.timeSlot}</p>
            )}
          </div>

          {isEditMode && (
            <div>
              <label className="block text-white font-medium mb-2">Trạng thái</label>
              <select
                name="status"
                value={formData.status}
                onChange={onChange}
                className="w-full bg-white border border-gray-300 rounded-lg px-4 py-2.5 text-black focus:outline-none focus:border-[#e50914]"
              >
                <option value="SCHEDULED">Sắp chiếu</option>
                <option value="ONGOING">Đang chiếu</option>
                <option value="ENDED">Đã kết thúc</option>
                <option value="CANCELLED">Đã hủy</option>
              </select>
            </div>
          )}

          {/* Buttons */}
          <div className="flex gap-4 pt-4 border-t border-dark-100">
            <button
              type="button"
              onClick={onClose}
              disabled={submitting}
              className="flex-1 bg-dark-200 hover:bg-dark-100 text-white px-6 py-2.5 rounded-lg font-semibold transition-all disabled:opacity-50 disabled:cursor-not-allowed"
            >
              Hủy
            </button>
            <button
              type="submit"
              disabled={submitting}
              className="flex-1 bg-[#e50914] hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {submitting ? "Đang lưu..." : isEditMode ? "Cập nhật" : "Thêm lịch chiếu"}
            </button>
          </div>
        </form>
      </div>
    </div>,
    document.body
  );
};

const ShowtimesPage = () => {
  const [searchQuery, setSearchQuery] = useState("");
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [editingShowtimeId, setEditingShowtimeId] = useState<string | null>(
    null
  );
  const [showtimes, setShowtimes] = useState<
    (Showtime & { movieTitle?: string; screenroomName?: string })[]
  >([]);
  const [theaters, setTheaters] = useState<{ id: string; name: string }[]>([]);
  const [formData, setFormData] = useState({
    startDate: "",
    movieId: "",
    screenroomId: "",
    theaterId: "",
    timeSlot: "",
    basePrice: "",
    status: "SCHEDULED" as ShowtimeStatus,
  });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [movies, setMovies] = useState<MovieOption[]>([]);
  const [isLoadingMovies, setIsLoadingMovies] = useState(false);
  const [isLoadingShowtimes, setIsLoadingShowtimes] = useState(true);
  const [deleteConfirmId, setDeleteConfirmId] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [currentPage, setCurrentPage] = useState(1);
  const [statusFilter, setStatusFilter] = useState<ShowtimeStatus | "ALL">("ALL");
  const ITEMS_PER_PAGE = 10;
  // Fetch movies from local database
  useEffect(() => {
    const fetchMovies = async () => {
      setIsLoadingMovies(true);
      try {
        const data = await AdminApis.movies.search("");
        const transformedMovies: MovieOption[] = ((data.movies || []) as MovieApiItem[]).map((m) => ({
          id: String(m.id),
          title: m.title,
          releaseDate: m.releaseDate,
          endDate: m.endDate || m.end_date,
        }));
        // Sort by title
        transformedMovies.sort((a, b) => a.title.localeCompare(b.title));
        setMovies(transformedMovies);
      } catch (error) {
        console.error("Error fetching local movies:", error);
        setMovies([]);
      } finally {
        setIsLoadingMovies(false);
      }
    };
    fetchMovies();
  }, []);

  // Fetch showtimes on mount - load ngay không chờ movies
  useEffect(() => {
    const fetchShowtimes = async () => {
      setIsLoadingShowtimes(true);
      try {
        const data = await ShowtimeApis.getShowtimes();
        // Map data với movieTitle và screenroomName - sẽ update lại khi movies load xong
        const mappedData = (data || []).map(
          (
            showtime: Showtime & {
              movie?: { title: string };
              screenroom?: { name: string };
              movieTitle?: string;
              screenroomName?: string;
            }
          ) => {
            return {
              ...showtime,
              movieTitle:
                showtime.movie?.title || showtime.movieTitle || `Phim #${showtime.movieId}`,
              screenroomName:
                showtime.screenroom?.name ||
                showtime.screenroomName ||
                `Phòng ${showtime.screenroomId}`,
            };
          }
        );
        setShowtimes(mappedData);
      } catch (error) {
        console.error("Error fetching showtimes:", error);
      } finally {
        setIsLoadingShowtimes(false);
      }
    };

    fetchShowtimes();
  }, []);

  // Function to refresh showtimes (for use in handlers)
  const refreshShowtimes = async () => {
    try {
      const data = await ShowtimeApis.getShowtimes();
      const mappedData = (data || []).map(
        (
          showtime: Showtime & {
            movie?: { title: string };
            screenroom?: { name: string };
            movieTitle?: string;
            screenroomName?: string;
          }
        ) => {
          const movie = movies.find((m) => m.id === showtime.movieId);
          const movieTitle =
            showtime.movie?.title ||
            showtime.movieTitle ||
            movie?.title ||
            `Movie ${showtime.movieId}`;

          return {
            ...showtime,
            movieTitle: movieTitle,
            screenroomName:
              showtime.screenroom?.name ||
              showtime.screenroomName ||
              `Phòng ${showtime.screenroomId}`,
          };
        }
      );
      setShowtimes(mappedData);
    } catch (error) {
      console.error("Error fetching showtimes:", error);
    }
  };

  // Fetch theaters from API
  useEffect(() => {
    const fetchTheaters = async () => {
      try {
        const data = await AdminApis.theaters.getAll();
        setTheaters(((data || []) as TheaterApiItem[]).map((t) => ({
          id: String(t.id),
          name: t.name
        })));
      } catch (error) {
        console.error("Error fetching theaters:", error);
      }
    };
    fetchTheaters();
  }, []);

  // Fetch screenrooms from API
  const [screenroomsFromApi, setScreenroomsFromApi] = useState<ScreenroomOption[]>([]);

  useEffect(() => {
    const fetchScreenrooms = async () => {
      try {
        const data = await AdminApis.screens.getAll();
        setScreenroomsFromApi((data || []).map((s) => ({
          id: String(s.id),
          name: s.name,
          theaterId: String(s.cinemaId)
        })));
      } catch (error) {
        console.error("Error fetching screenrooms:", error);
      }
    };
    fetchScreenrooms();
  }, []);

  const handleChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>
  ) => {
    const { name, value } = e.target;
    if (name === "theaterId") {
      setFormData(prev => ({
        ...prev,
        theaterId: value,
        screenroomId: ""
      }));
    } else {
      setFormData(prev => ({
        ...prev,
        [name]: value
      }));
    }
    if (errors[name]) {
      setErrors({ ...errors, [name]: "" });
    }
  };

  const validate = () => {
    const newErrors: Record<string, string> = {};

    if (!formData.startDate.trim()) {
      newErrors.startDate = "Vui lòng chọn ngày bắt đầu";
    }
    // Validate against movie release date
    if (formData.movieId && formData.startDate) {
      const selectedMovie = movies.find((m) => m.id === formData.movieId);
      if (selectedMovie && selectedMovie.releaseDate) {
        const releaseDate = parseLocalDate(selectedMovie.releaseDate);
        const startDate = parseLocalDate(formData.startDate);

        if (startDate < releaseDate) {
          newErrors.startDate = `Ngày chiếu không được trước ngày khởi chiếu của phim (${releaseDate.toLocaleDateString("vi-VN")})`;
        }
      }
      if (selectedMovie && selectedMovie.endDate) {
        const endDate = parseLocalDate(selectedMovie.endDate);
        const startDate = parseLocalDate(formData.startDate);

        if (startDate > endDate) {
          newErrors.startDate = `Ngày chiếu không được sau ngày kết thúc chiếu của phim (${endDate.toLocaleDateString("vi-VN")})`;
        }
      }
    }

    if (!formData.movieId) {
      newErrors.movieId = "Vui lòng chọn phim";
    }
    if (!formData.theaterId) {
      newErrors.theaterId = "Vui lòng chọn rạp chiếu";
    }
    if (!formData.screenroomId) {
      newErrors.screenroomId = "Vui lòng chọn phòng chiếu";
    }
    if (!formData.timeSlot.trim()) {
      newErrors.timeSlot = "Vui lòng chọn khung giờ";
    }
    if (!formData.basePrice.trim()) {
      newErrors.basePrice = "Vui lòng nhập giá vé nền";
    } else {
      const basePrice = Number(formData.basePrice);
      if (!Number.isFinite(basePrice) || basePrice < 0) {
        newErrors.basePrice = "Giá vé nền phải là số lớn hơn hoặc bằng 0";
      }
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (submitting || !validate()) {
      return;
    }

    setSubmitting(true);
    try {
      const startDateTime = `${formData.startDate}T${formData.timeSlot}:00`;
      const basePrice = Number(formData.basePrice);

      if (editingShowtimeId) {
        await ShowtimeApis.updateShowtime(editingShowtimeId, {
          movieId: formData.movieId,
          screenroomId: formData.screenroomId,
          startTime: startDateTime,
          basePrice,
          status: formData.status,
        });
        message.success("Cập nhật suất chiếu thành công");
      } else {
        await ShowtimeApis.createShowtime({
          movieId: formData.movieId,
          screenroomId: formData.screenroomId,
          startTime: startDateTime,
          basePrice,
        });
        message.success("Tạo suất chiếu thành công");
      }

      await refreshShowtimes();
      handleClose();
    } catch (error: unknown) {
      console.error("Error saving showtime:", error);
      const errorMessage =
        (
          error as {
            response?: { data?: { message?: string } };
            message?: string;
          }
        )?.response?.data?.message ||
        (error as { message?: string })?.message ||
        "Có lỗi xảy ra khi lưu lịch chiếu";
      message.error(errorMessage);
    } finally {
      setSubmitting(false);
    }
  };

  const handleEdit = (
    showtime: Showtime & { movieTitle?: string; screenroomName?: string }
  ) => {
    const startDate = new Date(showtime.startTime);
    const room = screenroomsFromApi.find((item) => item.id === showtime.screenroomId);
    const theaterId = room ? room.theaterId : "";

    setFormData({
      startDate: `${startDate.getFullYear()}-${String(startDate.getMonth() + 1).padStart(2, "0")}-${String(startDate.getDate()).padStart(2, "0")}`,
      movieId: showtime.movieId,
      screenroomId: showtime.screenroomId,
      theaterId: theaterId,
      timeSlot: `${String(startDate.getHours()).padStart(2, "0")}:${String(startDate.getMinutes()).padStart(2, "0")}`,
      basePrice: String(showtime.basePrice ?? ""),
      status: showtime.status || "SCHEDULED",
    });
    setEditingShowtimeId(showtime.id);
    setIsModalOpen(true);
  };

  const handleDelete = async (id: string) => {
    if (deletingId !== null) return;
    setDeletingId(id);
    try {
      await ShowtimeApis.deleteShowtime(id);
      await refreshShowtimes();
      message.success("Xóa suất chiếu thành công");
      setDeleteConfirmId(null);
    } catch (error: unknown) {
      console.error("Error deleting showtime:", error);
      const errorMessage =
        (
          error as {
            response?: { data?: { message?: string } };
            message?: string;
          }
        )?.response?.data?.message ||
        (error as { message?: string })?.message ||
        "Có lỗi xảy ra khi xóa lịch chiếu";
      message.error(errorMessage);
    } finally {
      setDeletingId(null);
    }
  };

  const handleClose = () => {
    setIsModalOpen(false);
    setEditingShowtimeId(null);
    setFormData({
      startDate: "",
      movieId: "",
      screenroomId: "",
      theaterId: "",
      timeSlot: "",
      basePrice: "",
      status: "SCHEDULED",
    });
    setErrors({});
  };

  const formatDateTime = (dateString: string) => {
    const date = new Date(dateString);
    return {
      date: date.toLocaleDateString("vi-VN"),
      time: date.toLocaleTimeString("vi-VN", {
        hour: "2-digit",
        minute: "2-digit",
      }),
    };
  };

  const displayShowtimes = showtimes.map((showtime) => {
    const movie = movies.find((item) => item.id === showtime.movieId);
    const room = screenroomsFromApi.find((item) => item.id === showtime.screenroomId);

    return {
      ...showtime,
      movieTitle:
        showtime.movie?.title ||
        movie?.title ||
        showtime.movieTitle ||
        `Movie ${showtime.movieId}`,
      screenroomName:
        showtime.screenroom?.name ||
        room?.name ||
        showtime.screenroomName ||
        `Phòng ${showtime.screenroomId}`,
    };
  });

  const filteredShowtimes = displayShowtimes.filter(
    (showtime) =>
      (statusFilter === "ALL" || showtime.status === statusFilter) &&
      (showtime.movieTitle?.toLowerCase().includes(searchQuery.toLowerCase()) ||
        showtime.screenroomName?.toLowerCase().includes(searchQuery.toLowerCase()))
  );

  const totalPages = Math.ceil(filteredShowtimes.length / ITEMS_PER_PAGE);
  const paginatedShowtimes = filteredShowtimes.slice(
    (currentPage - 1) * ITEMS_PER_PAGE,
    currentPage * ITEMS_PER_PAGE
  );

  const filteredScreenrooms = screenroomsFromApi
    .filter((sr) => sr.theaterId === formData.theaterId)
    .map((sr) => ({ id: sr.id, name: sr.name }));

  return (
    <>
      <div className="space-y-6">
        {/* Actions Bar */}
        <div className="flex flex-col sm:flex-row gap-4 items-start sm:items-center">
          <button
            onClick={() => setIsModalOpen(true)}
            className="bg-[#e50914] hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all flex items-center gap-2 shadow-lg shadow-red-900/30"
          >
            <Plus size={18} />
            Thêm lịch chiếu
          </button>
          <div className="relative flex-1 max-w-md">
            <Search
              className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400"
              size={18}
            />
            <input
              type="text"
              placeholder="Tìm kiếm lịch chiếu..."
              value={searchQuery}
               onChange={(e) => { setSearchQuery(e.target.value); setCurrentPage(1); }}
              className="w-full bg-dark-300 border border-dark-100 rounded-lg pl-10 pr-4 py-2.5 text-white placeholder-gray-500 focus:outline-none focus:border-[#e50914]"
            />
          </div>
          <select
            value={statusFilter}
            onChange={(e) => { setStatusFilter(e.target.value as ShowtimeStatus | "ALL"); setCurrentPage(1); }}
            className="bg-dark-300 border border-dark-100 rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914]"
          >
            <option value="ALL">Tất cả trạng thái</option>
            <option value="SCHEDULED">Sắp chiếu</option>
            <option value="ONGOING">Đang chiếu</option>
            <option value="ENDED">Đã kết thúc</option>
            <option value="CANCELLED">Đã hủy</option>
          </select>
        </div>

        {/* Showtimes Table */}
        <div className="bg-dark-300 border border-dark-100 rounded-lg overflow-x-auto">
          <table className="w-full">
            <thead className="bg-dark-200 border-b border-dark-100">
              <tr>
                <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">
                  Ngày bắt đầu
                </th>
                <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">
                  Ngày kết thúc
                </th>
                <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">
                  Phim
                </th>
                <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">
                  Phòng chiếu
                </th>
                <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">
                  Khung giờ
                </th>
                <th className="text-left px-6 py-4 text-gray-400 font-semibold text-sm">
                  Trạng thái
                </th>
                <th className="text-center px-6 py-4 text-gray-400 font-semibold text-sm">
                  Thao tác
                </th>
              </tr>
            </thead>
            <tbody>
              {isLoadingShowtimes ? (
                <tr>
                  <td
                    colSpan={7}
                    className="px-6 py-8 text-center text-gray-400"
                  >
                    <div className="flex items-center justify-center gap-2">
                      <div className="w-5 h-5 border-2 border-gray-400 border-t-transparent rounded-full animate-spin"></div>
                      <span>Đang tải lịch chiếu...</span>
                    </div>
                  </td>
                </tr>
              ) : filteredShowtimes.length === 0 ? (
                <tr>
                  <td
                    colSpan={7}
                    className="px-6 py-8 text-center text-gray-400"
                  >
                    Không tìm thấy lịch chiếu nào
                  </td>
                </tr>
              ) : (
                paginatedShowtimes.map((showtime) => {
                  const startDateInfo = formatDateTime(showtime.startTime);
                  const endDateInfo = formatDateTime(showtime.endTime);
                  // Chỉ hiển thị giờ bắt đầu
                  const timeSlot = startDateInfo.time;
                  return (
                    <tr
                      key={showtime.id}
                      className="border-b border-dark-100 hover:bg-dark-200/50 transition-colors"
                    >
                      <td className="px-6 py-4 text-white font-medium">
                        {startDateInfo.date}
                      </td>
                      <td className="px-6 py-4 text-white font-medium">
                        {endDateInfo.date}
                      </td>
                      <td className="px-6 py-4 text-gray-300">
                        <div
                          className="max-w-xs truncate"
                          title={showtime.movieTitle}
                        >
                          {showtime.movieTitle}
                        </div>
                      </td>
                      <td className="px-6 py-4 text-gray-300">
                        {showtime.screenroomName}
                      </td>
                      <td className="px-6 py-4">
                        <div className="flex items-center gap-2 text-gray-300">
                          <Clock size={14} />
                          {timeSlot}
                        </div>
                      </td>
                      <td className="px-6 py-4">
                        <span className={`inline-flex items-center px-3 py-1 rounded-full border text-xs font-semibold ${getShowtimeStatusClass(showtime.status)}`}>
                          {showtime.status ? SHOWTIME_STATUS_LABELS[showtime.status] || showtime.status : "N/A"}
                        </span>
                      </td>
                      <td className="px-6 py-4">
                        <div className="flex items-center justify-center gap-2">
                          <button
                            onClick={() => handleEdit(showtime)}
                            className="p-2 hover:bg-dark-100 rounded-lg transition-colors text-yellow-500"
                          >
                            <Edit size={16} />
                          </button>
                          <button
                            onClick={() => setDeleteConfirmId(showtime.id)}
                            className="p-2 hover:bg-dark-100 rounded-lg transition-colors text-red-500"
                          >
                            <Trash2 size={16} />
                          </button>
                        </div>
                      </td>
                    </tr>
                  );
                })
              )}
            </tbody>
          </table>
        </div>

        {totalPages > 1 && (
          <div className="flex items-center justify-center gap-2 mt-4">
            <button
              onClick={() => setCurrentPage(prev => Math.max(prev - 1, 1))}
              disabled={currentPage === 1}
              className="px-4 py-2 rounded-lg bg-dark-200 text-white disabled:opacity-50 disabled:cursor-not-allowed hover:bg-dark-100 transition-all"
            >
              Trước
            </button>
            {Array.from({ length: totalPages }, (_, i) => i + 1).map(page => (
              <button
                key={page}
                onClick={() => setCurrentPage(page)}
                className={`px-4 py-2 rounded-lg transition-all ${
                  currentPage === page
                    ? 'bg-[#e50914] text-white'
                    : 'bg-dark-200 text-gray-300 hover:bg-dark-100'
                }`}
              >
                {page}
              </button>
            ))}
            <button
              onClick={() => setCurrentPage(prev => Math.min(prev + 1, totalPages))}
              disabled={currentPage === totalPages}
              className="px-4 py-2 rounded-lg bg-dark-200 text-white disabled:opacity-50 disabled:cursor-not-allowed hover:bg-dark-100 transition-all"
            >
              Sau
            </button>
          </div>
        )}
      </div>
      <AddShowtimeModal
        isOpen={isModalOpen}
        isEditMode={!!editingShowtimeId}
        formData={formData}
        errors={errors}
        movies={movies}
        screenrooms={filteredScreenrooms}
        theaters={theaters}
        isLoadingMovies={isLoadingMovies}
        submitting={submitting}
        onClose={handleClose}
        onChange={handleChange}
        onSubmit={handleSubmit}
      />
      {/* Delete Confirm Dialog */}
      {deleteConfirmId &&
        createPortal(
          <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115] bg-opacity-90">
            <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-md mx-4 p-6">
              <div className="flex items-center gap-3 mb-4">
                <AlertTriangle className="text-red-500" size={24} />
                <h3 className="text-xl font-bold text-white">Xác nhận xóa</h3>
              </div>
              <p className="text-gray-300 mb-6">
                Bạn có chắc chắn muốn xóa lịch chiếu này? Hành động này không
                thể hoàn tác.
              </p>
              <div className="flex gap-4">
                <button
                  onClick={() => setDeleteConfirmId(null)}
                  disabled={deletingId !== null}
                  className="flex-1 bg-dark-200 hover:bg-dark-100 text-white px-6 py-2.5 rounded-lg font-semibold transition-all disabled:opacity-50"
                >
                  Hủy
                </button>
                <button
                  onClick={() => handleDelete(deleteConfirmId)}
                  disabled={deletingId !== null}
                  className="flex-1 bg-red-600 hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all disabled:opacity-50"
                >
                  {deletingId !== null ? "Đang xóa..." : "Xóa"}
                </button>
              </div>
            </div>
          </div>,
          document.body
        )}
    </>
  );
};

export default ShowtimesPage;
