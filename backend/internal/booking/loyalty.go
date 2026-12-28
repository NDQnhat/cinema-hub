package booking

import (
	"fmt"
	"math/big"

	"cinema-hub-backend-go/internal/domain"
)

const loyaltyConfigSingletonID int64 = 1

// LoyaltyConfigRecord represents the singleton row in loyalty_configs.
// Multipliers are stored as integer basis points (x100: 1.10 -> 110, 1.25 -> 125, 1.50 -> 150).
type LoyaltyConfigRecord struct {
	ID                 int64
	VNDPerPoint        int64
	PointRedeemVND     int64
	MaxRedeemPercent   int
	SilverMinPoints    int
	SilverMinSpend     int64
	SilverMinTickets   int
	SilverMultBps      int64
	GoldMinPoints      int
	GoldMinSpend       int64
	GoldMinTickets     int
	GoldMultBps        int64
	PlatinumMinPoints  int
	PlatinumMinSpend   int64
	PlatinumMinTickets int
	PlatinumMultBps    int64
}

// DefaultLoyaltyConfig matches migrations/V4__loyalty_config_and_tiers.sql defaults.
func DefaultLoyaltyConfig() LoyaltyConfigRecord {
	return LoyaltyConfigRecord{
		ID:                 loyaltyConfigSingletonID,
		VNDPerPoint:        10000,
		PointRedeemVND:     1000,
		MaxRedeemPercent:   50,
		SilverMinPoints:    500,
		SilverMinSpend:     2000000,
		SilverMinTickets:   5,
		SilverMultBps:      110,
		GoldMinPoints:      2000,
		GoldMinSpend:       5000000,
		GoldMinTickets:     15,
		GoldMultBps:        125,
		PlatinumMinPoints:  5000,
		PlatinumMinSpend:   10000000,
		PlatinumMinTickets: 30,
		PlatinumMultBps:    150,
	}
}

// CalculateEarnedPoints mirrors MembershipServiceImpl.java:234-239 with exact big.Int math (zero float64):
//
//	paidAmount.divide(vndPerPoint, 4, RoundingMode.DOWN).multiply(multiplier).setScale(0, RoundingMode.FLOOR)
//
// multiplierBps is scaled by 100 (e.g. 1.25 -> 125).
func CalculateEarnedPoints(paidAmount, vndPerPoint, multiplierBps int64) int {
	if paidAmount <= 0 || vndPerPoint <= 0 || multiplierBps <= 0 {
		return 0
	}
	scale4 := big.NewInt(10000)
	denom := big.NewInt(vndPerPoint)

	// Truncate paidAmount / vndPerPoint to 4 decimal places (RoundingMode.DOWN).
	scaledRatio := new(big.Int).Mul(big.NewInt(paidAmount), scale4)
	scaledRatio.Quo(scaledRatio, denom)

	// Multiply by multiplierBps (scale 2) -> total scale 6, then floor by 1_000_000.
	product := new(big.Int).Mul(scaledRatio, big.NewInt(multiplierBps))
	earned := new(big.Int).Quo(product, big.NewInt(1_000_000))
	if !earned.IsInt64() {
		return int(^uint(0) >> 1)
	}
	return int(earned.Int64())
}

// CalculateLoyaltyTier mirrors MembershipServiceImpl.calculateTier.
func CalculateLoyaltyTier(totalEarned int, totalSpend int64, totalTickets int, cfg LoyaltyConfigRecord) domain.LoyaltyTier {
	if totalEarned >= cfg.PlatinumMinPoints ||
		totalSpend >= cfg.PlatinumMinSpend ||
		totalTickets >= cfg.PlatinumMinTickets {
		return domain.LoyaltyTierPlatinum
	}
	if totalEarned >= cfg.GoldMinPoints ||
		totalSpend >= cfg.GoldMinSpend ||
		totalTickets >= cfg.GoldMinTickets {
		return domain.LoyaltyTierGold
	}
	if totalEarned >= cfg.SilverMinPoints ||
		totalSpend >= cfg.SilverMinSpend ||
		totalTickets >= cfg.SilverMinTickets {
		return domain.LoyaltyTierSilver
	}
	return domain.LoyaltyTierBronze
}

// MultiplierBpsForTier returns integer basis points (x100) for tier.
func MultiplierBpsForTier(tier domain.LoyaltyTier, cfg LoyaltyConfigRecord) int64 {
	switch tier {
	case domain.LoyaltyTierPlatinum:
		return cfg.PlatinumMultBps
	case domain.LoyaltyTierGold:
		return cfg.GoldMultBps
	case domain.LoyaltyTierSilver:
		return cfg.SilverMultBps
	default:
		return 100
	}
}

// LoyaltyTierRank matches LoyaltyTier.ordinal() ordering (BRONZE < SILVER < GOLD < PLATINUM).
func LoyaltyTierRank(tier domain.LoyaltyTier) int {
	switch tier {
	case domain.LoyaltyTierSilver:
		return 1
	case domain.LoyaltyTierGold:
		return 2
	case domain.LoyaltyTierPlatinum:
		return 3
	default:
		return 0
	}
}

// FormatMultiplierBps formats basis points as DECIMAL(4,2) (e.g. 110 -> "1.10", 125 -> "1.25", 100 -> "1").
func FormatMultiplierBps(bps int64) string {
	if bps == 100 {
		return "1"
	}
	whole := bps / 100
	frac := bps % 100
	if frac < 0 {
		frac = -frac
	}
	return fmt.Sprintf("%d.%02d", whole, frac)
}
