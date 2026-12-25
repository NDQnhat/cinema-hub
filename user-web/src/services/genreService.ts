import axiosClient from '../api/axiosClient';
import { mapGenre, unwrapList } from '../api/adapters';
import type { Genre } from '../types';

const genreService = {
  getGenres: async (): Promise<Genre[]> => {
    const res = await axiosClient.get('/genres');
    return unwrapList(res.data, mapGenre).filter((genre) => genre.id > 0 && genre.name);
  },
};

export default genreService;
