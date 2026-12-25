package com.ptit.movie.service.impl;

import com.ptit.movie.dto.response.ReviewResponse;
import com.ptit.movie.entity.Movie;
import com.ptit.movie.entity.Review;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.BookingStatus;
import com.ptit.movie.exception.ConflictException;
import com.ptit.movie.exception.ForbiddenException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.BookingRepository;
import com.ptit.movie.repository.MovieRepository;
import com.ptit.movie.repository.ReviewRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.ReviewService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;
import java.util.List;

@Service
@RequiredArgsConstructor
public class ReviewServiceImpl implements ReviewService {

    private final ReviewRepository reviewRepository;
    private final BookingRepository bookingRepository;
    private final UserRepository userRepository;
    private final MovieRepository movieRepository;

    @Override
    @Transactional
    public Review createReview(Long userId, Long movieId, Integer rating, String content) {
        if (reviewRepository.findByUserIdAndMovieId(userId, movieId).isPresent()) {
            throw new ConflictException("Bạn đã đánh giá phim này rồi");
        }

        boolean hasPurchased = bookingRepository.existsByUserIdAndShowtimeMovieIdAndStatusIn(
                userId, movieId, List.of(BookingStatus.PAID, BookingStatus.CHECKED_IN, BookingStatus.COMPLETED));

        if (!hasPurchased) {
            throw new ForbiddenException("Bạn phải mua vé mới được đánh giá phim");
        }

        User user = userRepository.findById(userId)
                .orElseThrow(() -> new ResourceNotFoundException("User not found: " + userId));
        Movie movie = movieRepository.findById(movieId)
                .orElseThrow(() -> new ResourceNotFoundException("Movie not found: " + movieId));

        Review review = Review.builder()
                .user(user)
                .movie(movie)
                .rating(rating)
                .comment(content)
                .createdAt(LocalDateTime.now())
                .build();

        return reviewRepository.save(review);
    }

    @Override
    @Transactional(readOnly = true)
    public List<ReviewResponse> getReviewsByMovie(Long movieId) {
        if (!movieRepository.existsById(movieId)) {
            throw new ResourceNotFoundException("Movie not found: " + movieId);
        }

        return reviewRepository.findByMovieIdOrderByCreatedAtDesc(movieId).stream()
                .map(this::mapToResponse)
                .toList();
    }

    private ReviewResponse mapToResponse(Review review) {
        User user = review.getUser();
        return new ReviewResponse(
                review.getId(),
                user != null ? user.getId() : null,
                review.getMovie().getId(),
                review.getRating(),
                review.getComment(),
                review.getIsSpoiler(),
                review.getCreatedAt(),
                user != null ? user.getFullName() : null,
                user != null ? user.getAvatarUrl() : null
        );
    }
}
