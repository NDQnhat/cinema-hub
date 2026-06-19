package com.ptit.movie.repository;

import com.ptit.movie.entity.Movie;
import com.ptit.movie.entity.enums.MovieStatus;
import com.ptit.movie.entity.enums.MovieType;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.repository.EntityGraph;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.JpaSpecificationExecutor;
import org.springframework.stereotype.Repository;

import java.util.Optional;

@Repository
public interface MovieRepository extends JpaRepository<Movie, Long>, JpaSpecificationExecutor<Movie> {
    
    @EntityGraph(attributePaths = {"director", "genres", "actors", "actors.actor"})
    Page<Movie> findByStatus(MovieStatus status, Pageable pageable);

    @EntityGraph(attributePaths = {"director", "genres", "actors", "actors.actor"})
    Page<Movie> findByType(MovieType type, Pageable pageable);

    @EntityGraph(attributePaths = {"director", "genres", "actors", "actors.actor"})
    Optional<Movie> findById(Long id);

    @EntityGraph(attributePaths = {"director", "genres", "actors", "actors.actor"})
    Page<Movie> findAll(Pageable pageable);
}
