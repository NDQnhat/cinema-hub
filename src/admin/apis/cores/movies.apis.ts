import { axiosClient } from "./axios-client";

type ShowtimePayload = {
  movie_id: number;
  room_id: number;
  start_time: string;
  base_price: number;
  status?: string;
};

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
    endDate: item.endDate || item.end_date || '',
    ageLimit: item.ageLimit ?? item.age_limit ?? 0,
    directorId: item.directorId ?? item.director_id ?? undefined,
    genreIds: item.genreIds || item.genre_ids || [],
    actorIds: item.actorIds || item.actor_ids || [],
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

const toNumberArray = (value: any) => {
  if (!Array.isArray(value)) return [];
  return value
    .map((item) => Number(item))
    .filter((item) => Number.isFinite(item) && item > 0);
};

const compactPayload = (payload: Record<string, any>) =>
  Object.fromEntries(
    Object.entries(payload).filter(([, value]) => value !== undefined && value !== null && value !== ""),
  );

const compactUpdatePayload = (payload: Record<string, any>) =>
  Object.fromEntries(
    Object.entries(payload).filter(([, value]) => value !== undefined && value !== null),
  );

const buildMoviePayload = (data: any, fallbackStatus = "COMING_SOON") =>
  compactPayload({
    title: data.title,
    description: data.description || "",
    duration_minutes: Number(data.durationMinutes ?? data.duration_minutes ?? data.duration ?? 90),
    release_date: data.releaseDate || data.release_date,
    end_date: data.endDate || data.end_date,
    age_limit: Number(data.ageLimit ?? data.age_limit ?? 0),
    poster_url: data.posterUrl || data.poster_url || data.image || "",
    trailer_url: data.trailerUrl || data.trailer_url || "",
    status: data.status || fallbackStatus,
    country: data.country || "",
    director_id: toNumberOrUndefined(data.directorId ?? data.director_id),
    genre_ids: toNumberArray(data.genreIds ?? data.genre_ids),
    actor_ids: toNumberArray(data.actorIds ?? data.actor_ids),
  });

const buildMovieUpdatePayload = (data: any) =>
  compactUpdatePayload({
    title: data.title,
    description: data.description,
    duration_minutes: data.durationMinutes !== undefined || data.duration_minutes !== undefined || data.duration !== undefined
      ? Number(data.durationMinutes ?? data.duration_minutes ?? data.duration)
      : undefined,
    release_date: data.releaseDate ?? data.release_date,
    end_date: data.endDate ?? data.end_date,
    age_limit: data.ageLimit !== undefined || data.age_limit !== undefined
      ? Number(data.ageLimit ?? data.age_limit)
      : undefined,
    poster_url: data.posterUrl ?? data.poster_url ?? data.image,
    trailer_url: data.trailerUrl ?? data.trailer_url,
    status: data.status,
    country: data.country,
    director_id: toNumberOrUndefined(data.directorId ?? data.director_id),
    genre_ids: data.genreIds !== undefined || data.genre_ids !== undefined
      ? toNumberArray(data.genreIds ?? data.genre_ids)
      : undefined,
    actor_ids: data.actorIds !== undefined || data.actor_ids !== undefined
      ? toNumberArray(data.actorIds ?? data.actor_ids)
      : undefined,
  });

export const MoviesApis = {
  getAll: async (page: number = 1) => { 
    const res = await axiosClient.get("/admin/movies", {
      params: {
        page: page - 1,
        size: 10,
      },
    });
    const pageData = res.data?.data || {};
    const content = pageData.content || [];
    return {
      movies: content.map(adaptMovie),
      page: (pageData.page_no ?? pageData.pageNo ?? 0) + 1,
      total: pageData.total_elements ?? pageData.totalElements ?? content.length,
    };
  },
  getNowPlaying: async () => {
    const res = await axiosClient.get("/admin/movies/now-playing", {
      params: { page: 0, size: 100 },
    });
    const pageData = res.data?.data || {};
    const content = pageData.content || [];
    return {
      movies: content.map(adaptMovie),
      total: pageData.total_elements ?? pageData.totalElements ?? content.length,
    };
  },
  getUpcoming: async () => {
    const res = await axiosClient.get("/admin/movies/upcoming", {
      params: { page: 0, size: 100 },
    });
    const pageData = res.data?.data || {};
    const content = pageData.content || [];
    return {
      movies: content.map(adaptMovie),
      total: pageData.total_elements ?? pageData.totalElements ?? content.length,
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
    const pageData = res.data?.data || {};
    const content = pageData.content || [];
    return {
      movies: content.map(adaptMovie),
      total: pageData.total_elements ?? pageData.totalElements ?? content.length,
    };
  },
  getMoviesByGenre: async (genreId: number, page: number = 1) => {
    const res = await axiosClient.get("/admin/movies/search", {
      params: { genreId, page: page - 1, size: 20 },
    });
    const pageData = res.data?.data || {};
    const content = pageData.content || [];
    return {
      movies: content.map(adaptMovie),
      page: (pageData.page_no ?? pageData.pageNo ?? 0) + 1,
      total: pageData.total_elements ?? pageData.totalElements ?? content.length,
    };
  },
  create: async (data: any) => {
    const payload = buildMoviePayload(data, "COMING_SOON");
    const res = await axiosClient.post("/admin/movies", payload);
    return adaptMovie(res.data?.data);
  },
  update: async (id: string | number, data: any) => {
    const payload = buildMovieUpdatePayload(data);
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
    const movieId = Number(data.movieId);
    const roomId = Number(data.roomId ?? data.screenroomId);
    const basePrice = Number(data.basePrice);
    const payload = {
      movie_id: movieId,
      room_id: roomId,
      start_time: data.startTime,
      base_price: basePrice,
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
    const movieId = Number(data.movieId);
    const roomId = Number(data.roomId ?? data.screenroomId);
    const basePrice = Number(data.basePrice);
    const payload: ShowtimePayload = {
      movie_id: movieId,
      room_id: roomId,
      start_time: data.startTime,
      base_price: basePrice,
    };
    if (data.status) {
      payload.status = data.status;
    }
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
