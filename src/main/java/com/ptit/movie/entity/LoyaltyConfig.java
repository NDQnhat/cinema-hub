package com.ptit.movie.entity;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.Id;
import jakarta.persistence.Table;
import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Getter;
import lombok.NoArgsConstructor;
import lombok.Setter;

import java.math.BigDecimal;
import java.time.LocalDateTime;

@Entity
@Table(name = "loyalty_configs")
@Getter
@Setter
@NoArgsConstructor
@AllArgsConstructor
@Builder
public class LoyaltyConfig {

    @Id
    private Long id;

    @Column(name = "vnd_per_point", nullable = false, precision = 10, scale = 0)
    @Builder.Default
    private BigDecimal vndPerPoint = new BigDecimal("10000");

    @Column(name = "point_redeem_value_vnd", nullable = false, precision = 10, scale = 0)
    @Builder.Default
    private BigDecimal pointRedeemValueVnd = new BigDecimal("1000");

    @Column(name = "max_redeem_percent", nullable = false)
    @Builder.Default
    private Integer maxRedeemPercent = 50;

    @Column(name = "silver_min_points", nullable = false)
    @Builder.Default
    private Integer silverMinPoints = 500;

    @Column(name = "silver_min_spend", nullable = false, precision = 14, scale = 0)
    @Builder.Default
    private BigDecimal silverMinSpend = new BigDecimal("2000000");

    @Column(name = "silver_min_tickets", nullable = false)
    @Builder.Default
    private Integer silverMinTickets = 5;

    @Column(name = "silver_multiplier", nullable = false, precision = 4, scale = 2)
    @Builder.Default
    private BigDecimal silverMultiplier = new BigDecimal("1.10");

    @Column(name = "gold_min_points", nullable = false)
    @Builder.Default
    private Integer goldMinPoints = 2000;

    @Column(name = "gold_min_spend", nullable = false, precision = 14, scale = 0)
    @Builder.Default
    private BigDecimal goldMinSpend = new BigDecimal("5000000");

    @Column(name = "gold_min_tickets", nullable = false)
    @Builder.Default
    private Integer goldMinTickets = 15;

    @Column(name = "gold_multiplier", nullable = false, precision = 4, scale = 2)
    @Builder.Default
    private BigDecimal goldMultiplier = new BigDecimal("1.25");

    @Column(name = "platinum_min_points", nullable = false)
    @Builder.Default
    private Integer platinumMinPoints = 5000;

    @Column(name = "platinum_min_spend", nullable = false, precision = 14, scale = 0)
    @Builder.Default
    private BigDecimal platinumMinSpend = new BigDecimal("10000000");

    @Column(name = "platinum_min_tickets", nullable = false)
    @Builder.Default
    private Integer platinumMinTickets = 30;

    @Column(name = "platinum_multiplier", nullable = false, precision = 4, scale = 2)
    @Builder.Default
    private BigDecimal platinumMultiplier = new BigDecimal("1.50");

    @Column(name = "updated_at")
    private LocalDateTime updatedAt;
}
