import axiosClient from '../api/axiosClient';
import { mapMovie, mapReview, unwrapList, unwrapPaged } from '../api/adapters';
import type { Movie, MovieFilterParams, PaginatedResponse } from '../types';

const movieService = {
  getMovies: async (params?: MovieFilterParams): Promise<PaginatedResponse<Movie> | Movie[]> => {
    const res = await axiosClient.get('/movies', { params: cleanParams(params) });
    return unwrapPaged(res.data, mapMovie);
  },
  getMovieById: async (id: number): Promise<Movie> => {
    const res = await axiosClient.get(`/movies/${id}`);
    return mapMovie(res.data);
  },
  getComingSoon: async (): Promise<Movie[]> => {
    const res = await axiosClient.get('/movies/coming-soon', { params: { size: 24 } });
    return unwrapPaged(res.data, mapMovie).content;
  },
  searchMovies: async (params: { keyword?: string; genre?: string; genreId?: number; type?: string; country?: string; year?: number; page?: number; size?: number }): Promise<Movie[]> => {
    const { genre, ...rest } = params;
    void genre; // do not alias free-text genre name into backend MovieType enum (UW-10)
    const res = await axiosClient.get('/movies/search', {
      params: {
        size: 100,
        ...rest,
      },
    });
    return unwrapPaged(res.data, mapMovie).content;
  },
  getMoviesByType: async (type: string): Promise<Movie[]> => {
    const res = await axiosClient.get('/movies/by-type', { params: { type, size: 100 } });
    return unwrapPaged(res.data, mapMovie).content;
  },
  getMoviesByGenre: async (genreId: number): Promise<Movie[]> => {
    const res = await axiosClient.get('/movies/search', { params: { genreId, size: 100 } });
    return unwrapPaged(res.data, mapMovie).content;
  },
  sortByDuration: async (order: 'asc' | 'desc'): Promise<Movie[]> => {
    const res = await axiosClient.get('/movies/sort-by-duration', { params: { order, size: 100 } });
    return unwrapPaged(res.data, mapMovie).content;
  },
  getNowShowing: async (): Promise<Movie[]> => {
    const res = await axiosClient.get('/movies', { params: { status: 'NOW_SHOWING', size: 24 } });
    return unwrapPaged(res.data, mapMovie).content;
  },
  getFeatured: async (): Promise<Movie[]> => {
    const res = await axiosClient.get('/movies', { params: { status: 'NOW_SHOWING', size: 5 } });
    return unwrapPaged(res.data, mapMovie).content.slice(0, 5);
  },
  getReviews: async (movieId: number) => {
    try {
      const res = await axiosClient.get(`/reviews/movie/${movieId}`);
      return unwrapList(res.data, mapReview);
    } catch {
      return [];
    }
  },
};

const cleanParams = (params?: MovieFilterParams): MovieFilterParams | undefined => {
  if (!params) return undefined;

  const cleaned = Object.fromEntries(
    Object.entries(params).filter(([, value]) => value !== undefined && value !== null && value !== '')
  ) as MovieFilterParams;

  return Object.keys(cleaned).length ? cleaned : undefined;
};

export default movieService;
