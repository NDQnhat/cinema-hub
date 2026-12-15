package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.request.PersonRequest;
import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.PersonResponse;
import com.ptit.movie.entity.Actor;
import com.ptit.movie.exception.BusinessException;
import com.ptit.movie.exception.ResourceNotFoundException;
import com.ptit.movie.repository.ActorRepository;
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
@Tag(name = "Actor", description = "Quan ly dien vien")
public class AdminActorController extends BaseAdminController {

    private final ActorRepository actorRepository;

    @GetMapping("/actors")
    @Transactional(readOnly = true)
    public ResponseEntity<ApiResponse<List<PersonResponse>>> getAllActors() {
        Map<Long, Long> movieCountByActor = actorRepository.countMovieAssignmentsGroupedByActor().stream()
                .collect(Collectors.toMap(
                        row -> ((Number) row[0]).longValue(),
                        row -> ((Number) row[1]).longValue(),
                        Long::sum));
        List<PersonResponse> actors = actorRepository.findAll().stream()
                .map(actor -> mapToResponse(actor, movieCountByActor.getOrDefault(actor.getId(), 0L)))
                .toList();
        return ResponseEntity.ok(ApiResponse.success(actors, "Success"));
    }

    @GetMapping("/actors/{id}")
    @Transactional(readOnly = true)
    public ResponseEntity<ApiResponse<PersonResponse>> getActorById(@PathVariable Long id) {
        Actor actor = findActor(id);
        return ResponseEntity.ok(ApiResponse.success(mapToResponse(actor), "Success"));
    }

    @PostMapping("/actors")
    @Transactional
    public ResponseEntity<ApiResponse<PersonResponse>> createActor(@Valid @RequestBody PersonRequest request) {
        Actor actor = new Actor();
        applyRequest(actor, request);
        Actor saved = actorRepository.save(actor);
        return ResponseEntity.status(HttpStatus.CREATED).body(ApiResponse.success(mapToResponse(saved), "Created successfully"));
    }

    @PutMapping("/actors/{id}")
    @Transactional
    public ResponseEntity<ApiResponse<PersonResponse>> updateActor(
            @PathVariable Long id,
            @Valid @RequestBody PersonRequest request) {
        Actor actor = findActor(id);
        applyRequest(actor, request);
        return ResponseEntity.ok(ApiResponse.success(mapToResponse(actorRepository.save(actor)), "Updated successfully"));
    }

    @DeleteMapping("/actors/{id}")
    @Transactional
    public ResponseEntity<ApiResponse<Void>> deleteActor(@PathVariable Long id) {
        Actor actor = findActor(id);
        if (actorRepository.countMovieAssignments(id) > 0) {
            throw new BusinessException("Cannot delete actor because related movies still exist");
        }
        actorRepository.delete(actor);
        return ResponseEntity.ok(ApiResponse.success(null, "Deleted successfully"));
    }

    private Actor findActor(Long id) {
        return actorRepository.findById(id)
                .orElseThrow(() -> new ResourceNotFoundException("Actor not found: " + id));
    }

    private void applyRequest(Actor actor, PersonRequest request) {
        actor.setFullName(request.fullName().trim());
        actor.setAvatarUrl(blankToNull(request.avatarUrl()));
        actor.setBio(blankToNull(request.bio()));
    }

    private PersonResponse mapToResponse(Actor actor) {
        return mapToResponse(actor, actorRepository.countMovieAssignments(actor.getId()));
    }

    private PersonResponse mapToResponse(Actor actor, long movieCount) {
        return new PersonResponse(
                actor.getId(),
                actor.getFullName(),
                actor.getFullName(),
                actor.getAvatarUrl(),
                actor.getBio(),
                movieCount
        );
    }

    private String blankToNull(String value) {
        return value == null || value.isBlank() ? null : value.trim();
    }
}
