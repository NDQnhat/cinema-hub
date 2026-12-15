package com.ptit.movie.service.impl;

import com.ptit.movie.dto.request.NewsPostRequest;
import com.ptit.movie.dto.response.NewsPostResponse;
import com.ptit.movie.entity.NewsPost;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.NewsCategory;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.NewsPostRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.NewsPostService;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;
import java.util.List;

@Service
@RequiredArgsConstructor
public class NewsPostServiceImpl implements NewsPostService {

    private final NewsPostRepository newsPostRepository;
    private final UserRepository userRepository;

    @Override
    @Transactional(readOnly = true)
    public List<NewsPostResponse> getAllNews() {
        return newsPostRepository.findAll().stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional(readOnly = true)
    public List<NewsPostResponse> getPublishedNews() {
        return newsPostRepository.findByIsPublishedTrueOrderByCreatedAtDesc()
                .stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional(readOnly = true)
    public List<NewsPostResponse> getByCategory(NewsCategory category) {
        return newsPostRepository.findByCategoryOrderByCreatedAtDesc(category)
                .stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional(readOnly = true)
    public List<NewsPostResponse> getPublishedByCategory(NewsCategory category) {
        return newsPostRepository.findByCategoryAndIsPublishedTrueOrderByCreatedAtDesc(category)
                .stream().map(this::mapToResponse).toList();
    }

    @Override
    @Transactional(readOnly = true)
    public NewsPostResponse getNewsById(Long id) {
        NewsPost post = newsPostRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("News post not found: " + id));
        return mapToResponse(post);
    }

    @Override
    @Transactional(readOnly = true)
    public NewsPostResponse getPublishedNewsById(Long id) {
        NewsPost post = newsPostRepository.findByIdAndIsPublishedTrue(id)
                .orElseThrow(() -> new ResourceNotFoundException("News post not found: " + id));
        return mapToResponse(post);
    }

    @Override
    @Transactional
    public NewsPostResponse createNews(NewsPostRequest request) {
        NewsPost post = new NewsPost();
        applyRequest(post, request);
        post.setCreatedAt(LocalDateTime.now());
        return mapToResponse(newsPostRepository.save(post));
    }

    @Override
    @Transactional
    public NewsPostResponse updateNews(Long id, NewsPostRequest request) {
        NewsPost post = newsPostRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("News post not found: " + id));
        applyRequest(post, request);
        return mapToResponse(newsPostRepository.save(post));
    }

    @Override
    @Transactional
    public void deleteNews(Long id) {
        NewsPost post = newsPostRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("News post not found: " + id));
        newsPostRepository.delete(post);
    }

    private void applyRequest(NewsPost post, NewsPostRequest request) {
        if (request.title() != null) {
            post.setTitle(request.title());
        }
        if (request.slug() != null) {
            post.setSlug(request.slug());
        }
        if (request.thumbnailUrl() != null) {
            post.setThumbnailUrl(request.thumbnailUrl());
        }
        if (request.summary() != null) {
            post.setSummary(request.summary());
        }
        if (request.content() != null) {
            post.setContent(request.content());
        }
        if (request.category() != null) {
            post.setCategory(request.category());
        }
        if (request.authorId() != null) {
            User author = userRepository.findById(request.authorId())
                    .orElseThrow(() -> new ResourceNotFoundException("Author not found: " + request.authorId()));
            post.setAuthor(author);
        }
        if (request.viewCount() != null) {
            post.setViewCount(request.viewCount());
        }
        if (request.isPublished() != null) {
            post.setIsPublished(request.isPublished());
        }
    }

    private NewsPostResponse mapToResponse(NewsPost post) {
        return new NewsPostResponse(
                post.getId(),
                post.getTitle(),
                post.getSlug(),
                post.getThumbnailUrl(),
                post.getSummary(),
                post.getContent(),
                post.getCategory(),
                post.getAuthor() != null ? post.getAuthor().getId() : null,
                post.getViewCount(),
                post.getIsPublished(),
                post.getCreatedAt()
        );
    }
}

