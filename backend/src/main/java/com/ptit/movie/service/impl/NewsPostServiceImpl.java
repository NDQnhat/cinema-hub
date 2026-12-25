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

import java.text.Normalizer;
import java.time.LocalDateTime;
import java.util.List;
import java.util.Locale;
import java.util.regex.Pattern;

@Service
@RequiredArgsConstructor
public class NewsPostServiceImpl implements NewsPostService {

    private static final Pattern COMBINING_DIACRITICS = Pattern.compile("\\p{M}+");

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
        applyRequest(post, request, null);
        post.setCreatedAt(LocalDateTime.now());
        if (post.getIsPublished() == null) {
            post.setIsPublished(Boolean.TRUE);
        }
        if (post.getViewCount() == null) {
            post.setViewCount(0);
        }
        return mapToResponse(newsPostRepository.save(post));
    }

    @Override
    @Transactional
    public NewsPostResponse updateNews(Long id, NewsPostRequest request) {
        NewsPost post = newsPostRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("News post not found: " + id));
        applyRequest(post, request, id);
        return mapToResponse(newsPostRepository.save(post));
    }

    @Override
    @Transactional
    public void deleteNews(Long id) {
        NewsPost post = newsPostRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("News post not found: " + id));
        newsPostRepository.delete(post);
    }

    private void applyRequest(NewsPost post, NewsPostRequest request, Long existingId) {
        if (request.title() != null) {
            post.setTitle(request.title().trim());
        }
        String rawSlug = request.slug() != null && !request.slug().isBlank()
                ? request.slug()
                : (post.getSlug() == null ? request.title() : null);
        if (rawSlug != null) {
            post.setSlug(ensureUniqueSlug(slugifyVietnamese(rawSlug), existingId));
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

    String slugifyVietnamese(String input) {
        if (input == null || input.isBlank()) {
            return "post-" + System.currentTimeMillis();
        }
        String replaced = input.trim().replace('đ', 'd').replace('Đ', 'D');
        String normalized = Normalizer.normalize(replaced, Normalizer.Form.NFD);
        String withoutDiacritics = COMBINING_DIACRITICS.matcher(normalized).replaceAll("");
        String slug = withoutDiacritics
                .toLowerCase(Locale.ROOT)
                .replaceAll("[^a-z0-9]+", "-")
                .replaceAll("^-+|-+$", "");
        return slug.isBlank() ? "post-" + System.currentTimeMillis() : slug;
    }

    private String ensureUniqueSlug(String baseSlug, Long existingId) {
        String candidate = baseSlug;
        int suffix = 2;
        while (existingId == null
                ? newsPostRepository.existsBySlug(candidate)
                : newsPostRepository.existsBySlugAndIdNot(candidate, existingId)) {
            candidate = baseSlug + "-" + suffix;
            suffix++;
        }
        return candidate;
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
