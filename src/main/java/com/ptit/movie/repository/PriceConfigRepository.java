package com.ptit.movie.repository;

import com.ptit.movie.entity.PriceConfig;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

@Repository
public interface PriceConfigRepository extends JpaRepository<PriceConfig, Integer> {
}

