package admincatalog

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var nonAlnumASCII = regexp.MustCompile(`[^a-z0-9]+`)

var vietnameseDReplacer = strings.NewReplacer("đ", "d", "Đ", "D")

// slugifyVietnamese mirrors NewsPostServiceImpl.slugifyVietnamese exactly:
// trims input, maps đ/Đ -> d/D, decomposes with Unicode NFD, strips combining marks (\p{M}+),
// lowercases, collapses non-[a-z0-9] runs to "-", trims leading/trailing "-",
// and falls back to "post-<unixMillis>" when input or resulting slug is blank.
func slugifyVietnamese(input *string, now time.Time) string {
	if input == nil || strings.TrimSpace(*input) == "" {
		return fmt.Sprintf("post-%d", now.UnixMilli())
	}
	replaced := vietnameseDReplacer.Replace(strings.TrimSpace(*input))
	normalized := norm.NFD.String(replaced)

	var b strings.Builder
	b.Grow(len(normalized))
	for _, r := range normalized {
		if unicode.In(r, unicode.M) {
			continue
		}
		b.WriteRune(r)
	}

	slug := nonAlnumASCII.ReplaceAllString(strings.ToLower(b.String()), "-")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		return fmt.Sprintf("post-%d", now.UnixMilli())
	}
	return slug
}

// resolveGenreSlug mirrors GenreServiceImpl.resolveSlug:
// uses trimmed explicit slug if non-blank, otherwise lowercased trimmed name with
// spaces replaced by "-" and "-<unixMillis>" appended (does NOT strip diacritics).
func resolveGenreSlug(name string, slug *string, now time.Time) string {
	if slug != nil && strings.TrimSpace(*slug) != "" {
		return strings.TrimSpace(*slug)
	}
	base := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(name)), " ", "-")
	return fmt.Sprintf("%s-%d", base, now.UnixMilli())
}

// buildMovieSlug mirrors MovieServiceImpl.mapCreateRequestToMovie:
// lowercases title without trimming, replaces spaces with "-", appends "-<unixMillis>"
// (does NOT strip diacritics).
func buildMovieSlug(title string, now time.Time) string {
	return fmt.Sprintf("%s-%d", strings.ReplaceAll(strings.ToLower(title), " ", "-"), now.UnixMilli())
}
