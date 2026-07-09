package com.ptit.movie.repository;

import com.ptit.movie.entity.Director;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

@Repository
public interface DirectorRepository extends JpaRepository<Director, Long> {
    @Query("SELECT COUNT(m) FROM Movie m WHERE m.director.id = :directorId")
    long countMovies(@Param("directorId") Long directorId);
}
