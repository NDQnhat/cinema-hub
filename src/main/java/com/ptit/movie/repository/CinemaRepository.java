package com.ptit.movie.repository;

import com.ptit.movie.entity.Cinema;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import java.util.List;

@Repository
public interface CinemaRepository extends JpaRepository<Cinema, Long> {
    List<Cinema> findByIsActiveTrue();
    List<Cinema> findByCityIgnoreCaseAndIsActiveTrue(String city);
}
