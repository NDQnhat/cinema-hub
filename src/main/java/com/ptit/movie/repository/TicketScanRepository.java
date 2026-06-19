package com.ptit.movie.repository;

import com.ptit.movie.entity.TicketScan;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

@Repository
public interface TicketScanRepository extends JpaRepository<TicketScan, Long> {
}
