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
  Wand2,
} from "lucide-react";
import type { Showtime } from "../../types/models";
import { createPortal } from "react-dom";
import { ShowtimeApis } from "../apis/cores/movies.apis";

interface TMDBMovie {
  id: number;
  title: string;
  poster_path: string;
  backdrop_path: string;
  vote_average: number;
  release_date: string;
  overview: string;
}

interface MovieOption {
  id: string;
  title: string;
  releaseDate?: string;
}

interface AddShowtimeModalProps {
  isOpen: boolean;
  isEditMode: boolean;
  formData: {
    startDate: string;
    endDate: string;
    movieId: string;
    screenroomId: string;
    timeSlot: string;
  };
  errors: Record<string, string>;
  movies: MovieOption[];
  screenrooms: { id: string; name: string }[];
  isLoadingMovies: boolean;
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
  isLoadingMovies,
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
                Ngày kết thúc <span className="text-red-500">*</span>
              </label>
              <input
                type="date"
                name="endDate"
                value={formData.endDate}
                onChange={onChange}
                className={`w-full bg-dark-200 border ${
                  errors.endDate ? "border-red-500" : "border-dark-100"
                } rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-[#e50914]`}
              />
              {errors.endDate && (
                <p className="mt-1 text-sm text-red-500">{errors.endDate}</p>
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

          {/* Phòng chiếu */}
          <div>
            <label className="block text-white font-medium mb-2">
              Phòng chiếu <span className="text-red-500">*</span>
            </label>
            <select
              name="screenroomId"
              value={formData.screenroomId}
              onChange={onChange}
              className={`w-full bg-white border ${
                errors.screenroomId ? "border-red-500" : "border-gray-300"
              } rounded-lg px-4 py-2.5 text-black focus:outline-none focus:border-[#e50914]`}
            >
              <option value="">-- Chọn phòng chiếu --</option>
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

          {/* Buttons */}
          <div className="flex gap-4 pt-4 border-t border-dark-100">
            <button
              type="button"
              onClick={onClose}
              className="flex-1 bg-dark-200 hover:bg-dark-100 text-white px-6 py-2.5 rounded-lg font-semibold transition-all"
            >
              Hủy
            </button>
            <button
              type="submit"
              className="flex-1 bg-[#e50914] hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all"
            >
              {isEditMode ? "Cập nhật" : "Thêm lịch chiếu"}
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
  const [formData, setFormData] = useState({
    startDate: "",
    endDate: "",
    movieId: "",
    screenroomId: "",
    timeSlot: "",
  });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [movies, setMovies] = useState<MovieOption[]>([]);
  const [isLoadingMovies, setIsLoadingMovies] = useState(false);
  const [isLoadingShowtimes, setIsLoadingShowtimes] = useState(true);
  const [deleteConfirmId, setDeleteConfirmId] = useState<string | null>(null);
  const [currentPage, setCurrentPage] = useState(1);
  const ITEMS_PER_PAGE = 10;
  const [isAutoGenerating, setIsAutoGenerating] = useState(false);
  const [showAutoGenerateModal, setShowAutoGenerateModal] = useState(false);
  const [autoGenerateConfig, setAutoGenerateConfig] = useState({
    numberOfDays: 7, // Tạo lịch chiếu cho 7 ngày tới
    moviesPerDay: 5, // Số phim mỗi ngày
    showtimesPerMovie: 3, // Số suất chiếu mỗi phim
  });

  // Fetch movies from TMDB API (same as homepage)
  useEffect(() => {
    const fetchMovies = async () => {
      setIsLoadingMovies(true);
      try {
        const apiKey = import.meta.env.VITE_TMDB_API_KEY;
        if (!apiKey) {
          console.error("TMDB API key not found");
          setMovies([]);
          setIsLoadingMovies(false);
          return;
        }

        // Fetch both now playing and upcoming movies
        const [nowPlayingResponse, upcomingResponse] = await Promise.all([
          fetch(
            `https://api.themoviedb.org/3/movie/now_playing?api_key=${apiKey}&language=vi-VN&region=VN`
          ),
          fetch(
            `https://api.themoviedb.org/3/movie/upcoming?api_key=${apiKey}&language=vi-VN&region=VN`
          ),
        ]);

        const nowPlayingData = await nowPlayingResponse.json();
        const upcomingData = await upcomingResponse.json();

        // Combine and transform movies
        const allMovies = [
          ...(nowPlayingData.results || []),
          ...(upcomingData.results || []),
        ];

        // Remove duplicates by id and transform to our format
        const uniqueMovies = allMovies.reduce(
          (acc: TMDBMovie[], movie: TMDBMovie) => {
            if (!acc.find((m) => m.id === movie.id)) {
              acc.push(movie);
            }
            return acc;
          },
          []
        );

        // Transform to MovieOption format
        const transformedMovies: MovieOption[] = uniqueMovies.map(
          (movie: TMDBMovie) => ({
            id: String(movie.id),
            title: movie.title,
            releaseDate: movie.release_date,
          })
        );

        // Sort by title
        transformedMovies.sort((a, b) => a.title.localeCompare(b.title));

        setMovies(transformedMovies);
      } catch (error) {
        console.error("Error fetching movies from TMDB:", error);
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
                showtime.movie?.title || showtime.movieTitle || `Đang tải...`,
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

  // Update showtime titles when movies are loaded
  useEffect(() => {
    if (movies.length > 0 && showtimes.length > 0) {
      setShowtimes((prevShowtimes) =>
        prevShowtimes.map((showtime) => {
          const movie = movies.find((m) => m.id === showtime.movieId);
          return {
            ...showtime,
            movieTitle:
              movie?.title ||
              showtime.movieTitle ||
              `Movie ${showtime.movieId}`,
          };
        })
      );
    }
  }, [movies]);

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

  // Fetch screenrooms from API
  const [screenroomsFromApi, setScreenroomsFromApi] = useState<
    { id: string; name: string; theaterId: string }[]
  >([]);

  useEffect(() => {
    const fetchScreenrooms = async () => {
      try {
        const response = await fetch("/api/screenrooms");
        const data = await response.json();
        setScreenroomsFromApi(data || []);
      } catch (error) {
        console.error("Error fetching screenrooms:", error);
      }
    };
    fetchScreenrooms();
  }, []);

  // Auto-generate showtimes function
  const handleAutoGenerate = async () => {
    if (movies.length === 0) {
      alert("Không có phim nào để tạo lịch chiếu!");
      return;
    }

    if (screenroomsFromApi.length === 0) {
      alert("Không có phòng chiếu nào!");
      return;
    }

    setIsAutoGenerating(true);
    setShowAutoGenerateModal(false);

    try {
      const { numberOfDays, moviesPerDay, showtimesPerMovie } =
        autoGenerateConfig;

      // Các khung giờ phổ biến cho rạp chiếu phim
      const timeSlots = ["09:00", "11:30", "14:00", "16:30", "19:00", "21:30"];

      // Lấy ngày hiện tại
      const today = new Date();
      today.setHours(0, 0, 0, 0);

      const createdShowtimes: any[] = [];

      // Tạo lịch chiếu cho mỗi ngày
      for (let dayOffset = 0; dayOffset < numberOfDays; dayOffset++) {
        const currentDate = new Date(today);
        currentDate.setDate(today.getDate() + dayOffset);

        // Chọn ngẫu nhiên các phim cho ngày này
        const shuffledMovies = [...movies].sort(() => Math.random() - 0.5);
        const selectedMovies = shuffledMovies.slice(
          0,
          Math.min(moviesPerDay, movies.length)
        );

        // Tạo lịch chiếu cho mỗi phim
        for (
          let movieIndex = 0;
          movieIndex < selectedMovies.length;
          movieIndex++
        ) {
          const movie = selectedMovies[movieIndex];

          // Chọn ngẫu nhiên các khung giờ cho phim này
          const shuffledTimeSlots = [...timeSlots].sort(
            () => Math.random() - 0.5
          );
          const selectedTimeSlots = shuffledTimeSlots.slice(
            0,
            Math.min(showtimesPerMovie, timeSlots.length)
          );

          for (const timeSlot of selectedTimeSlots) {
            // Chọn phòng chiếu - phân bổ đều các phòng
            const screenroomIndex =
              (movieIndex + selectedTimeSlots.indexOf(timeSlot)) %
              screenroomsFromApi.length;
            const screenroom = screenroomsFromApi[screenroomIndex];

            // Tạo thời gian bắt đầu và kết thúc
            const [hours, minutes] = timeSlot.split(":").map(Number);
            const startTime = new Date(currentDate);
            startTime.setHours(hours, minutes, 0, 0);

            // Thời gian kết thúc = thời gian bắt đầu + 2 tiếng (giả định độ dài phim trung bình)
            const endTime = new Date(startTime);
            endTime.setHours(endTime.getHours() + 2);

            try {
              const showtime = await ShowtimeApis.createShowtime({
                movieId: movie.id,
                screenroomId: screenroom.id,
                startTime: startTime.toISOString(),
                endTime: endTime.toISOString(),
              });
              createdShowtimes.push(showtime);
            } catch (error) {
              console.error("Error creating showtime:", error);
            }
          }
        }
      }

      alert(`Đã tạo thành công ${createdShowtimes.length} lịch chiếu!`);
      await refreshShowtimes();
    } catch (error) {
      console.error("Error auto-generating showtimes:", error);
      alert("Có lỗi xảy ra khi tạo lịch chiếu tự động!");
    } finally {
      setIsAutoGenerating(false);
    }
  };

  // Use screenrooms from API, fallback to default if empty
  const screenrooms =
    screenroomsFromApi.length > 0
      ? screenroomsFromApi.map((sr) => ({ id: sr.id, name: sr.name }))
      : [
          { id: "sr1", name: "Phòng 1" },
          { id: "sr2", name: "Phòng 2" },
          { id: "sr3", name: "Phòng 3" },
        ];

  const handleChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>
  ) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value,
    });
    if (errors[e.target.name]) {
      setErrors({ ...errors, [e.target.name]: "" });
    }
  };

  const validate = () => {
    const newErrors: Record<string, string> = {};

    if (!formData.startDate.trim()) {
      newErrors.startDate = "Vui lòng chọn ngày bắt đầu";
    }
    if (!formData.endDate.trim()) {
      newErrors.endDate = "Vui lòng chọn ngày kết thúc";
    }
    if (
      formData.startDate &&
      formData.endDate &&
      new Date(formData.startDate) > new Date(formData.endDate)
    ) {
      newErrors.endDate = "Ngày kết thúc phải sau ngày bắt đầu";
    }

    // Validate against movie release date
    if (formData.movieId && formData.startDate) {
      const selectedMovie = movies.find((m) => m.id === formData.movieId);
      if (selectedMovie && selectedMovie.releaseDate) {
        const releaseDate = new Date(selectedMovie.releaseDate);
        const startDate = new Date(formData.startDate);

        // Reset time to compare only dates
        releaseDate.setHours(0, 0, 0, 0);
        startDate.setHours(0, 0, 0, 0);

        if (startDate < releaseDate) {
          newErrors.startDate = `Ngày chiếu không được trước ngày khởi chiếu của phim (${new Date(
            selectedMovie.releaseDate
          ).toLocaleDateString("vi-VN")})`;
        }
      }
    }

    if (formData.movieId && formData.endDate) {
      const selectedMovie = movies.find((m) => m.id === formData.movieId);
      if (selectedMovie && selectedMovie.releaseDate) {
        const releaseDate = new Date(selectedMovie.releaseDate);
        const endDate = new Date(formData.endDate);

        // Reset time to compare only dates
        releaseDate.setHours(0, 0, 0, 0);
        endDate.setHours(0, 0, 0, 0);

        if (endDate < releaseDate) {
          newErrors.endDate = `Ngày kết thúc không được trước ngày khởi chiếu của phim (${new Date(
            selectedMovie.releaseDate
          ).toLocaleDateString("vi-VN")})`;
        }
      }
    }

    if (!formData.movieId) {
      newErrors.movieId = "Vui lòng chọn phim";
    }
    if (!formData.screenroomId) {
      newErrors.screenroomId = "Vui lòng chọn phòng chiếu";
    }
    if (!formData.timeSlot.trim()) {
      newErrors.timeSlot = "Vui lòng chọn khung giờ";
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!validate()) {
      return;
    }

    try {
      // Convert form data to API format
      // Note: This is a simplified conversion - you may need to adjust based on your API requirements
      const startDateTime = new Date(
        `${formData.startDate}T${formData.timeSlot}`
      );
      const endDateTime = new Date(`${formData.endDate}T${formData.timeSlot}`);

      if (editingShowtimeId) {
        // Update existing showtime
        await ShowtimeApis.updateShowtime(editingShowtimeId, {
          movieId: formData.movieId,
          screenroomId: formData.screenroomId,
          startTime: startDateTime.toISOString(),
          endTime: endDateTime.toISOString(),
        });
      } else {
        // Create new showtime
        await ShowtimeApis.createShowtime({
          movieId: formData.movieId,
          screenroomId: formData.screenroomId,
          startTime: startDateTime.toISOString(),
          endTime: endDateTime.toISOString(),
        });
      }

      // Refresh showtimes list
      await refreshShowtimes();

      // Reset form và đóng modal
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
      alert(errorMessage);
    }
  };

  const handleEdit = (
    showtime: Showtime & { movieTitle?: string; screenroomName?: string }
  ) => {
    const startDate = new Date(showtime.startTime);
    const endDate = new Date(showtime.endTime);

    setFormData({
      startDate: startDate.toISOString().split("T")[0],
      endDate: endDate.toISOString().split("T")[0],
      movieId: showtime.movieId,
      screenroomId: showtime.screenroomId,
      timeSlot: startDate.toTimeString().slice(0, 5), // HH:MM format
    });
    setEditingShowtimeId(showtime.id);
    setIsModalOpen(true);
  };

  const handleDelete = async (id: string) => {
    try {
      await ShowtimeApis.deleteShowtime(id);
      // Refresh showtimes list
      await refreshShowtimes();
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
      alert(errorMessage);
    }
  };

  const handleClose = () => {
    setIsModalOpen(false);
    setEditingShowtimeId(null);
    setFormData({
      startDate: "",
      endDate: "",
      movieId: "",
      screenroomId: "",
      timeSlot: "",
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

  const filteredShowtimes = showtimes.filter(
    (showtime) =>
      showtime.movieTitle?.toLowerCase().includes(searchQuery.toLowerCase()) ||
      showtime.screenroomName?.toLowerCase().includes(searchQuery.toLowerCase())
  );

  const totalPages = Math.ceil(filteredShowtimes.length / ITEMS_PER_PAGE);
  const paginatedShowtimes = filteredShowtimes.slice(
    (currentPage - 1) * ITEMS_PER_PAGE,
    currentPage * ITEMS_PER_PAGE
  );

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
          <button
            onClick={() => setShowAutoGenerateModal(true)}
            disabled={isAutoGenerating || isLoadingMovies}
            className="bg-purple-600 hover:bg-purple-700 disabled:bg-gray-600 text-white px-6 py-2.5 rounded-lg font-semibold transition-all flex items-center gap-2 shadow-lg shadow-purple-900/30"
          >
            <Wand2
              size={18}
              className={isAutoGenerating ? "animate-spin" : ""}
            />
            {isAutoGenerating ? "Đang tạo..." : "Tạo tự động"}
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
        </div>

        {/* Showtimes Table */}
        <div className="bg-dark-300 border border-dark-100 rounded-lg overflow-hidden">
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
                <th className="text-center px-6 py-4 text-gray-400 font-semibold text-sm">
                  Thao tác
                </th>
              </tr>
            </thead>
            <tbody>
              {isLoadingShowtimes ? (
                <tr>
                  <td
                    colSpan={6}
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
                    colSpan={6}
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
        screenrooms={screenrooms}
        isLoadingMovies={isLoadingMovies}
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
                  className="flex-1 bg-dark-200 hover:bg-dark-100 text-white px-6 py-2.5 rounded-lg font-semibold transition-all"
                >
                  Hủy
                </button>
                <button
                  onClick={() => handleDelete(deleteConfirmId)}
                  className="flex-1 bg-red-600 hover:bg-red-700 text-white px-6 py-2.5 rounded-lg font-semibold transition-all"
                >
                  Xóa
                </button>
              </div>
            </div>
          </div>,
          document.body
        )}
      {/* Auto Generate Modal */}
      {showAutoGenerateModal &&
        createPortal(
          <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1115] bg-opacity-90">
            <div className="bg-gray-800 border border-dark-100 rounded-lg w-full max-w-lg mx-4 p-6">
              <div className="flex items-center justify-between mb-6">
                <div className="flex items-center gap-3">
                  <Wand2 className="text-purple-500" size={24} />
                  <h3 className="text-xl font-bold text-white">
                    Tạo lịch chiếu tự động
                  </h3>
                </div>
                <button
                  onClick={() => setShowAutoGenerateModal(false)}
                  className="p-2 hover:bg-dark-200 rounded-lg transition-colors text-gray-400 hover:text-white"
                >
                  <X size={20} />
                </button>
              </div>

              <div className="space-y-4 mb-6">
                <div>
                  <label className="block text-white font-medium mb-2">
                    Số ngày tạo lịch chiếu
                  </label>
                  <input
                    type="number"
                    min="1"
                    max="30"
                    value={autoGenerateConfig.numberOfDays}
                    onChange={(e) =>
                      setAutoGenerateConfig({
                        ...autoGenerateConfig,
                        numberOfDays: parseInt(e.target.value) || 7,
                      })
                    }
                    className="w-full bg-dark-200 border border-dark-100 rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-purple-500"
                  />
                  <p className="text-xs text-gray-500 mt-1">
                    Tạo lịch chiếu từ hôm nay đến{" "}
                    {autoGenerateConfig.numberOfDays} ngày tới
                  </p>
                </div>

                <div>
                  <label className="block text-white font-medium mb-2">
                    Số phim mỗi ngày
                  </label>
                  <input
                    type="number"
                    min="1"
                    max="20"
                    value={autoGenerateConfig.moviesPerDay}
                    onChange={(e) =>
                      setAutoGenerateConfig({
                        ...autoGenerateConfig,
                        moviesPerDay: parseInt(e.target.value) || 5,
                      })
                    }
                    className="w-full bg-dark-200 border border-dark-100 rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-purple-500"
                  />
                  <p className="text-xs text-gray-500 mt-1">
                    Hiện có {movies.length} phim trong danh sách
                  </p>
                </div>

                <div>
                  <label className="block text-white font-medium mb-2">
                    Số suất chiếu mỗi phim
                  </label>
                  <input
                    type="number"
                    min="1"
                    max="6"
                    value={autoGenerateConfig.showtimesPerMovie}
                    onChange={(e) =>
                      setAutoGenerateConfig({
                        ...autoGenerateConfig,
                        showtimesPerMovie: parseInt(e.target.value) || 3,
                      })
                    }
                    className="w-full bg-dark-200 border border-dark-100 rounded-lg px-4 py-2.5 text-white focus:outline-none focus:border-purple-500"
                  />
                  <p className="text-xs text-gray-500 mt-1">
                    Các khung giờ: 09:00, 11:30, 14:00, 16:30, 19:00, 21:30
                  </p>
                </div>
              </div>

              <div className="bg-dark-200 rounded-lg p-4 mb-6">
                <p className="text-sm text-gray-300">
                  <strong className="text-white">Ước tính:</strong> Sẽ tạo
                  khoảng{" "}
                  <span className="text-purple-400 font-semibold">
                    {autoGenerateConfig.numberOfDays *
                      autoGenerateConfig.moviesPerDay *
                      autoGenerateConfig.showtimesPerMovie}
                  </span>{" "}
                  lịch chiếu
                </p>
                <p className="text-xs text-gray-500 mt-2">
                  Sử dụng {screenroomsFromApi.length || 8} phòng chiếu có sẵn
                </p>
              </div>

              <div className="flex gap-4">
                <button
                  onClick={() => setShowAutoGenerateModal(false)}
                  className="flex-1 bg-dark-200 hover:bg-dark-100 text-white px-6 py-2.5 rounded-lg font-semibold transition-all"
                >
                  Hủy
                </button>
                <button
                  onClick={handleAutoGenerate}
                  disabled={isAutoGenerating}
                  className="flex-1 bg-purple-600 hover:bg-purple-700 disabled:bg-gray-600 text-white px-6 py-2.5 rounded-lg font-semibold transition-all flex items-center justify-center gap-2"
                >
                  <Wand2 size={18} />
                  Tạo ngay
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
