package com.ptit.movie.controller.admin;

import com.ptit.movie.dto.response.ApiResponse;
import com.ptit.movie.dto.response.PersonOptionResponse;
import com.ptit.movie.repository.DirectorRepository;
import io.swagger.v3.oas.annotations.tags.Tag;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;

@RestController
@RequiredArgsConstructor
@Tag(name = "Director", description = "Danh sach dao dien")
public class AdminDirectorController extends BaseAdminController {

    private final DirectorRepository directorRepository;

    @GetMapping("/directors")
    public ResponseEntity<ApiResponse<List<PersonOptionResponse>>> getAllDirectors() {
        List<PersonOptionResponse> directors = directorRepository.findAll()
                .stream()
                .map(director -> new PersonOptionResponse(
                        director.getId(),
                        director.getFullName(),
                        director.getFullName()
                ))
                .toList();

        return ResponseEntity.ok(ApiResponse.success(directors, "Success"));
    }
}
