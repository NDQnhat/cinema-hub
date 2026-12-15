package com.ptit.movie.repository;

import com.ptit.movie.entity.Room;
import jakarta.persistence.LockModeType;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Lock;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.util.List;

@Repository
public interface RoomRepository extends JpaRepository<Room, Long> {
    java.util.Optional<Room> findByIdAndIsDeletedFalse(Long id);

    @Lock(LockModeType.PESSIMISTIC_WRITE)
    @Query("SELECT r FROM Room r WHERE r.id = :id AND r.isDeleted = false")
    java.util.Optional<Room> findWithLockByIdAndIsDeletedFalse(@Param("id") Long id);

    List<Room> findByIsDeletedFalse();

    List<Room> findByCinemaIdAndIsDeletedFalse(Long cinemaId);

    long countByCinemaIdAndIsDeletedFalse(Long cinemaId);

    @Query("SELECT r.cinema.id, COUNT(r) FROM Room r WHERE r.isDeleted = false GROUP BY r.cinema.id")
    List<Object[]> countActiveRoomsGroupedByCinema();

    void deleteByCinemaId(Long cinemaId);

    @Modifying
    @Query("UPDATE Room r SET r.isDeleted = true, r.deletedAt = :deletedAt, r.isActive = false WHERE r.id = :id")
    int softDeleteById(@Param("id") Long id, @Param("deletedAt") java.time.LocalDateTime deletedAt);

    @Modifying
    @Query("UPDATE Room r SET r.isDeleted = true, r.deletedAt = :deletedAt, r.isActive = false WHERE r.cinema.id = :cinemaId")
    int softDeleteByCinemaId(@Param("cinemaId") Long cinemaId, @Param("deletedAt") java.time.LocalDateTime deletedAt);
}
