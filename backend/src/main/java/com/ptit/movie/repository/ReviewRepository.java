package com.ptit.movie.repository;

import com.ptit.movie.entity.Review;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.EntityGraph;
import org.springframework.stereotype.Repository;

import java.util.List;
import java.util.Optional;

@Repository
public interface ReviewRepository extends JpaRepository<Review, Long> {
    Optional<Review> findByUserIdAndMovieId(Long userId, Long movieId);

    @EntityGraph(attributePaths = {"user", "movie"})
    List<Review> findByMovieIdOrderByCreatedAtDesc(Long movieId);
}
