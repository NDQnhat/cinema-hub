package booking

import (
	"testing"

	"cinema-hub-backend-go/internal/domain"
)

func TestCalculateEarnedPointsExactBasisPoints(t *testing.T) {
	cases := []struct {
		name       string
		paid       int64
		vndPerPt   int64
		multBps    int64
		wantPoints int
	}{
		{"bronze exact", 100000, 10000, 100, 10},
		{"silver 1.10 floor", 99999, 10000, 110, 10},
		{"gold 1.25 floor", 100000, 10000, 125, 12},
		{"platinum 1.50 floor", 99999, 10000, 150, 14},
		{"truncates ratio scale 4 first", 1, 3, 150, 0},
		{"zero paid", 0, 10000, 150, 0},
		{"zero divisor", 100000, 0, 150, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateEarnedPoints(tc.paid, tc.vndPerPt, tc.multBps)
			if got != tc.wantPoints {
				t.Errorf("CalculateEarnedPoints(%d, %d, %d) = %d, want %d", tc.paid, tc.vndPerPt, tc.multBps, got, tc.wantPoints)
			}
		})
	}
}

func TestCalculateLoyaltyTierAndFormatting(t *testing.T) {
	cfg := DefaultLoyaltyConfig()
	if got := CalculateLoyaltyTier(0, 0, 0, cfg); got != domain.LoyaltyTierBronze {
		t.Fatalf("got %s, want BRONZE", got)
	}
	if got := CalculateLoyaltyTier(500, 0, 0, cfg); got != domain.LoyaltyTierSilver {
		t.Fatalf("got %s, want SILVER", got)
	}
	if got := CalculateLoyaltyTier(0, 5000000, 0, cfg); got != domain.LoyaltyTierGold {
		t.Fatalf("got %s, want GOLD", got)
	}
	if got := CalculateLoyaltyTier(0, 0, 30, cfg); got != domain.LoyaltyTierPlatinum {
		t.Fatalf("got %s, want PLATINUM", got)
	}
	if got := FormatMultiplierBps(100); got != "1" {
		t.Fatalf("FormatMultiplierBps(100) = %q", got)
	}
	if got := FormatMultiplierBps(110); got != "1.10" {
		t.Fatalf("FormatMultiplierBps(110) = %q", got)
	}
	if got := FormatMultiplierBps(150); got != "1.50" {
		t.Fatalf("FormatMultiplierBps(150) = %q", got)
	}
	if LoyaltyTierRank(domain.LoyaltyTierPlatinum) <= LoyaltyTierRank(domain.LoyaltyTierGold) {
		t.Fatal("tier rank ordering invalid")
	}
}

func TestParseDecimalBpsAndVND(t *testing.T) {
	if bps, err := parseDecimalBps([]byte("1.25"), 100); err != nil || bps != 125 {
		t.Fatalf("got bps=%d err=%v", bps, err)
	}
	if bps, err := parseDecimalBps("1.10", 100); err != nil || bps != 110 {
		t.Fatalf("got bps=%d err=%v", bps, err)
	}
	if bps, err := parseDecimalBps(nil, 110); err != nil || bps != 110 {
		t.Fatalf("got bps=%d err=%v", bps, err)
	}
	if v, err := parseDecimalVND([]byte("120000.00")); err != nil || v != 120000 {
		t.Fatalf("got v=%d err=%v", v, err)
	}
	if b, err := scanNullableBitBool([]byte{0}); err != nil || b == nil || *b != false {
		t.Fatalf("got b=%v err=%v", b, err)
	}
	if b, err := scanNullableBitBool([]byte{1}); err != nil || b == nil || *b != true {
		t.Fatalf("got b=%v err=%v", b, err)
	}
	if b, err := scanNullableBitBool(nil); err != nil || b != nil {
		t.Fatalf("expected nil for SQL NULL, got %v err=%v", b, err)
	}
}
