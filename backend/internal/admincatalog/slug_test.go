package admincatalog

import (
	"strings"
	"testing"
	"time"
)

func strPtr(s string) *string { return &s }

func TestSlugifyVietnameseMatchesNewsPostServiceTest(t *testing.T) {
	fixed := time.Date(2026, 12, 26, 8, 0, 0, 0, time.UTC)
	fallback := "post-1798272000000"

	cases := []struct {
		name  string
		input *string
		want  string
	}{
		{"nil_input", nil, fallback},
		{"blank_input", strPtr("   \t  "), fallback},
		{"symbols_only", strPtr("!!! — ???"), fallback},
		{"vietnamese_festival_title", strPtr("Liên Hoan Phim Mùa Hè 2026 — Đặc Biệt!"), "lien-hoan-phim-mua-he-2026-dac-biet"},
		{"lowercase_and_uppercase_d_stroke", strPtr("Đường Đua Điện Ảnh đẫm lệ"), "duong-dua-dien-anh-dam-le"},
		{"combining_marks_and_trim_hyphens", strPtr("  --Café & Phim mới (2026)--  "), "cafe-phim-moi-2026"},
		{"numbers_preserved", strPtr("Top 10 Phim Hay Nhất 2026"), "top-10-phim-hay-nhat-2026"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := slugifyVietnamese(tc.input, fixed)
			if got != tc.want {
				t.Fatalf("slugifyVietnamese(%v) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestResolveGenreSlugPreservesJavaBehavior(t *testing.T) {
	fixed := time.UnixMilli(1700000000123)

	if got := resolveGenreSlug("Hành Động", strPtr("  custom-slug  "), fixed); got != "custom-slug" {
		t.Fatalf("explicit slug = %q, want custom-slug", got)
	}
	// Blank explicit slug falls back to name-based generation without stripping Vietnamese diacritics.
	got := resolveGenreSlug("  Hành Động  ", strPtr("   "), fixed)
	want := "hành-động-1700000000123"
	if got != want {
		t.Fatalf("generated genre slug = %q, want %q", got, want)
	}
}

func TestBuildMovieSlugPreservesUntrimmedLowercase(t *testing.T) {
	fixed := time.UnixMilli(1700000000999)
	got := buildMovieSlug(" Mai 2026 ", fixed)
	want := "-mai-2026--1700000000999"
	if got != want {
		t.Fatalf("buildMovieSlug = %q, want %q", got, want)
	}
	if !strings.HasSuffix(got, "-1700000000999") {
		t.Fatalf("missing millis suffix: %q", got)
	}
}
