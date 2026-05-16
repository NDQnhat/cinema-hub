package com.ptit.movie.repository;

import com.ptit.movie.entity.BookingConcession;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

@Repository
public interface BookingConcessionRepository extends JpaRepository<BookingConcession, Long> {
}
