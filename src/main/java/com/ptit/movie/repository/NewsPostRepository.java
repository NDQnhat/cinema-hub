package com.ptit.movie.repository;

import com.ptit.movie.entity.NewsPost;
import com.ptit.movie.entity.enums.NewsCategory;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import java.util.List;
import java.util.Optional;

@Repository
public interface NewsPostRepository extends JpaRepository<NewsPost, Long> {
    List<NewsPost> findByCategoryOrderByCreatedAtDesc(NewsCategory category);
    List<NewsPost> findByIsPublishedTrueOrderByCreatedAtDesc();
    List<NewsPost> findByCategoryAndIsPublishedTrueOrderByCreatedAtDesc(NewsCategory category);
    Optional<NewsPost> findByIdAndIsPublishedTrue(Long id);
    boolean existsBySlug(String slug);
    boolean existsBySlugAndIdNot(String slug, Long id);
}
