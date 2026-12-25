package com.ptit.movie.service;

import com.ptit.movie.dto.response.ReviewResponse;
import com.ptit.movie.entity.Review;

import java.util.List;

public interface ReviewService {
    Review createReview(Long userId, Long movieId, Integer rating, String content);

    List<ReviewResponse> getReviewsByMovie(Long movieId);
}
