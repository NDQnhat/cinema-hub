package com.ptit.movie.repository;

import com.ptit.movie.entity.Cinema;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.stereotype.Repository;

import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import java.util.List;

@Repository
public interface CinemaRepository extends JpaRepository<Cinema, Long> {
    java.util.Optional<Cinema> findByIdAndIsDeletedFalse(Long id);
    List<Cinema> findByIsDeletedFalse();
    List<Cinema> findByIsActiveTrue();
    List<Cinema> findByCityIgnoreCaseAndIsActiveTrueAndIsDeletedFalse(String city);

    @Query(value = "SELECT c, " +
            "(6371 * acos(LEAST(1.0, GREATEST(-1.0, cos(radians(:latitude)) * cos(radians(c.latitude)) * cos(radians(c.longitude) - radians(:longitude)) + sin(radians(:latitude)) * sin(radians(c.latitude)))))) AS distance " +
            "FROM Cinema c " +
            "WHERE c.isActive = true AND c.isDeleted = false AND c.latitude IS NOT NULL AND c.longitude IS NOT NULL " +
            "ORDER BY distance ASC")
    List<Object[]> findNearbyCinemas(@Param("latitude") Double latitude, @Param("longitude") Double longitude);

    @Modifying
    @Query("UPDATE Cinema c SET c.isDeleted = true, c.deletedAt = :deletedAt, c.isActive = false WHERE c.id = :id")
    int softDeleteById(@Param("id") Long id, @Param("deletedAt") java.time.LocalDateTime deletedAt);
}
