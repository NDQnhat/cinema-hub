package admincatalog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

const localDateLayout = "2006-01-02"

// PersonRequest mirrors com.ptit.movie.dto.request.PersonRequest.
type PersonRequest struct {
	FullName  string  `json:"full_name"`
	AvatarURL *string `json:"avatar_url"`
	Bio       *string `json:"bio"`
}

// Validate enforces PersonRequest Bean Validation rules before blankToNull normalization.
func (r *PersonRequest) Validate() error {
	var errs []string
	if strings.TrimSpace(r.FullName) == "" {
		errs = append(errs, "full_name: fullName is required")
	} else if utf8.RuneCountInString(r.FullName) > 255 {
		errs = append(errs, "full_name: fullName must not exceed 255 characters")
	}
	if r.AvatarURL != nil && utf8.RuneCountInString(*r.AvatarURL) > 500 {
		errs = append(errs, "avatar_url: avatarUrl must not exceed 500 characters")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// PersonResponse mirrors com.ptit.movie.dto.response.PersonResponse.
// MovieCount intentionally omits `omitempty` so 0 is always serialized.
type PersonResponse struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	FullName   string  `json:"full_name"`
	AvatarURL  *string `json:"avatar_url,omitempty"`
	Bio        *string `json:"bio,omitempty"`
	MovieCount int64   `json:"movie_count"`
}

// GenreRequest mirrors com.ptit.movie.dto.request.GenreRequest.
type GenreRequest struct {
	Name string  `json:"name"`
	Slug *string `json:"slug"`
}

// Validate enforces GenreRequest Bean Validation rules.
func (r *GenreRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return &httpx.ValidationError{Errors: []string{"name: name is required"}}
	}
	return nil
}

// MovieCreateRequest mirrors com.ptit.movie.dto.request.MovieCreateRequest,
// accepting canonical snake_case and @JsonAlias camelCase JSON keys.
type MovieCreateRequest struct {
	Title           string              `json:"title"`
	Description     string              `json:"description"`
	DurationMinutes *int                `json:"duration_minutes"`
	ReleaseDate     *string             `json:"release_date"`
	EndDate         *string             `json:"end_date"`
	AgeLimit        *int                `json:"age_limit"`
	PosterURL       string              `json:"poster_url"`
	TrailerURL      string              `json:"trailer_url"`
	Status          *domain.MovieStatus `json:"status"`
	Country         string              `json:"country"`
	Type            *domain.MovieType   `json:"type"`
	DirectorID      *int64              `json:"director_id"`
	GenreIDs        []int32             `json:"genre_ids"`
	ActorIDs        []int64             `json:"actor_ids"`
}

// UnmarshalJSON accepts snake_case (preferred if both exist) and camelCase aliases
// while validating strict YYYY-MM-DD dates, enums, and non-null slice elements.
func (r *MovieCreateRequest) UnmarshalJSON(data []byte) error {
	m, err := decodeJSONObject(data)
	if err != nil {
		return err
	}
	var out MovieCreateRequest
	if err := decodeField(m, "title", "", &out.Title); err != nil {
		return err
	}
	if err := decodeField(m, "description", "", &out.Description); err != nil {
		return err
	}
	if err := decodeField(m, "duration_minutes", "durationMinutes", &out.DurationMinutes); err != nil {
		return err
	}
	if out.ReleaseDate, err = decodeOptionalDate(m, "release_date", "releaseDate"); err != nil {
		return err
	}
	if out.EndDate, err = decodeOptionalDate(m, "end_date", "endDate"); err != nil {
		return err
	}
	if err := decodeField(m, "age_limit", "ageLimit", &out.AgeLimit); err != nil {
		return err
	}
	if err := decodeField(m, "poster_url", "posterUrl", &out.PosterURL); err != nil {
		return err
	}
	if err := decodeField(m, "trailer_url", "trailerUrl", &out.TrailerURL); err != nil {
		return err
	}
	if out.Status, err = decodeOptionalMovieStatus(m, "status"); err != nil {
		return err
	}
	if err := decodeField(m, "country", "", &out.Country); err != nil {
		return err
	}
	if out.Type, err = decodeOptionalMovieType(m, "type"); err != nil {
		return err
	}
	if err := decodeField(m, "director_id", "directorId", &out.DirectorID); err != nil {
		return err
	}
	if raw, ok := pickRaw(m, "genre_ids", "genreIds"); ok {
		slice, err := decodeInt32Slice(raw, "genre_ids")
		if err != nil {
			return err
		}
		out.GenreIDs = slice
	}
	if raw, ok := pickRaw(m, "actor_ids", "actorIds"); ok {
		slice, err := decodeInt64Slice(raw, "actor_ids")
		if err != nil {
			return err
		}
		out.ActorIDs = slice
	}
	*r = out
	return nil
}

// Validate enforces all MovieCreateRequest Bean Validation annotations in deterministic order.
func (r *MovieCreateRequest) Validate() error {
	var errs []string
	if strings.TrimSpace(r.Title) == "" {
		errs = append(errs, "title: Title is required")
	}
	if strings.TrimSpace(r.Description) == "" {
		errs = append(errs, "description: Description is required")
	}
	if r.DurationMinutes == nil {
		errs = append(errs, "duration_minutes: Duration is required")
	} else if *r.DurationMinutes < 1 {
		errs = append(errs, "duration_minutes: Duration must be at least 1 minute")
	}
	if r.ReleaseDate == nil {
		errs = append(errs, "release_date: Release date is required")
	}
	if r.EndDate == nil {
		errs = append(errs, "end_date: End date is required")
	}
	if r.AgeLimit == nil {
		errs = append(errs, "age_limit: Age limit is required")
	} else if *r.AgeLimit < 0 {
		errs = append(errs, "age_limit: Age limit must be at least 0")
	}
	if strings.TrimSpace(r.PosterURL) == "" {
		errs = append(errs, "poster_url: Poster URL is required")
	}
	if strings.TrimSpace(r.TrailerURL) == "" {
		errs = append(errs, "trailer_url: Trailer URL is required")
	}
	if strings.TrimSpace(r.Country) == "" {
		errs = append(errs, "country: Country is required")
	}
	if r.DirectorID == nil {
		errs = append(errs, "director_id: Director is required")
	}
	if len(r.GenreIDs) == 0 {
		errs = append(errs, "genre_ids: At least one genre is required")
	}
	if len(r.ActorIDs) == 0 {
		errs = append(errs, "actor_ids: At least one actor is required")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// MovieUpdateRequest mirrors com.ptit.movie.dto.request.MovieUpdateRequest,
// distinguishing omitted/null slices (nil -> preserve) from empty slices (&[]T{} -> clear).
type MovieUpdateRequest struct {
	Title           *string             `json:"title"`
	Description     *string             `json:"description"`
	DurationMinutes *int                `json:"duration_minutes"`
	ReleaseDate     *string             `json:"release_date"`
	EndDate         *string             `json:"end_date"`
	AgeLimit        *int                `json:"age_limit"`
	PosterURL       *string             `json:"poster_url"`
	TrailerURL      *string             `json:"trailer_url"`
	Status          *domain.MovieStatus `json:"status"`
	Country         *string             `json:"country"`
	Type            *domain.MovieType   `json:"type"`
	DirectorID      *int64              `json:"director_id"`
	GenreIDs        *[]int32            `json:"genre_ids"`
	ActorIDs        *[]int64            `json:"actor_ids"`
}

// UnmarshalJSON accepts snake_case (preferred if both exist) and camelCase aliases.
func (r *MovieUpdateRequest) UnmarshalJSON(data []byte) error {
	m, err := decodeJSONObject(data)
	if err != nil {
		return err
	}
	var out MovieUpdateRequest
	if err := decodeField(m, "title", "", &out.Title); err != nil {
		return err
	}
	if err := decodeField(m, "description", "", &out.Description); err != nil {
		return err
	}
	if err := decodeField(m, "duration_minutes", "durationMinutes", &out.DurationMinutes); err != nil {
		return err
	}
	if out.ReleaseDate, err = decodeOptionalDate(m, "release_date", "releaseDate"); err != nil {
		return err
	}
	if out.EndDate, err = decodeOptionalDate(m, "end_date", "endDate"); err != nil {
		return err
	}
	if err := decodeField(m, "age_limit", "ageLimit", &out.AgeLimit); err != nil {
		return err
	}
	if err := decodeField(m, "poster_url", "posterUrl", &out.PosterURL); err != nil {
		return err
	}
	if err := decodeField(m, "trailer_url", "trailerUrl", &out.TrailerURL); err != nil {
		return err
	}
	if out.Status, err = decodeOptionalMovieStatus(m, "status"); err != nil {
		return err
	}
	if err := decodeField(m, "country", "", &out.Country); err != nil {
		return err
	}
	if out.Type, err = decodeOptionalMovieType(m, "type"); err != nil {
		return err
	}
	if err := decodeField(m, "director_id", "directorId", &out.DirectorID); err != nil {
		return err
	}
	if raw, ok := pickRaw(m, "genre_ids", "genreIds"); ok && !isJSONNull(raw) {
		slice, err := decodeInt32Slice(raw, "genre_ids")
		if err != nil {
			return err
		}
		out.GenreIDs = &slice
	}
	if raw, ok := pickRaw(m, "actor_ids", "actorIds"); ok && !isJSONNull(raw) {
		slice, err := decodeInt64Slice(raw, "actor_ids")
		if err != nil {
			return err
		}
		out.ActorIDs = &slice
	}
	*r = out
	return nil
}

// Validate enforces MovieUpdateRequest Bean Validation annotations.
func (r *MovieUpdateRequest) Validate() error {
	var errs []string
	if r.DurationMinutes != nil && *r.DurationMinutes < 1 {
		errs = append(errs, "duration_minutes: Duration must be at least 1 minute")
	}
	if r.AgeLimit != nil && *r.AgeLimit < 0 {
		errs = append(errs, "age_limit: Age limit must be at least 0")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// NewsPostRequest mirrors com.ptit.movie.dto.request.NewsPostRequest plus festival metadata.
type NewsPostRequest struct {
	Title        *string              `json:"title"`
	Slug         *string              `json:"slug"`
	ThumbnailURL *string              `json:"thumbnail_url"`
	Summary      *string              `json:"summary"`
	Content      *string              `json:"content"`
	Category     *domain.NewsCategory `json:"category"`
	AuthorID     *int64               `json:"author_id"`
	ViewCount    *int                 `json:"view_count"`
	IsPublished  *bool                `json:"is_published"`
	EventDate    *string              `json:"event_date"`
	Location     *string              `json:"location"`
	Images       *string              `json:"images"`
}

// UnmarshalJSON enforces strict JSON object syntax and NewsCategory enum validation.
func (r *NewsPostRequest) UnmarshalJSON(data []byte) error {
	m, err := decodeJSONObject(data)
	if err != nil {
		return err
	}
	var out NewsPostRequest
	if err := decodeField(m, "title", "", &out.Title); err != nil {
		return err
	}
	if err := decodeField(m, "slug", "", &out.Slug); err != nil {
		return err
	}
	if err := decodeField(m, "thumbnail_url", "", &out.ThumbnailURL); err != nil {
		return err
	}
	if err := decodeField(m, "summary", "", &out.Summary); err != nil {
		return err
	}
	if err := decodeField(m, "content", "", &out.Content); err != nil {
		return err
	}
	if raw, ok := m["category"]; ok && !isJSONNull(raw) {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return fmt.Errorf("invalid category: %w", err)
		}
		cat, err := domain.ParseNewsCategory(s)
		if err != nil {
			return err
		}
		out.Category = &cat
	}
	if err := decodeField(m, "author_id", "", &out.AuthorID); err != nil {
		return err
	}
	if err := decodeField(m, "view_count", "", &out.ViewCount); err != nil {
		return err
	}
	if err := decodeField(m, "is_published", "", &out.IsPublished); err != nil {
		return err
	}
	if err := decodeField(m, "event_date", "eventDate", &out.EventDate); err != nil {
		return err
	}
	if err := decodeField(m, "location", "", &out.Location); err != nil {
		return err
	}
	if raw, ok := pickRaw(m, "images", ""); ok && !isJSONNull(raw) {
		trimmedRaw := bytes.TrimSpace(raw)
		if len(trimmedRaw) > 0 && trimmedRaw[0] == '[' {
			var list []string
			if err := json.Unmarshal(trimmedRaw, &list); err != nil {
				return fmt.Errorf("invalid field images: %w", err)
			}
			encoded, err := json.Marshal(list)
			if err != nil {
				return fmt.Errorf("encode field images: %w", err)
			}
			s := string(encoded)
			out.Images = &s
		} else {
			var s string
			if err := json.Unmarshal(trimmedRaw, &s); err != nil {
				return fmt.Errorf("invalid field images: %w", err)
			}
			out.Images = &s
		}
	}
	*r = out
	return nil
}

func decodeJSONObject(data []byte) (map[string]json.RawMessage, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || trimmed[0] != '{' {
		return nil, errors.New("expected JSON object")
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func isJSONNull(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

func pickRaw(m map[string]json.RawMessage, snakeKey, camelKey string) (json.RawMessage, bool) {
	if raw, ok := m[snakeKey]; ok {
		return raw, true
	}
	if camelKey != "" {
		if raw, ok := m[camelKey]; ok {
			return raw, true
		}
	}
	return nil, false
}

func decodeField(m map[string]json.RawMessage, snakeKey, camelKey string, dst any) error {
	raw, ok := pickRaw(m, snakeKey, camelKey)
	if !ok {
		return nil
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("invalid field %s: %w", snakeKey, err)
	}
	return nil
}

func decodeOptionalDate(m map[string]json.RawMessage, snakeKey, camelKey string) (*string, error) {
	raw, ok := pickRaw(m, snakeKey, camelKey)
	if !ok || isJSONNull(raw) {
		return nil, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", snakeKey, err)
	}
	if _, err := time.Parse(localDateLayout, s); err != nil {
		return nil, fmt.Errorf("invalid %s date format (expected YYYY-MM-DD): %w", snakeKey, err)
	}
	return &s, nil
}

func decodeOptionalMovieStatus(m map[string]json.RawMessage, key string) (*domain.MovieStatus, error) {
	raw, ok := m[key]
	if !ok || isJSONNull(raw) {
		return nil, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", key, err)
	}
	parsed, err := domain.ParseMovieStatus(s)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func decodeOptionalMovieType(m map[string]json.RawMessage, key string) (*domain.MovieType, error) {
	raw, ok := m[key]
	if !ok || isJSONNull(raw) {
		return nil, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", key, err)
	}
	parsed, err := domain.ParseMovieType(s)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func decodeInt32Slice(raw json.RawMessage, field string) ([]int32, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	var ptrs []*int32
	if err := json.Unmarshal(raw, &ptrs); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", field, err)
	}
	out := make([]int32, len(ptrs))
	for i, p := range ptrs {
		if p == nil {
			return nil, fmt.Errorf("invalid %s: null element not allowed", field)
		}
		out[i] = *p
	}
	return out, nil
}

func decodeInt64Slice(raw json.RawMessage, field string) ([]int64, error) {
	if isJSONNull(raw) {
		return nil, nil
	}
	var ptrs []*int64
	if err := json.Unmarshal(raw, &ptrs); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", field, err)
	}
	out := make([]int64, len(ptrs))
	for i, p := range ptrs {
		if p == nil {
			return nil, fmt.Errorf("invalid %s: null element not allowed", field)
		}
		out[i] = *p
	}
	return out, nil
}

func blankToNull(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
