package com.ptit.movie.repository;

import com.ptit.movie.entity.NewsPost;
import com.ptit.movie.entity.enums.NewsCategory;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import java.util.List;

@Repository
public interface NewsPostRepository extends JpaRepository<NewsPost, Long> {
    List<NewsPost> findByCategoryOrderByCreatedAtDesc(NewsCategory category);
}

