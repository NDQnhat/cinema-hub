package com.ptit.movie.repository;

import com.ptit.movie.entity.Seat;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import java.util.List;

@Repository
public interface SeatRepository extends JpaRepository<Seat, Long> {
    List<Seat> findByRoomId(Long roomId);

    List<Seat> findByRoomIdOrderByRowAscSeatNumberAsc(Long roomId);

    void deleteByRoomId(Long roomId);

    void deleteByRoomCinemaId(Long cinemaId);
}

