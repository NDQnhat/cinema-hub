package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.NewsPostRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.NewsPostResponse;
import com.ptit.movie.service.NewsPostService;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@PreAuthorize("hasRole('ADMIN')")
@RequiredArgsConstructor
@Tag(name = "News", description = "Quản lý tin tức")
public class AdminNewsController extends BaseAdminController {

    private final NewsPostService newsPostService;

    @GetMapping("/news")
    public ResponseEntity<ApiResponse<List<NewsPostResponse>>> getAllNews() {
        return ResponseEntity.ok(ApiResponse.success(newsPostService.getAllNews(), "Success"));
    }

    @GetMapping("/news/{id}")
    public ResponseEntity<ApiResponse<NewsPostResponse>> getNewsById(@PathVariable Long id) {
        return ResponseEntity.ok(ApiResponse.success(newsPostService.getNewsById(id), "Success"));
    }

    @PostMapping("/news")
    public ResponseEntity<ApiResponse<NewsPostResponse>> createNews(@Valid @RequestBody NewsPostRequest request) {
        NewsPostResponse response = newsPostService.createNews(request);
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(response, "Created successfully"));
    }

    @PutMapping("/news/{id}")
    public ResponseEntity<ApiResponse<NewsPostResponse>> updateNews(
            @PathVariable Long id,
            @Valid @RequestBody NewsPostRequest request) {
        NewsPostResponse response = newsPostService.updateNews(id, request);
        return ResponseEntity.ok(ApiResponse.success(response, "Updated successfully"));
    }

    @DeleteMapping("/news/{id}")
    public ResponseEntity<ApiResponse<Void>> deleteNews(@PathVariable Long id) {
        newsPostService.deleteNews(id);
        return ResponseEntity.ok(ApiResponse.success(null, "Deleted successfully"));
    }
}

