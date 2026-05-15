package com.ptit.movie.dto.request;

import com.ptit.movie.entity.enums.NewsCategory;

public record NewsPostRequest(
        String title,
        String slug,
        String thumbnailUrl,
        String summary,
        String content,
        NewsCategory category,
        Long authorId,
        Integer viewCount,
        Boolean isPublished
) {
}

