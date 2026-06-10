package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.NewsPostRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.NewsPostResponse;
import com.ptit.movie.entity.enums.NewsCategory;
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
@Tag(name = "Festival", description = "Quản lý sự kiện/festival")
public class AdminFestivalController extends BaseAdminController {

    private final NewsPostService newsPostService;

    @GetMapping("/festivals")
    public ResponseEntity<ApiResponse<List<NewsPostResponse>>> getAllFestivals() {
        return ResponseEntity.ok(ApiResponse.success(newsPostService.getByCategory(NewsCategory.EVENT), "Success"));
    }

    @PostMapping("/festivals")
    public ResponseEntity<ApiResponse<NewsPostResponse>> createFestival(@Valid @RequestBody NewsPostRequest request) {
        NewsPostResponse response = newsPostService.createNews(toFestivalRequest(request));
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(response, "Created successfully"));
    }

    @PutMapping("/festivals/{id}")
    public ResponseEntity<ApiResponse<NewsPostResponse>> updateFestival(
            @PathVariable Long id,
            @Valid @RequestBody NewsPostRequest request) {
        NewsPostResponse response = newsPostService.updateNews(id, toFestivalRequest(request));
        return ResponseEntity.ok(ApiResponse.success(response, "Updated successfully"));
    }

    @DeleteMapping("/festivals/{id}")
    public ResponseEntity<ApiResponse<Void>> deleteFestival(@PathVariable Long id) {
        newsPostService.deleteNews(id);
        return ResponseEntity.ok(ApiResponse.success(null, "Deleted successfully"));
    }

    private NewsPostRequest toFestivalRequest(NewsPostRequest request) {
        return new NewsPostRequest(
                request.title(),
                request.slug(),
                request.thumbnailUrl(),
                request.summary(),
                request.content(),
                NewsCategory.EVENT,
                request.authorId(),
                request.viewCount(),
                request.isPublished()
        );
    }
}

