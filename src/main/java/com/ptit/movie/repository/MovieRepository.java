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
import java.util.Collection;
import java.util.List;
import java.util.Optional;

@Repository
public interface MovieRepository extends JpaRepository<Movie, Long>, JpaSpecificationExecutor<Movie> {
    
    Page<Movie> findByStatus(MovieStatus status, Pageable pageable);

    @Query("""
            SELECT m FROM Movie m
            WHERE m.releaseDate > :today
            """)
    Page<Movie> findComingSoon(
            @Param("today") LocalDate today,
            Pageable pageable);

    @Query("""
            SELECT m FROM Movie m
            WHERE (m.releaseDate IS NULL OR m.releaseDate <= :today)
            AND (m.endDate IS NULL OR m.endDate >= :today)
            """)
    Page<Movie> findNowShowing(
            @Param("today") LocalDate today,
            Pageable pageable);

    @Query("""
            SELECT m FROM Movie m
            WHERE m.endDate < :today
            """)
    Page<Movie> findEnded(
            @Param("today") LocalDate today,
            Pageable pageable);

    Page<Movie> findByType(MovieType type, Pageable pageable);

    @EntityGraph(attributePaths = {"director", "genres", "actors", "actors.actor"})
    Optional<Movie> findById(Long id);

    @Query("""
            SELECT DISTINCT m FROM Movie m
            LEFT JOIN FETCH m.director
            LEFT JOIN FETCH m.genres
            LEFT JOIN FETCH m.actors ma
            LEFT JOIN FETCH ma.actor
            WHERE m.id IN :ids
            """)
    List<Movie> findAllWithDetailsByIdIn(@Param("ids") Collection<Long> ids);
}
