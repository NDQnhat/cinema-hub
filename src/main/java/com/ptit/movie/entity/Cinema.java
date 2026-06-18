package com.ptit.movie.entity;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.Table;
import java.time.LocalDateTime;
import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Getter;
import lombok.NoArgsConstructor;
import lombok.Setter;

import java.util.Set;
import java.util.HashSet;
import java.math.BigDecimal;
import jakarta.persistence.OneToMany;

@Entity
@Table(name = "cinemas", indexes = {
    @jakarta.persistence.Index(name = "idx_cinema_city", columnList = "city"),
    @jakarta.persistence.Index(name = "idx_cinema_deleted_active", columnList = "is_deleted, is_active")
})
@Getter
@Setter
@NoArgsConstructor
@AllArgsConstructor
@Builder
public class Cinema {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    private Long id;

    @Column(nullable = false, length = 200)
    private String name;

    @Column(nullable = false, length = 400)
    private String address;

    @Column(nullable = false, length = 100)
    private String city;

    @Column(length = 30)
    private String phone;

    @Column(name = "parking_info", columnDefinition = "TEXT")
    private String parkingInfo;

    @Column(precision = 10, scale = 8)
    private BigDecimal latitude;

    @Column(precision = 11, scale = 8)
    private BigDecimal longitude;

    @Column(name = "is_active")
    private Boolean isActive;

    @Column(name = "is_deleted", nullable = false)
    @Builder.Default
    private Boolean isDeleted = false;

    @Column(name = "deleted_at")
    private LocalDateTime deletedAt;

    @OneToMany(mappedBy = "cinema", cascade = jakarta.persistence.CascadeType.PERSIST, fetch = jakarta.persistence.FetchType.LAZY)
    @lombok.Builder.Default
    private Set<Room> rooms = new HashSet<>();
}

