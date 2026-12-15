package com.ptit.movie.service;

import com.ptit.movie.dto.request.NewsPostRequest;
import com.ptit.movie.dto.response.NewsPostResponse;
import com.ptit.movie.entity.enums.NewsCategory;

import java.util.List;

public interface NewsPostService {
    List<NewsPostResponse> getAllNews();
    List<NewsPostResponse> getPublishedNews();
    List<NewsPostResponse> getByCategory(NewsCategory category);
    List<NewsPostResponse> getPublishedByCategory(NewsCategory category);
    NewsPostResponse getNewsById(Long id);
    NewsPostResponse getPublishedNewsById(Long id);
    NewsPostResponse createNews(NewsPostRequest request);
    NewsPostResponse updateNews(Long id, NewsPostRequest request);
    void deleteNews(Long id);
}
