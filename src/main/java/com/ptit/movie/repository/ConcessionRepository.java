package com.ptit.movie.repository;

import com.ptit.movie.entity.Concession;
import jakarta.persistence.LockModeType;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Lock;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.util.Optional;

@Repository
public interface ConcessionRepository extends JpaRepository<Concession, Long> {
    @Lock(LockModeType.PESSIMISTIC_WRITE)
    @Query("SELECT c FROM Concession c WHERE c.id = :id")
    Optional<Concession> findByIdWithLock(@Param("id") Long id);
}
