package com.ptit.movie.dto.response;

import com.ptit.movie.entity.enums.NewsCategory;
import java.time.LocalDateTime;

public record NewsPostResponse(
        Long id,
        String title,
        String slug,
        String thumbnailUrl,
        String summary,
        String content,
        NewsCategory category,
        Long authorId,
        Integer viewCount,
        Boolean isPublished,
        LocalDateTime createdAt
) {
}

