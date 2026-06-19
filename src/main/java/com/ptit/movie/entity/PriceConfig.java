package com.ptit.movie.entity;

import com.ptit.movie.entity.converter.HallTypeConverter;
import com.ptit.movie.entity.enums.HallType;
import com.ptit.movie.entity.enums.PriceDayType;
import com.ptit.movie.entity.enums.TimeSlot;
import jakarta.persistence.Column;
import jakarta.persistence.Convert;
import jakarta.persistence.Entity;
import jakarta.persistence.EnumType;
import jakarta.persistence.Enumerated;
import jakarta.persistence.FetchType;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.JoinColumn;
import jakarta.persistence.ManyToOne;
import jakarta.persistence.Table;
import jakarta.persistence.UniqueConstraint;
import java.math.BigDecimal;
import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Getter;
import lombok.NoArgsConstructor;
import lombok.Setter;

@Entity
@Table(
        name = "price_configs",
        uniqueConstraints = {
                @UniqueConstraint(
                        name = "uq_price_config_business_key",
                        columnNames = {"day_type", "time_slot", "seat_type_id", "hall_type"}
                )
        }
)
@Getter
@Setter
@NoArgsConstructor
@AllArgsConstructor
@Builder
public class PriceConfig {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    private Integer id;

    @Enumerated(EnumType.STRING)
    @Column(name = "day_type", nullable = false)
    private PriceDayType dayType;

    @Enumerated(EnumType.STRING)
    @Column(name = "time_slot", nullable = false)
    private TimeSlot timeSlot;

    @ManyToOne(fetch = FetchType.LAZY)
    @JoinColumn(name = "seat_type_id", nullable = false)
    private SeatType seatType;

    @Convert(converter = HallTypeConverter.class)
    @Column(name = "hall_type", nullable = false)
    private HallType hallType;

    @Column(name = "surcharge_amount", precision = 10, scale = 0)
    private BigDecimal surchargeAmount;
}
