package com.ptit.movie.repository;

import com.ptit.movie.entity.Movie;
import com.ptit.movie.entity.enums.MovieStatus;
import com.ptit.movie.entity.enums.MovieType;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.repository.EntityGraph;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.JpaSpecificationExecutor;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.time.LocalDate;
import java.util.Optional;

@Repository
public interface MovieRepository extends JpaRepository<Movie, Long>, JpaSpecificationExecutor<Movie> {
    
    @EntityGraph(attributePaths = {"director", "genres", "actors", "actors.actor"})
    Page<Movie> findByStatus(MovieStatus status, Pageable pageable);

    @EntityGraph(attributePaths = {"director", "genres", "actors", "actors.actor"})
    @Query("""
            SELECT m FROM Movie m
            WHERE (:status = com.ptit.movie.entity.enums.MovieStatus.COMING_SOON AND m.releaseDate > :today)
               OR (:status = com.ptit.movie.entity.enums.MovieStatus.NOW_SHOWING
                   AND (m.releaseDate IS NULL OR m.releaseDate <= :today)
                   AND (m.endDate IS NULL OR m.endDate >= :today))
               OR (:status = com.ptit.movie.entity.enums.MovieStatus.ENDED AND m.endDate < :today)
            """)
    Page<Movie> findByScreeningStatus(
            @Param("status") MovieStatus status,
            @Param("today") LocalDate today,
            Pageable pageable);

    @EntityGraph(attributePaths = {"director", "genres", "actors", "actors.actor"})
    Page<Movie> findByType(MovieType type, Pageable pageable);

    @EntityGraph(attributePaths = {"director", "genres", "actors", "actors.actor"})
    Optional<Movie> findById(Long id);

    @EntityGraph(attributePaths = {"director", "genres", "actors", "actors.actor"})
    Page<Movie> findAll(Pageable pageable);
}
