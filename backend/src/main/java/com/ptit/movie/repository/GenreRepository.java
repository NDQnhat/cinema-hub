package com.ptit.movie.repository;

import com.ptit.movie.entity.Genre;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

@Repository
public interface GenreRepository extends JpaRepository<Genre, Integer> {
    @Modifying
    @Query(value = "DELETE FROM movie_genres_mapping WHERE genre_id = :genreId", nativeQuery = true)
    void deleteMovieAssociations(@Param("genreId") Integer genreId);
}
