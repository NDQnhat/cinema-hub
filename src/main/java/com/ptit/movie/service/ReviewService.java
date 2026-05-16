package com.ptit.movie.service;

import com.ptit.movie.entity.Review;

public interface ReviewService {
    Review createReview(Long userId, Long movieId, Integer rating, String content);
}
