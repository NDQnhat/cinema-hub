package com.ptit.movie.controller.client;

import com.ptit.movie.dto.request.ReviewRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.ReviewResponse;
import com.ptit.movie.entity.Review;
import com.ptit.movie.security.config.CustomUserDetails;
import com.ptit.movie.service.ReviewService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/reviews")
@RequiredArgsConstructor
@Tag(name = "Review", description = "Đánh giá phim")
public class ReviewController {

    private final ReviewService reviewService;

    // Tạo đánh giá phim — chỉ user đã mua vé mới được review
    @Operation(summary = "Đánh giá phim")
    @PostMapping
    @PreAuthorize("hasRole('USER')")
    public ResponseEntity<ApiResponse<ReviewResponse>> createReview(
            @AuthenticationPrincipal CustomUserDetails principal,
            @Valid @RequestBody ReviewRequest request) {
        Review review = reviewService.createReview(
                principal.getUser().getId(), request.movieId(), request.rating(), request.comment());
        ReviewResponse response = new ReviewResponse(
                review.getId(), review.getUser().getId(), review.getMovie().getId(),
                review.getRating(), review.getComment(), review.getIsSpoiler(), review.getCreatedAt(),
                review.getUser().getFullName(), review.getUser().getAvatarUrl());
        return ResponseEntity.status(HttpStatus.CREATED)
                .body(ApiResponse.success(response, "Đánh giá thành công"));
    }

    @Operation(summary = "Lay danh sach danh gia theo phim")
    @GetMapping("/movie/{movieId}")
    public ResponseEntity<ApiResponse<List<ReviewResponse>>> getReviewsByMovie(@PathVariable Long movieId) {
        return ResponseEntity.ok(ApiResponse.success(reviewService.getReviewsByMovie(movieId), "Success"));
    }
}
