package com.ptit.movie.repository;

import com.ptit.movie.entity.Seat;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.util.List;

@Repository
public interface SeatRepository extends JpaRepository<Seat, Long> {
    java.util.Optional<Seat> findByIdAndIsDeletedFalse(Long id);

    List<Seat> findByRoomIdAndIsDeletedFalse(Long roomId);

    List<Seat> findByRoomIdAndIsDeletedFalseOrderByRowAscSeatNumberAsc(Long roomId);

    long countByRoomIdAndIsDeletedFalse(Long roomId);

    long countByRoomCinemaIdAndIsDeletedFalse(Long cinemaId);

    void deleteByRoomId(Long roomId);

    void deleteByRoomCinemaId(Long cinemaId);

    @Modifying
    @Query("UPDATE Seat s SET s.isDeleted = true, s.deletedAt = :deletedAt, s.isActive = false WHERE s.id = :id")
    int softDeleteById(@Param("id") Long id, @Param("deletedAt") java.time.LocalDateTime deletedAt);

    @Modifying
    @Query("UPDATE Seat s SET s.isDeleted = true, s.deletedAt = :deletedAt, s.isActive = false WHERE s.room.id = :roomId")
    int softDeleteByRoomId(@Param("roomId") Long roomId, @Param("deletedAt") java.time.LocalDateTime deletedAt);

    @Modifying
    @Query("UPDATE Seat s SET s.isDeleted = true, s.deletedAt = :deletedAt, s.isActive = false WHERE s.room.cinema.id = :cinemaId")
    int softDeleteByRoomCinemaId(@Param("cinemaId") Long cinemaId, @Param("deletedAt") java.time.LocalDateTime deletedAt);
}

