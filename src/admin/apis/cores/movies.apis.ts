import { axiosClient } from "./axios-client";

const adaptMovie = (item: any) => {
  if (!item) return null;
  return {
    ...item,
    id: String(item.id),
    image: item.posterUrl || item.poster_url || item.image || '',
    posterUrl: item.posterUrl || item.poster_url || item.image || '',
    trailer: item.trailerUrl || item.trailer_url || item.trailer || '',
    trailerUrl: item.trailerUrl || item.trailer_url || item.trailer || '',
    author: item.directorName || item.director_name || item.author || '',
    directorName: item.directorName || item.director_name || item.author || '',
    duration: item.durationMinutes || item.duration_minutes || item.duration || 0,
    durationMinutes: item.durationMinutes || item.duration_minutes || item.duration || 0,
    releaseDate: item.releaseDate || item.release_date || '',
    ageLimit: item.ageLimit ?? item.age_limit ?? 0,
    genreNames: item.genreNames || item.genre_names || [],
    actorNames: item.actorNames || item.actor_names || [],
    createdAt: item.createdAt || item.created_at || '',
    updatedAt: item.updatedAt || item.updated_at || '',
  };
};

const toNumberOrUndefined = (value: any) => {
  const numeric = Number(value);
  return Number.isFinite(numeric) && numeric > 0 ? numeric : undefined;
};

const compactPayload = (payload: Record<string, any>) =>
  Object.fromEntries(
    Object.entries(payload).filter(([, value]) => value !== undefined && value !== null && value !== ""),
  );

const buildMoviePayload = (data: any, fallbackStatus = "COMING_SOON") =>
  compactPayload({
    title: data.title,
    description: data.description || "",
    durationMinutes: Number(data.durationMinutes || data.duration || 90),
    releaseDate: data.releaseDate,
    ageLimit: Number(data.ageLimit ?? data.age_limit ?? 0),
    posterUrl: data.posterUrl || data.image || "",
    trailerUrl: data.trailerUrl || "",
    status: data.status || fallbackStatus,
    country: data.country || "",
    directorId: toNumberOrUndefined(data.directorId),
    genreIds: data.genreIds || [],
    actorIds: data.actorIds || [],
  });

export const MoviesApis = {
  getAll: async (page: number = 1) => { 
    const res = await axiosClient.get("/admin/movies", {
      params: {
        page: page - 1,
        size: 10,
      },
    });
    const content = res.data?.data?.content || [];
    return {
      movies: content.map(adaptMovie),
      page: (res.data?.data?.pageNo || 0) + 1,
      total: res.data?.data?.totalElements || 0,
    };
  },
  getNowPlaying: async () => {
    const res = await axiosClient.get("/admin/movies/now-playing", {
      params: { page: 0, size: 100 },
    });
    const content = res.data?.data?.content || [];
    return {
      movies: content.map(adaptMovie),
      total: res.data?.data?.totalElements || 0,
    };
  },
  getUpcoming: async () => {
    const res = await axiosClient.get("/admin/movies/upcoming", {
      params: { page: 0, size: 100 },
    });
    const content = res.data?.data?.content || [];
    return {
      movies: content.map(adaptMovie),
      total: res.data?.data?.totalElements || 0,
    };
  },
  getById: async (movieId: string) => {
    const res = await axiosClient.get(`/admin/movies/${movieId}`);
    return adaptMovie(res.data?.data);
  },
  search: async (query: string) => {
    const res = await axiosClient.get("/admin/movies/search", {
      params: { keyword: query, page: 0, size: 100 },
    });
    const content = res.data?.data?.content || [];
    return {
      movies: content.map(adaptMovie),
      total: res.data?.data?.totalElements || 0,
    };
  },
  getMoviesByGenre: async (genreId: number, page: number = 1) => {
    const res = await axiosClient.get("/admin/movies/search", {
      params: { genreId, page: page - 1, size: 20 },
    });
    const content = res.data?.data?.content || [];
    return {
      movies: content.map(adaptMovie),
      page: (res.data?.data?.pageNo || 0) + 1,
      total: res.data?.data?.totalElements || 0,
    };
  },
  create: async (data: any) => {
    const payload = buildMoviePayload(data, "COMING_SOON");
    const res = await axiosClient.post("/admin/movies", payload);
    return adaptMovie(res.data?.data);
  },
  update: async (id: string | number, data: any) => {
    const payload = buildMoviePayload(data, "NOW_SHOWING");
    const res = await axiosClient.put(`/admin/movies/${id}`, payload);
    return adaptMovie(res.data?.data);
  },
  delete: async (id: string | number) => {
    const res = await axiosClient.delete(`/admin/movies/${id}`);
    return res.data?.data;
  },
};

export const ShowtimeApis = {
  getShowtimes: async () => {
    const res = await axiosClient.get("/admin/showtimes");
    const list = res.data?.data || [];
    return list.map((item: any) => ({
      id: String(item.id),
      movieId: String(item.movieId ?? item.movie_id ?? ""),
      screenId: String(item.screenId ?? item.screen_id ?? item.roomId ?? item.room_id ?? ""),
      roomId: String(item.roomId ?? item.room_id ?? ""),
      screenroomId: String(item.roomId ?? item.room_id ?? item.screenroomId ?? ""),
      startTime: item.startTime || item.start_time || "",
      endTime: item.endTime || item.end_time || "",
      basePrice: Number(item.basePrice ?? item.base_price ?? 0),
      status: item.status || "SCHEDULED",
      createdAt: item.createdAt || item.created_at || "",
    }));
  },
  createShowtime: async (data: any) => {
    const payload = {
      movieId: typeof data.movieId === 'string' ? parseInt(data.movieId, 10) : data.movieId,
      roomId: typeof data.screenroomId === 'string' ? parseInt(data.screenroomId, 10) : data.screenroomId,
      startTime: data.startTime,
      basePrice: data.basePrice || 75000,
    };
    const res = await axiosClient.post("/admin/showtimes", payload);
    const item = res.data?.data;
    return {
      id: String(item.id),
      movieId: String(item.movieId ?? item.movie_id ?? ""),
      screenId: String(item.screenId ?? item.screen_id ?? item.roomId ?? item.room_id ?? ""),
      roomId: String(item.roomId ?? item.room_id ?? ""),
      screenroomId: String(item.roomId ?? item.room_id ?? ""),
      startTime: item.startTime || item.start_time || "",
      endTime: item.endTime || item.end_time || "",
      basePrice: Number(item.basePrice ?? item.base_price ?? 0),
      status: item.status || "SCHEDULED",
    };
  },
  updateShowtime: async (id: string | number, data: any) => {
    const payload = {
      movieId: typeof data.movieId === 'string' ? parseInt(data.movieId, 10) : data.movieId,
      roomId: typeof data.screenroomId === 'string' ? parseInt(data.screenroomId, 10) : data.screenroomId,
      startTime: data.startTime,
      endTime: data.endTime,
      basePrice: data.basePrice || 75000,
      status: data.status || 'SCHEDULED',
    };
    const res = await axiosClient.put(`/admin/showtimes/${id}`, payload);
    const item = res.data?.data;
    return {
      id: String(item.id),
      movieId: String(item.movieId ?? item.movie_id ?? ""),
      screenId: String(item.screenId ?? item.screen_id ?? item.roomId ?? item.room_id ?? ""),
      roomId: String(item.roomId ?? item.room_id ?? ""),
      screenroomId: String(item.roomId ?? item.room_id ?? ""),
      startTime: item.startTime || item.start_time || "",
      endTime: item.endTime || item.end_time || "",
      basePrice: Number(item.basePrice ?? item.base_price ?? 0),
      status: item.status || "SCHEDULED",
    };
  },
  deleteShowtime: async (id: string | number) => {
    const res = await axiosClient.delete(`/admin/showtimes/${id}`);
    return res.data?.data;
  },
};
