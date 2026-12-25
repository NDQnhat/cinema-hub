package com.ptit.movie.controller.client;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.NewsPostResponse;
import com.ptit.movie.entity.enums.NewsCategory;
import com.ptit.movie.service.NewsPostService;
import io.swagger.v3.oas.annotations.Operation;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/movies/news")
@RequiredArgsConstructor
@Tag(name = "Client News", description = "Endpoints cho khách hàng xem tin tức điện ảnh")
public class NewsController {

    private final NewsPostService newsPostService;

    @Operation(summary = "Lấy tất cả bài viết tin tức")
    @GetMapping
    public ResponseEntity<ApiResponse<List<NewsPostResponse>>> getAllNews() {
        List<NewsPostResponse> news = newsPostService.getPublishedNews();
        return ResponseEntity.ok(ApiResponse.success(news, "Success"));
    }

    @Operation(summary = "Lấy bài viết theo chuyên mục")
    @GetMapping("/category/{category}")
    public ResponseEntity<ApiResponse<List<NewsPostResponse>>> getByCategory(@PathVariable NewsCategory category) {
        List<NewsPostResponse> news = newsPostService.getPublishedByCategory(category);
        return ResponseEntity.ok(ApiResponse.success(news, "Success"));
    }

    @Operation(summary = "Xem chi tiết bài viết theo ID")
    @GetMapping("/{id}")
    public ResponseEntity<ApiResponse<NewsPostResponse>> getNewsById(@PathVariable Long id) {
        NewsPostResponse news = newsPostService.getPublishedNewsById(id);
        return ResponseEntity.ok(ApiResponse.success(news, "Success"));
    }
}
