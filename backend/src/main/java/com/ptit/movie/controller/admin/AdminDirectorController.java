package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.PersonRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.PersonResponse;
import com.ptit.movie.entity.Director;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.DirectorRepository;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.security.access.prepost.PreAuthorize;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;
import java.util.Map;
import java.util.stream.Collectors;

@RestController
@PreAuthorize("hasRole('ADMIN')")
@RequiredArgsConstructor
@Tag(name = "Director", description = "Quan ly dao dien")
public class AdminDirectorController extends BaseAdminController {

    private final DirectorRepository directorRepository;

    @GetMapping("/directors")
    @Transactional(readOnly = true)
    public ResponseEntity<ApiResponse<List<PersonResponse>>> getAllDirectors() {
        Map<Long, Long> movieCountByDirector = directorRepository.countMoviesGroupedByDirector().stream()
                .collect(Collectors.toMap(
                        row -> ((Number) row[0]).longValue(),
                        row -> ((Number) row[1]).longValue(),
                        Long::sum));
        List<PersonResponse> directors = directorRepository.findAll().stream()
                .map(director -> mapToResponse(director, movieCountByDirector.getOrDefault(director.getId(), 0L)))
                .toList();
        return ResponseEntity.ok(ApiResponse.success(directors, "Success"));
    }

    @GetMapping("/directors/{id}")
    @Transactional(readOnly = true)
    public ResponseEntity<ApiResponse<PersonResponse>> getDirectorById(@PathVariable Long id) {
        Director director = findDirector(id);
        return ResponseEntity.ok(ApiResponse.success(mapToResponse(director), "Success"));
    }

    @PostMapping("/directors")
    @Transactional
    public ResponseEntity<ApiResponse<PersonResponse>> createDirector(@Valid @RequestBody PersonRequest request) {
        Director director = new Director();
        applyRequest(director, request);
        Director saved = directorRepository.save(director);
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(mapToResponse(saved), "Created successfully"));
    }

    @PutMapping("/directors/{id}")
    @Transactional
    public ResponseEntity<ApiResponse<PersonResponse>> updateDirector(
            @PathVariable Long id,
            @Valid @RequestBody PersonRequest request) {
        Director director = findDirector(id);
        applyRequest(director, request);
        return ResponseEntity.ok(ApiResponse.success(mapToResponse(directorRepository.save(director)), "Updated successfully"));
    }

    @DeleteMapping("/directors/{id}")
    @Transactional
    public ResponseEntity<ApiResponse<Void>> deleteDirector(@PathVariable Long id) {
        Director director = findDirector(id);
        if (directorRepository.countMovies(id) > 0) {
            throw new BusinessException("Cannot delete director because related movies still exist");
        }
        directorRepository.delete(director);
        return ResponseEntity.ok(ApiResponse.success(null, "Deleted successfully"));
    }

    private Director findDirector(Long id) {
        return directorRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Director not found: " + id));
    }

    private void applyRequest(Director director, PersonRequest request) {
        director.setFullName(request.fullName().trim());
        director.setAvatarUrl(blankToNull(request.avatarUrl()));
    }

    private PersonResponse mapToResponse(Director director) {
        return mapToResponse(director, directorRepository.countMovies(director.getId()));
    }

    private PersonResponse mapToResponse(Director director, long movieCount) {
        return new PersonResponse(
                director.getId(),
                director.getFullName(),
                director.getFullName(),
                director.getAvatarUrl(),
                null,
                movieCount
        );
    }

    private String blankToNull(String value) {
        return value == null || value.isBlank() ? null : value.trim();
    }
}
