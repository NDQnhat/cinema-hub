import axiosClient from '../api/axiosClient';
import { mapReview, unwrapList } from '../api/adapters';
import type { CreateReviewRequest, Review } from '../types';

const reviewService = {
  createReview: async (data: CreateReviewRequest): Promise<Review> => {
    const res = await axiosClient.post('/reviews', {
      movie_id: data.movieId,
      booking_id: data.bookingId,
      rating: data.rating,
      comment: data.comment,
    });
    return mapReview(res.data);
  },
  getMovieReviews: async (movieId: number): Promise<Review[]> => {
    try {
      const res = await axiosClient.get(`/reviews/movie/${movieId}`);
      return unwrapList(res.data, mapReview);
    } catch {
      return [];
    }
  },
};

export default reviewService;
