package com.ptit.movie.service;

import com.ptit.movie.dto.request.NewsPostRequest;
import com.ptit.movie.dto.response.NewsPostResponse;
import com.ptit.movie.entity.NewsPost;
import com.ptit.movie.entity.User;
import com.ptit.movie.entity.enums.NewsCategory;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.NewsPostRepository;
import com.ptit.movie.repository.UserRepository;
import com.ptit.movie.service.impl.NewsPostServiceImpl;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import java.time.LocalDateTime;
import java.util.List;
import java.util.Optional;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
public class NewsPostServiceTest {

    @Mock
    private NewsPostRepository newsPostRepository;

    @Mock
    private UserRepository userRepository;

    @InjectMocks
    private NewsPostServiceImpl newsPostService;

    private NewsPost newsPost;
    private User author;

    @BeforeEach
    void setUp() {
        author = User.builder()
                .id(1L)
                .email("author@example.com")
                .fullName("Author Name")
                .build();

        newsPost = NewsPost.builder()
                .id(1L)
                .title("Test Title")
                .slug("test-title")
                .thumbnailUrl("http://example.com/image.jpg")
                .summary("Test Summary")
                .content("Test Content")
                .category(NewsCategory.NEWS)
                .author(author)
                .viewCount(0)
                .isPublished(true)
                .createdAt(LocalDateTime.now())
                .build();
    }

    @Test
    void getAllNews_Success() {
        when(newsPostRepository.findAll()).thenReturn(List.of(newsPost));

        List<NewsPostResponse> response = newsPostService.getAllNews();

        assertNotNull(response);
        assertEquals(1, response.size());
        assertEquals("Test Title", response.get(0).title());
    }

    @Test
    void getByCategory_Success() {
        when(newsPostRepository.findByCategoryOrderByCreatedAtDesc(NewsCategory.NEWS)).thenReturn(List.of(newsPost));

        List<NewsPostResponse> response = newsPostService.getByCategory(NewsCategory.NEWS);

        assertNotNull(response);
        assertEquals(1, response.size());
        assertEquals(NewsCategory.NEWS, response.get(0).category());
    }

    @Test
    void getNewsById_Success() {
        when(newsPostRepository.findById(1L)).thenReturn(Optional.of(newsPost));

        NewsPostResponse response = newsPostService.getNewsById(1L);

        assertNotNull(response);
        assertEquals(1L, response.id());
        assertEquals("Test Title", response.title());
    }

    @Test
    void getNewsById_NotFound() {
        when(newsPostRepository.findById(1L)).thenReturn(Optional.empty());

        assertThrows(ResourceNotFoundException.class, () -> newsPostService.getNewsById(1L));
    }

    @Test
    void createNews_Success() {
        NewsPostRequest request = new NewsPostRequest(
                "New Title", "new-title", "http://example.com/thumb.jpg",
                "New Summary", "New Content", NewsCategory.NEWS, 1L, 0, true
        );

        when(userRepository.findById(1L)).thenReturn(Optional.of(author));
        when(newsPostRepository.save(any(NewsPost.class))).thenAnswer(invocation -> {
            NewsPost post = invocation.getArgument(0);
            post.setId(2L);
            return post;
        });

        NewsPostResponse response = newsPostService.createNews(request);

        assertNotNull(response);
        assertEquals(2L, response.id());
        assertEquals("New Title", response.title());
        assertEquals(1L, response.authorId());
    }

    @Test
    void updateNews_Success() {
        NewsPostRequest request = new NewsPostRequest(
                "Updated Title", null, null, null, null, null, null, null, null
        );

        when(newsPostRepository.findById(1L)).thenReturn(Optional.of(newsPost));
        when(newsPostRepository.save(any(NewsPost.class))).thenReturn(newsPost);

        NewsPostResponse response = newsPostService.updateNews(1L, request);

        assertNotNull(response);
        assertEquals("Updated Title", response.title());
    }

    @Test
    void deleteNews_Success() {
        when(newsPostRepository.findById(1L)).thenReturn(Optional.of(newsPost));
        doNothing().when(newsPostRepository).delete(newsPost);

        assertDoesNotThrow(() -> newsPostService.deleteNews(1L));
        verify(newsPostRepository, times(1)).delete(newsPost);
    }

    @Test
    void createNews_normalizesVietnameseSlugAndDisambiguatesDuplicates() {
        NewsPostRequest req = new NewsPostRequest(
                "Liên Hoan Phim Mùa Hè 2026 — Đặc Biệt!",
                null,
                null,
                "Tóm tắt",
                "Nội dung",
                NewsCategory.EVENT,
                1L,
                null,
                true
        );

        when(userRepository.findById(1L)).thenReturn(Optional.of(author));
        when(newsPostRepository.existsBySlug("lien-hoan-phim-mua-he-2026-dac-biet")).thenReturn(true);
        when(newsPostRepository.existsBySlug("lien-hoan-phim-mua-he-2026-dac-biet-2")).thenReturn(false);
        when(newsPostRepository.save(any(NewsPost.class))).thenAnswer(inv -> {
            NewsPost p = inv.getArgument(0);
            p.setId(5L);
            return p;
        });

        NewsPostResponse resp = newsPostService.createNews(req);
        assertEquals("lien-hoan-phim-mua-he-2026-dac-biet-2", resp.slug());
        assertTrue(resp.isPublished());
        assertEquals(0, resp.viewCount());
    }
}
