package com.ptit.movie.repository;

import com.ptit.movie.entity.Actor;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

@Repository
public interface ActorRepository extends JpaRepository<Actor, Long> {
    @Query("SELECT COUNT(ma) FROM MovieActor ma WHERE ma.actor.id = :actorId")
    long countMovieAssignments(@Param("actorId") Long actorId);
}
