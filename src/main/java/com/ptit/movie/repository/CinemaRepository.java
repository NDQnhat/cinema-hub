package com.ptit.movie.repository;

import com.ptit.movie.entity.Cinema;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import java.util.List;

@Repository
public interface CinemaRepository extends JpaRepository<Cinema, Long> {
    List<Cinema> findByIsActiveTrue();
    List<Cinema> findByCityIgnoreCaseAndIsActiveTrue(String city);

    @Query(value = "SELECT c, " +
            "(6371 * acos(cos(radians(:latitude)) * cos(radians(c.latitude)) * cos(radians(c.longitude) - radians(:longitude)) + sin(radians(:latitude)) * sin(radians(c.latitude)))) AS distance " +
            "FROM Cinema c " +
            "WHERE c.isActive = true " +
            "ORDER BY distance ASC")
    List<Object[]> findNearbyCinemas(@Param("latitude") Double latitude, @Param("longitude") Double longitude);
}
