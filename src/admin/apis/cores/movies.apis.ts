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
    const payload = {
      title: data.title,
      description: data.description,
      durationMinutes: data.durationMinutes || data.duration,
      releaseDate: data.releaseDate,
      ageLimit: data.ageLimit || 0,
      posterUrl: data.posterUrl || data.image,
      trailerUrl: data.trailerUrl || '',
      status: data.status || 'COMING_SOON',
      country: data.country || '',
      directorId: data.directorId || 1,
      genreIds: data.genreIds || [],
      actorIds: data.actorIds || [],
    };
    const res = await axiosClient.post("/admin/movies", payload);
    return adaptMovie(res.data?.data);
  },
  update: async (id: string | number, data: any) => {
    const payload = {
      title: data.title,
      description: data.description,
      durationMinutes: data.durationMinutes || data.duration,
      releaseDate: data.releaseDate,
      ageLimit: data.ageLimit || 0,
      posterUrl: data.posterUrl || data.image,
      trailerUrl: data.trailerUrl || '',
      status: data.status || 'NOW_SHOWING',
      country: data.country || '',
      directorId: data.directorId || 1,
      genreIds: data.genreIds || [],
      actorIds: data.actorIds || [],
    };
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
      movieId: String(item.movieId),
      screenroomId: String(item.roomId),
      startTime: item.startTime,
      endTime: item.endTime,
      basePrice: item.basePrice,
      status: item.status,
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
      movieId: String(item.movieId),
      screenroomId: String(item.roomId),
      startTime: item.startTime,
      endTime: item.endTime,
      basePrice: item.basePrice,
      status: item.status,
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
      movieId: String(item.movieId),
      screenroomId: String(item.roomId),
      startTime: item.startTime,
      endTime: item.endTime,
      basePrice: item.basePrice,
      status: item.status,
    };
  },
  deleteShowtime: async (id: string | number) => {
    const res = await axiosClient.delete(`/admin/showtimes/${id}`);
    return res.data?.data;
  },
};
