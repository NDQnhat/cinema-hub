package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.PersonOptionResponse;
import com.ptit.movie.repository.ActorRepository;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;

@RestController
@RequiredArgsConstructor
@Tag(name = "Actor", description = "Danh sach dien vien")
public class AdminActorController extends BaseAdminController {

    private final ActorRepository actorRepository;

    @GetMapping("/actors")
    public ResponseEntity<ApiResponse<List<PersonOptionResponse>>> getAllActors() {
        List<PersonOptionResponse> actors = actorRepository.findAll()
                .stream()
                .map(actor -> new PersonOptionResponse(
                        actor.getId(),
                        actor.getFullName(),
                        actor.getFullName()
                ))
                .toList();

        return ResponseEntity.ok(ApiResponse.success(actors, "Success"));
    }
}
