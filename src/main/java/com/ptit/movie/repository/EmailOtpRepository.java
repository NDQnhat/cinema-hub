package com.ptit.movie.repository;

import com.ptit.movie.entity.EmailOtp;
import com.ptit.movie.entity.enums.OtpPurpose;
import jakarta.persistence.LockModeType;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Lock;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;
import org.springframework.stereotype.Repository;

import java.time.LocalDateTime;
import java.util.Optional;

@Repository
public interface EmailOtpRepository extends JpaRepository<EmailOtp, Long> {

    @Lock(LockModeType.PESSIMISTIC_WRITE)
    @Query("SELECT o FROM EmailOtp o WHERE o.email = :email AND o.purpose = :purpose")
    Optional<EmailOtp> findWithLockByEmailAndPurpose(
            @Param("email") String email,
            @Param("purpose") OtpPurpose purpose);

    Optional<EmailOtp> findByEmailAndPurpose(String email, OtpPurpose purpose);

    @Modifying
    @Query("DELETE FROM EmailOtp o WHERE (o.expiresAt IS NULL OR o.expiresAt < :cutoff) " +
           "AND (o.resetTokenExpiresAt IS NULL OR o.resetTokenExpiresAt < :cutoff) " +
           "AND (o.blockedUntil IS NULL OR o.blockedUntil < :cutoff)")
    int purgeStale(@Param("cutoff") LocalDateTime cutoff);
}
