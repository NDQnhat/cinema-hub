package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/security"
	"cinema-hub-backend-go/internal/server"
)

type staticUserLoader struct {
	users map[string]*security.AuthPrincipal
}

func (l *staticUserLoader) LoadByEmail(_ context.Context, email string) (*security.AuthPrincipal, error) {
	return l.users[email], nil
}

func newTestRouter(t *testing.T, repo *fakeRepo) (http.Handler, *security.JWTService, time.Time) {
	t.Helper()
	fixedNow := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)
	jwtSvc, err := security.NewJWTService("test-secret-key-at-least-32-bytes-long!!", time.Hour, 24*time.Hour)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	loader := &staticUserLoader{
		users: map[string]*security.AuthPrincipal{
			"user@test.local":  {ID: 10, Email: "user@test.local", FullName: "User", Roles: []string{"ROLE_USER"}, Active: true},
			"admin@test.local": {ID: 1, Email: "admin@test.local", FullName: "Admin", Roles: []string{"ROLE_ADMIN"}, Active: true},
			"staff@test.local": {ID: 2, Email: "staff@test.local", FullName: "Staff", Roles: []string{"ROLE_STAFF"}, Active: true},
		},
	}
	db, mock, cleanup := newMockDB(t)
	t.Cleanup(cleanup)
	// Allow tx tests to opt into expectations individually; default tests won't call WithTx.
	_ = mock

	cm := cache.NewManager()
	svc := NewService(db, repo, cm, WithClock(func() time.Time { return fixedNow }))
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := NewHandler(svc, log)
	router := server.NewRouter(server.Dependencies{
		Config:     &config.Config{CORSAllowedOrigins: []string{"http://localhost:5173"}},
		Cache:      cm,
		JWT:        jwtSvc,
		UserLoader: loader,
		Logger:     log,
		StartedAt:  fixedNow,
		Registrars: []server.RouteRegistrar{handler},
	})
	return router, jwtSvc, fixedNow
}

func makeToken(t *testing.T, jwtSvc *security.JWTService, email string) string {
	t.Helper()
	tok, err := jwtSvc.GenerateAccessToken(email)
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	return tok
}

func TestAll27RoutesPrecedenceAndNoCacheHeaders(t *testing.T) {
	var seenCity string
	var seenPromoUser int64
	repo := &fakeRepo{
		listMovieIDsByStatusFn: func(context.Context, *domain.MovieStatus, string, int, int) ([]int64, int64, error) {
			return []int64{1}, 1, nil
		},
		listMovieIDsSortedFn: func(context.Context, bool, int, int) ([]int64, int64, error) { return []int64{}, 0, nil },
		listMovieIDsByTypeFn: func(context.Context, domain.MovieType, int, int) ([]int64, int64, error) { return []int64{}, 0, nil },
		searchMovieIDsFn:     func(context.Context, MovieSearchFilter, int, int) ([]int64, int64, error) { return []int64{}, 0, nil },
		hydrateMoviesByIDsFn: func(context.Context, []int64, string) ([]MovieResponseDTO, error) {
			return []MovieResponseDTO{{
				ID: 1, Title: "Film", DurationMinutes: 100, AgeLimit: 0, Status: "NOW_SHOWING",
				GenreIDs: []int32{}, GenreNames: []string{}, ActorIDs: []int64{}, ActorNames: []string{},
			}}, nil
		},
		getGenreByIDFn: func(context.Context, int32) (*GenreResponse, error) {
			return &GenreResponse{ID: 1, Name: "Action", Slug: "action"}, nil
		},
		listCinemasFn: func(context.Context) ([]CinemaResponse, error) {
			return []CinemaResponse{{ID: 1, Name: "C1", Address: "A", City: "Hanoi", IsActive: boolPtr(false), RoomCount: 0}}, nil
		},
		getCinemaByIDFn: func(context.Context, int64) (*CinemaResponse, error) {
			return &CinemaResponse{ID: 1, Name: "C1", Address: "A", City: "Hanoi", IsActive: boolPtr(false), RoomCount: 0}, nil
		},
		listCinemasByCityFn: func(_ context.Context, city string) ([]CinemaResponse, error) {
			seenCity = city
			return []CinemaResponse{}, nil
		},
		getShowtimeByIDFn: func(context.Context, int64) (*ShowtimeRecord, error) {
			now := time.Date(2026, 12, 26, 15, 0, 0, 0, time.Local)
			return &ShowtimeRecord{ID: 1, MovieID: 1, RoomID: 9, StartTime: now, EndTime: now.Add(time.Hour), BasePrice: 0, MovieTitle: strPtr("Film")}, nil
		},
		listActiveConcessionsFn: func(context.Context) ([]ConcessionResponse, error) {
			return []ConcessionResponse{{ID: 1, Name: "Combo", Price: 0, Category: "COMBO", IsActive: boolPtr(true), Stock: 0}}, nil
		},
		listSavedPromoCodesFn: func(_ context.Context, userID int64) ([]string, error) {
			seenPromoUser = userID
			return []string{"TET2026"}, nil
		},
		getPublishedNewsByIDFn: func(context.Context, int64) (*NewsPostResponse, error) {
			return &NewsPostResponse{ID: 1, Title: "N", Slug: "n", Content: "<p>hi</p>", ViewCount: func() *int { v := 0; return &v }(), IsPublished: boolPtr(true)}, nil
		},
	}

	router, jwtSvc, _ := newTestRouter(t, repo)
	userTok := makeToken(t, jwtSvc, "user@test.local")

	// All 22 public GET routes must succeed without Authorization and include NoCache headers.
	publicGETs := []string{
		"/api/v1/movies",
		"/api/v1/movies/1",
		"/api/v1/movies/coming-soon",
		"/api/v1/movies/sort-by-duration?order=desc",
		"/api/v1/movies/by-type?type=ACTION",
		"/api/v1/movies/search?keyword=film&genreId=1&type=ACTION&country=VN&year=2026",
		"/api/v1/genres",
		"/api/v1/genres/1",
		"/api/v1/cinemas",
		"/api/v1/cinemas/1",
		"/api/v1/cinemas/city/" + url.PathEscape("Hồ Chí Minh"),
		"/api/v1/cinemas/nearby?lat=21.0&lng=105.8&radius=5",
		"/api/v1/showtimes/1",
		"/api/v1/showtimes/by-movie?movieId=1&date=2026-12-27",
		"/api/v1/showtimes/by-movie/dates?movieId=1",
		"/api/v1/showtimes/by-cinema?cinemaId=1&date=2026-12-27",
		"/api/v1/combos",
		"/api/v1/reviews/movie/1",
		"/api/v1/promotions/public",
		"/api/v1/movies/news",
		"/api/v1/movies/news/category/NEWS",
		"/api/v1/movies/news/1",
	}
	for _, path := range publicGETs {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d body=%s", path, rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); !strings.Contains(got, "no-store") {
			t.Fatalf("GET %s missing NoCache header: %q", path, got)
		}
	}

	if seenCity != "Hồ Chí Minh" {
		t.Fatalf("UTF-8 city param decoded as %q, want %q", seenCity, "Hồ Chí Minh")
	}

	// Protected GET /promotions/saved succeeds for USER.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/promotions/saved", nil)
	req.Header.Set("Authorization", "Bearer "+userTok)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || seenPromoUser != 10 {
		t.Fatalf("GET /promotions/saved = %d user=%d body=%s", rec.Code, seenPromoUser, rec.Body.String())
	}
}

func TestProtectedRoutesFailClosedRBAC(t *testing.T) {
	repo := &fakeRepo{}
	router, jwtSvc, _ := newTestRouter(t, repo)
	adminTok := makeToken(t, jwtSvc, "admin@test.local")
	staffTok := makeToken(t, jwtSvc, "staff@test.local")

	protected := []struct {
		method, path, body, ct string
	}{
		{http.MethodPost, "/api/v1/combos/add-to-booking?bookingId=1&concessionId=1&quantity=1", "", ""},
		{http.MethodPost, "/api/v1/reviews", `{"movie_id":1,"rating":5,"comment":"ok"}`, "application/json"},
		{http.MethodPost, "/api/v1/promotions/apply?bookingId=1&code=ABC", "", ""},
		{http.MethodPost, "/api/v1/promotions/save?promoTitle=ABC", "", ""},
		{http.MethodGet, "/api/v1/promotions/saved", "", ""},
	}
	for _, ep := range protected {
		// Unauthenticated -> 401 with explicit "data":null
		req := httptest.NewRequest(ep.method, ep.path, strings.NewReader(ep.body))
		if ep.ct != "" {
			req.Header.Set("Content-Type", ep.ct)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), `"data":null`) {
			t.Fatalf("%s %s anon = %d body=%s", ep.method, ep.path, rec.Code, rec.Body.String())
		}

		// ADMIN and STAFF lacking ROLE_USER -> 403 with explicit "data":null
		for _, tok := range []string{adminTok, staffTok} {
			req := httptest.NewRequest(ep.method, ep.path, strings.NewReader(ep.body))
			req.Header.Set("Authorization", "Bearer "+tok)
			if ep.ct != "" {
				req.Header.Set("Content-Type", ep.ct)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"data":null`) {
				t.Fatalf("%s %s admin/staff = %d body=%s", ep.method, ep.path, rec.Code, rec.Body.String())
			}
		}
	}
}

func TestJSONZeroValuesFalseEmptySlicesAndExcludedMovieFields(t *testing.T) {
	repo := &fakeRepo{
		listMovieIDsByStatusFn: func(context.Context, *domain.MovieStatus, string, int, int) ([]int64, int64, error) {
			return []int64{1}, 1, nil
		},
		hydrateMoviesByIDsFn: func(context.Context, []int64, string) ([]MovieResponseDTO, error) {
			return []MovieResponseDTO{{
				ID: 1, Title: "Zero Movie", DurationMinutes: 0, AgeLimit: 0, Status: "NOW_SHOWING",
				GenreIDs: []int32{}, GenreNames: []string{}, ActorIDs: []int64{}, ActorNames: []string{},
			}}, nil
		},
		listCinemasFn: func(context.Context) ([]CinemaResponse, error) {
			return []CinemaResponse{{ID: 1, Name: "C1", Address: "A", City: "Hanoi", IsActive: boolPtr(false), RoomCount: 0}}, nil
		},
		listActiveConcessionsFn: func(context.Context) ([]ConcessionResponse, error) {
			return []ConcessionResponse{{ID: 1, Name: "Free", Price: 0, Category: "COMBO", IsActive: boolPtr(false), Stock: 0}}, nil
		},
	}
	router, _, _ := newTestRouter(t, repo)

	// Movies JSON checks: 0, false (on last when page 0 of 2), [], excluded columns absent.
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/movies", nil))
	raw := rec.Body.String()
	for _, mustContain := range []string{`"age_limit":0`, `"duration_minutes":0`, `"genre_ids":[]`, `"actor_ids":[]`, `"page_no":0`} {
		if !strings.Contains(raw, mustContain) {
			t.Fatalf("movies JSON missing %s: %s", mustContain, raw)
		}
	}
	for _, forbidden := range []string{`"original_title"`, `"slug"`, `"language"`, `"subtitle"`, `"banner_url"`, `"imdb_rating"`, `"is_3d"`} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("movies JSON leaked excluded field %s: %s", forbidden, raw)
		}
	}

	// Cinemas JSON checks: is_active=false and room_count=0 preserved.
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/cinemas", nil))
	raw = rec.Body.String()
	if !strings.Contains(raw, `"is_active":false`) || !strings.Contains(raw, `"room_count":0`) {
		t.Fatalf("cinemas JSON dropped false/0: %s", raw)
	}

	// Combos JSON checks: price=0, is_active=false, stock=0 preserved.
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/combos", nil))
	raw = rec.Body.String()
	if !strings.Contains(raw, `"price":0`) || !strings.Contains(raw, `"is_active":false`) || !strings.Contains(raw, `"stock":0`) {
		t.Fatalf("combos JSON dropped 0/false: %s", raw)
	}
}

func TestProtectedMutationsFormParamsReview201AndValidationErrors(t *testing.T) {
	fixedNow := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)
	db, mock, cleanup := newMockDB(t)
	defer cleanup()

	var capturedUserID int64
	var capturedPromo string
	repo := &fakeRepo{
		findUserSummaryFn: func(_ context.Context, userID int64) (*UserSummary, error) {
			capturedUserID = userID
			return &UserSummary{ID: userID, FullName: "Real User"}, nil
		},
		findPromotionByCodeFn: func(_ context.Context, code string) (*PromotionForApply, error) {
			return &PromotionForApply{ID: 7, Code: code}, nil
		},
		insertUserPromotionFn: func(_ context.Context, userID int64, code string, _ time.Time) error {
			capturedPromo = code
			return nil
		},
	}

	jwtSvc, err := security.NewJWTService("test-secret-key-at-least-32-bytes-long!!", time.Hour, 24*time.Hour)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	loader := &staticUserLoader{
		users: map[string]*security.AuthPrincipal{
			"user@test.local": {ID: 10, Email: "user@test.local", FullName: "Real User", Roles: []string{"ROLE_USER"}, Active: true},
		},
	}
	svc := NewService(db, repo, cache.NewManager(), WithClock(func() time.Time { return fixedNow }))
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := server.NewRouter(server.Dependencies{
		Config:     &config.Config{CORSAllowedOrigins: []string{"http://localhost:5173"}},
		JWT:        jwtSvc,
		UserLoader: loader,
		Logger:     log,
		StartedAt:  fixedNow,
		Registrars: []server.RouteRegistrar{NewHandler(svc, log)},
	})
	userTok := makeToken(t, jwtSvc, "user@test.local")

	// 1. POST /reviews returns 201, ignores spoofed user_id & is_spoiler, omits null is_spoiler.
	mock.ExpectBegin()
	mock.ExpectCommit()
	body := `{"user_id":999,"movie_id":5,"rating":5,"comment":"Tuyệt vời","is_spoiler":true}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/reviews", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+userTok)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /reviews = %d body=%s", rec.Code, rec.Body.String())
	}
	if capturedUserID != 10 {
		t.Fatalf("spoofed user_id was used: %d", capturedUserID)
	}
	if strings.Contains(rec.Body.String(), `"is_spoiler"`) {
		t.Fatalf("expected is_spoiler to be omitted when nil: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"Đánh giá thành công"`) {
		t.Fatalf("missing message: %s", rec.Body.String())
	}

	// 2. POST /reviews rejects whitespace-only comment with 400 VALIDATION_ERROR.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/reviews", bytes.NewBufferString(`{"movie_id":5,"rating":5,"comment":"   "}`))
	req.Header.Set("Authorization", "Bearer "+userTok)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"VALIDATION_ERROR"`) {
		t.Fatalf("whitespace comment = %d body=%s", rec.Code, rec.Body.String())
	}

	// 3. POST /promotions/save accepts application/x-www-form-urlencoded and omits data field.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/promotions/save", strings.NewReader("promoTitle=sale50"))
	req.Header.Set("Authorization", "Bearer "+userTok)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=utf-8")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || capturedPromo != "SALE50" {
		t.Fatalf("form POST save = %d promo=%q body=%s", rec.Code, capturedPromo, rec.Body.String())
	}
	var parsed map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, hasData := parsed["data"]; hasData {
		t.Fatalf("expected omitted data field on save success: %s", rec.Body.String())
	}

	// 4. Missing required param -> 400 MISSING_PARAMETER; invalid types/blank/quantity=0 -> 400 VALIDATION_ERROR.
	badCases := []struct {
		method, path, wantCode string
		auth                   bool
	}{
		{http.MethodGet, "/api/v1/movies/by-type", "MISSING_PARAMETER", false},
		{http.MethodGet, "/api/v1/movies/by-type?type=BOGUS", "VALIDATION_ERROR", false},
		{http.MethodGet, "/api/v1/movies/abc", "VALIDATION_ERROR", false},
		{http.MethodGet, "/api/v1/movies/news/category/INVALID", "VALIDATION_ERROR", false},
		{http.MethodGet, "/api/v1/cinemas/nearby?lat=NaN&lng=105", "VALIDATION_ERROR", false},
		{http.MethodGet, "/api/v1/showtimes/by-movie?movieId=1", "MISSING_PARAMETER", false},
		{http.MethodGet, "/api/v1/showtimes/by-movie?movieId=1&date=2026-02-30", "VALIDATION_ERROR", false},
		{http.MethodPost, "/api/v1/combos/add-to-booking?bookingId=1&concessionId=1&quantity=0", "VALIDATION_ERROR", true},
		{http.MethodPost, "/api/v1/promotions/apply?bookingId=1&code=%20%20", "VALIDATION_ERROR", true},
		{http.MethodPost, "/api/v1/promotions/apply?bookingId=1", "MISSING_PARAMETER", true},
	}
	for _, tc := range badCases {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		if tc.auth {
			req.Header.Set("Authorization", "Bearer "+userTok)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), tc.wantCode) {
			t.Fatalf("%s %s = %d want=%s body=%s", tc.method, tc.path, rec.Code, tc.wantCode, rec.Body.String())
		}
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("mock expectations: %v", err)
	}
}
