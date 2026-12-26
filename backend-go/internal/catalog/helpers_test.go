package catalog

import (
	"errors"
	"strings"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/domain"

	"github.com/go-sql-driver/mysql"
)

func strPtr(s string) *string { return &s }
func i32Ptr(v int32) *int32   { return &v }
func i64Ptr(v int64) *int64   { return &v }
func boolPtr(v bool) *bool    { return &v }

func TestSafePageRequest(t *testing.T) {
	cases := []struct {
		inPage, inSize     int
		wantPage, wantSize int
	}{
		{-2, 0, 0, 1},
		{0, 5, 0, 5},
		{3, 100, 3, 100},
		{1, 500, 1, 100},
		{-10, -5, 0, 1},
	}
	for _, tc := range cases {
		gp, gs := safePageRequest(tc.inPage, tc.inSize)
		if gp != tc.wantPage || gs != tc.wantSize {
			t.Errorf("safePageRequest(%d, %d) = (%d, %d), want (%d, %d)",
				tc.inPage, tc.inSize, gp, gs, tc.wantPage, tc.wantSize)
		}
	}
}

func TestParseMovieStatus(t *testing.T) {
	for _, blank := range []string{"", "   ", "\t"} {
		st, err := parseMovieStatus(blank)
		if err != nil || st != nil {
			t.Fatalf("parseMovieStatus(%q) = (%v, %v), want (nil, nil)", blank, st, err)
		}
	}

	st, err := parseMovieStatus("  stopped ")
	if err != nil || st == nil || *st != domain.MovieStatusEnded {
		t.Fatalf("parseMovieStatus(stopped) = (%v, %v), want ENDED", st, err)
	}

	st, err = parseMovieStatus("coming_soon")
	if err != nil || st == nil || *st != domain.MovieStatusComingSoon {
		t.Fatalf("parseMovieStatus(coming_soon) = (%v, %v), want COMING_SOON", st, err)
	}

	_, err = parseMovieStatus("BOGUS")
	var bizErr *domain.BusinessException
	if !errors.As(err, &bizErr) {
		t.Fatalf("expected BusinessException for BOGUS, got %T (%v)", err, err)
	}
	wantMsg := "Invalid movie status: BOGUS. Allowed values: COMING_SOON, NOW_SHOWING, ENDED"
	if bizErr.Message != wantMsg {
		t.Fatalf("message = %q, want %q", bizErr.Message, wantMsg)
	}
}

func TestResolveMovieStatus(t *testing.T) {
	today := "2026-12-26"
	cases := []struct {
		name    string
		release *string
		end     *string
		want    domain.MovieStatus
	}{
		{"nil dates", nil, nil, domain.MovieStatusNowShowing},
		{"today equals release", strPtr("2026-12-26"), strPtr("2027-01-10"), domain.MovieStatusNowShowing},
		{"today equals end", strPtr("2026-12-01"), strPtr("2026-12-26"), domain.MovieStatusNowShowing},
		{"future release", strPtr("2026-12-27"), strPtr("2027-01-10"), domain.MovieStatusComingSoon},
		{"past end overrides future release", strPtr("2027-01-01"), strPtr("2026-12-25"), domain.MovieStatusEnded},
		{"past end only", nil, strPtr("2026-12-25"), domain.MovieStatusEnded},
	}
	for _, tc := range cases {
		if got := resolveMovieStatus(tc.release, tc.end, today); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestResolveShowtimeStatus(t *testing.T) {
	now := time.Date(2026, 12, 26, 15, 0, 0, 0, time.Local)
	cancelled := domain.ShowtimeStatusCancelled
	scheduled := domain.ShowtimeStatusScheduled

	cases := []struct {
		name   string
		stored *domain.ShowtimeStatus
		start  time.Time
		end    time.Time
		want   domain.ShowtimeStatus
	}{
		{"cancelled beats past end", &cancelled, now.Add(-3 * time.Hour), now.Add(-1 * time.Hour), domain.ShowtimeStatusCancelled},
		{"now equals end -> ENDED", &scheduled, now.Add(-2 * time.Hour), now, domain.ShowtimeStatusEnded},
		{"now after end -> ENDED", &scheduled, now.Add(-2 * time.Hour), now.Add(-time.Second), domain.ShowtimeStatusEnded},
		{"now equals start -> ONGOING", &scheduled, now, now.Add(2 * time.Hour), domain.ShowtimeStatusOngoing},
		{"now between start and end -> ONGOING", nil, now.Add(-10 * time.Minute), now.Add(10 * time.Minute), domain.ShowtimeStatusOngoing},
		{"now before start -> SCHEDULED", &scheduled, now.Add(time.Second), now.Add(2 * time.Hour), domain.ShowtimeStatusScheduled},
	}
	for _, tc := range cases {
		if got := resolveShowtimeStatus(tc.stored, tc.start, tc.end, now); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestCalculatePromotionDiscount(t *testing.T) {
	cases := []struct {
		name     string
		dtype    domain.DiscountType
		value    int64
		finalAmt int64
		maxDisc  *int64
		want     int64
		wantErr  bool
	}{
		{"percent round down .25", domain.DiscountTypePercent, 5, 100001, nil, 5000, false},
		{"percent round half up .50", domain.DiscountTypePercent, 5, 100010, nil, 5001, false},
		{"percent exact 15%", domain.DiscountTypePercent, 15, 100000, nil, 15000, false},
		{"percent capped by max_discount", domain.DiscountTypePercent, 50, 200000, i64Ptr(30000), 30000, false},
		{"percent 0 yields 0", domain.DiscountTypePercent, 0, 100000, nil, 0, false},
		{"fixed amount normal", domain.DiscountTypeFixedAmount, 25000, 100000, nil, 25000, false},
		{"fixed clamped to finalAmount", domain.DiscountTypeFixedAmount, 150000, 100000, nil, 100000, false},
		{"negative percent rejected", domain.DiscountTypePercent, -5, 100000, nil, 0, true},
		{"negative fixed rejected", domain.DiscountTypeFixedAmount, -1, 100000, nil, 0, true},
		{"unknown type rejected", domain.DiscountType("BOGUS"), 10, 100000, nil, 0, true},
	}
	for _, tc := range cases {
		got, err := calculatePromotionDiscount(tc.dtype, tc.value, tc.finalAmt, tc.maxDisc)
		if tc.wantErr {
			if err == nil {
				t.Errorf("%s: expected error, got %d", tc.name, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: unexpected error: %v", tc.name, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestDecimalInt64AndNullBitBool(t *testing.T) {
	var d decimalInt64
	for _, tc := range []struct {
		src  any
		want int64
	}{
		{[]byte("120000"), 120000},
		{"120000.00", 120000},
		{int64(0), 0},
		{uint64(55000), 55000},
	} {
		if err := d.Scan(tc.src); err != nil {
			t.Fatalf("decimalInt64.Scan(%#v) failed: %v", tc.src, err)
		}
		if int64(d) != tc.want {
			t.Fatalf("decimalInt64.Scan(%#v) = %d, want %d", tc.src, d, tc.want)
		}
	}
	if err := d.Scan("12.5"); err == nil {
		t.Fatal("expected error for fractional decimal 12.5")
	}

	var b nullBitBool
	if err := b.Scan(nil); err != nil || b.Valid || b.Ptr() != nil {
		t.Fatalf("nullBitBool(nil) = (%+v, %v), want invalid", b, err)
	}
	for _, tc := range []struct {
		src  any
		want bool
	}{
		{[]byte{0}, false},
		{[]byte{1}, true},
		{int64(0), false},
		{int64(1), true},
		{false, false},
		{true, true},
		{"0", false},
		{"1", true},
	} {
		if err := b.Scan(tc.src); err != nil || !b.Valid || b.Bool != tc.want {
			t.Fatalf("nullBitBool.Scan(%#v) = (%+v, %v), want valid=%v", tc.src, b, err, tc.want)
		}
	}
}

func TestIsMySQLDupEntry(t *testing.T) {
	err := &mysql.MySQLError{Number: 1062, Message: "Duplicate entry '1' for key 'promotion_usages.uq_promotion_usage_booking'"}
	if !isMySQLDupEntry(err, "uq_promotion_usage_booking") {
		t.Fatal("expected match for uq_promotion_usage_booking")
	}
	if isMySQLDupEntry(err, "uq_user_movie") {
		t.Fatal("should not match unrelated constraint")
	}
	if isMySQLDupEntry(&mysql.MySQLError{Number: 1451, Message: "uq_promotion_usage_booking"}, "uq_promotion_usage_booking") {
		t.Fatal("should not match non-1062 error")
	}
}

func TestBuildMovieSearchQueryAllPermutations(t *testing.T) {
	mType := domain.MovieTypeAction
	for mask := 0; mask < 32; mask++ {
		var f MovieSearchFilter
		hasKW := mask&1 != 0
		hasGenre := mask&2 != 0
		hasType := mask&4 != 0
		hasCountry := mask&8 != 0
		hasYear := mask&16 != 0

		if hasKW {
			f.Keyword = strPtr("  Mai' OR 1=1--  ")
		}
		if hasGenre {
			f.GenreID = i32Ptr(7)
		}
		if hasType {
			f.Type = &mType
		}
		if hasCountry {
			f.Country = strPtr(" Vietnam ")
		}
		if hasYear {
			f.Year = i32Ptr(2026)
		}

		q := buildMovieSearchQuery(f, 10, 20)

		if !strings.HasPrefix(q.countSQL, "SELECT COUNT(DISTINCT m.id) FROM movies m") {
			t.Fatalf("mask=%d bad countSQL: %s", mask, q.countSQL)
		}
		if !strings.HasPrefix(q.idSQL, "SELECT DISTINCT m.id FROM movies m") || !strings.HasSuffix(q.idSQL, "ORDER BY m.id ASC LIMIT ? OFFSET ?") {
			t.Fatalf("mask=%d bad idSQL: %s", mask, q.idSQL)
		}
		// Never interpolate user-supplied strings into SQL.
		if strings.Contains(q.idSQL, "OR 1=1") || strings.Contains(q.idSQL, "Vietnam") || strings.Contains(q.idSQL, "ACTION") || strings.Contains(q.idSQL, "2026") {
			t.Fatalf("mask=%d SQL contains interpolated user value: %s", mask, q.idSQL)
		}
		if strings.Contains(q.idSQL, "LEFT JOIN movie_actors") != hasKW {
			t.Fatalf("mask=%d actor join mismatch: %s", mask, q.idSQL)
		}
		if strings.Contains(q.idSQL, "INNER JOIN movie_genres_mapping") != hasGenre {
			t.Fatalf("mask=%d genre join mismatch: %s", mask, q.idSQL)
		}

		wantArgs := 0
		if hasKW {
			wantArgs += 2
		}
		if hasGenre {
			wantArgs++
		}
		if hasType {
			wantArgs++
		}
		if hasCountry {
			wantArgs++
		}
		if hasYear {
			wantArgs++
		}
		if len(q.countArgs) != wantArgs || len(q.idArgs) != wantArgs+2 {
			t.Fatalf("mask=%d arg len mismatch: count=%d id=%d want=%d", mask, len(q.countArgs), len(q.idArgs), wantArgs)
		}
		if hasKW {
			wantPat := "%  mai' or 1=1--  %"
			if q.countArgs[0] != wantPat || q.countArgs[1] != wantPat {
				t.Fatalf("mask=%d keyword pattern = %q, want %q (no trim)", mask, q.countArgs[0], wantPat)
			}
		}
		if hasCountry {
			found := false
			for _, a := range q.countArgs {
				if a == " Vietnam " {
					found = true
				}
			}
			if !found {
				t.Fatalf("mask=%d country raw value missing from args: %v", mask, q.countArgs)
			}
		}
		if q.idArgs[len(q.idArgs)-2] != 10 || q.idArgs[len(q.idArgs)-1] != 20 {
			t.Fatalf("mask=%d pagination args mismatch: %v", mask, q.idArgs)
		}
	}
}
