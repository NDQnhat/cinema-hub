import axiosClient from '../api/axiosClient';
import { mapNews, unwrapList } from '../api/adapters';
import type { News } from '../types';

const newsService = {
  getNews: async (params?: { category?: string; page?: number; size?: number }): Promise<News[]> => {
    const res = await axiosClient.get('/movies/news', { params });
    return unwrapList(res.data, mapNews);
  },
  getNewsByCategory: async (category: string): Promise<News[]> => {
    const res = await axiosClient.get(`/movies/news/category/${category}`);
    return unwrapList(res.data, mapNews);
  },
  getNewsById: async (id: number): Promise<News> => {
    const res = await axiosClient.get(`/movies/news/${id}`);
    return mapNews(res.data);
  },
};

export default newsService;
