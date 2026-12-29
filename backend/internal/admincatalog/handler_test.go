package admincatalog

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/catalog"
	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/security"
	"cinema-hub-backend-go/internal/server"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-chi/chi/v5"
	"github.com/go-sql-driver/mysql"
)

type staticUserLoader struct {
	users map[string]*security.AuthPrincipal
}

func (l staticUserLoader) LoadByEmail(_ context.Context, email string) (*security.AuthPrincipal, error) {
	return l.users[email], nil
}

func newTestRouter(t *testing.T) (http.Handler, sqlmock.Sqlmock, *security.JWTService, *cache.Manager, time.Time) {
	t.Helper()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	jwtSvc, err := security.NewJWTService("wave3a-super-secret-signing-key-32bytes!", time.Hour, 24*time.Hour)
	if err != nil {
		t.Fatalf("jwt: %v", err)
	}
	loader := staticUserLoader{
		users: map[string]*security.AuthPrincipal{
			"admin@cinema.vn":    {ID: 1, Email: "admin@cinema.vn", Roles: []string{"ROLE_ADMIN"}, Active: true},
			"disabled@cinema.vn": {ID: 2, Email: "disabled@cinema.vn", Roles: []string{"ROLE_ADMIN"}, Active: false},
			"staff@cinema.vn":    {ID: 3, Email: "staff@cinema.vn", Roles: []string{"ROLE_STAFF"}, Active: true},
			"user@cinema.vn":     {ID: 4, Email: "user@cinema.vn", Roles: []string{"ROLE_USER"}, Active: true},
		},
	}

	cacheMgr := cache.NewManager(cache.WithClock(func() time.Time { return now }))
	catRepo := catalog.NewSQLRepository(db)
	catSvc := catalog.NewService(db, catRepo, cacheMgr, catalog.WithClock(func() time.Time { return now }))
	repo := NewSQLRepository(db)
	svc := NewService(db, repo, catSvc, catRepo, cacheMgr, WithClock(func() time.Time { return now }))
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := NewHandler(svc, silent)

	router := server.NewRouter(server.Dependencies{
		Config:     &config.Config{CORSAllowedOrigins: []string{"http://localhost:5173"}},
		DB:         db,
		Cache:      cacheMgr,
		JWT:        jwtSvc,
		UserLoader: loader,
		Logger:     silent,
		StartedAt:  now,
		Registrars: []server.RouteRegistrar{h},
	})
	return router, mock, jwtSvc, cacheMgr, now
}

func TestHandlerRegistersExactly32AdminRoutes(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := NewHandler(nil, silent)
	r := chi.NewRouter()
	h.RegisterRoutes(r)

	var routes []string
	err := chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		routes = append(routes, method+" "+route)
		return nil
	})
	if err != nil {
		t.Fatalf("chi.Walk: %v", err)
	}
	if len(routes) != 32 {
		t.Fatalf("registered %d routes, want 32: %v", len(routes), routes)
	}

	// Ensure GET /admin/festivals/{id} is NOT registered (chi returns 405 because PUT/DELETE exist).
	for _, rt := range routes {
		if rt == "GET /admin/festivals/{id}" {
			t.Fatal("GET /admin/festivals/{id} must not be registered")
		}
	}
}

func TestHandlerRBACMatrixAll32Routes(t *testing.T) {
	router, _, jwtSvc, _, _ := newTestRouter(t)

	tok := func(email string) string {
		s, err := jwtSvc.GenerateAccessToken(email)
		if err != nil {
			t.Fatalf("token %s: %v", email, err)
		}
		return s
	}
	disabledTok := tok("disabled@cinema.vn")
	staffTok := tok("staff@cinema.vn")
	userTok := tok("user@cinema.vn")

	routes := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/admin/actors"},
		{http.MethodGet, "/api/v1/admin/actors/1"},
		{http.MethodPost, "/api/v1/admin/actors"},
		{http.MethodPut, "/api/v1/admin/actors/1"},
		{http.MethodDelete, "/api/v1/admin/actors/1"},
		{http.MethodGet, "/api/v1/admin/directors"},
		{http.MethodGet, "/api/v1/admin/directors/1"},
		{http.MethodPost, "/api/v1/admin/directors"},
		{http.MethodPut, "/api/v1/admin/directors/1"},
		{http.MethodDelete, "/api/v1/admin/directors/1"},
		{http.MethodGet, "/api/v1/admin/genres"},
		{http.MethodGet, "/api/v1/admin/genres/1"},
		{http.MethodPost, "/api/v1/admin/genres"},
		{http.MethodPut, "/api/v1/admin/genres/1"},
		{http.MethodDelete, "/api/v1/admin/genres/1"},
		{http.MethodGet, "/api/v1/admin/movies"},
		{http.MethodGet, "/api/v1/admin/movies/now-playing"},
		{http.MethodGet, "/api/v1/admin/movies/upcoming"},
		{http.MethodGet, "/api/v1/admin/movies/search"},
		{http.MethodGet, "/api/v1/admin/movies/1"},
		{http.MethodPost, "/api/v1/admin/movies"},
		{http.MethodPut, "/api/v1/admin/movies/1"},
		{http.MethodDelete, "/api/v1/admin/movies/1"},
		{http.MethodGet, "/api/v1/admin/news"},
		{http.MethodGet, "/api/v1/admin/news/1"},
		{http.MethodPost, "/api/v1/admin/news"},
		{http.MethodPut, "/api/v1/admin/news/1"},
		{http.MethodDelete, "/api/v1/admin/news/1"},
		{http.MethodGet, "/api/v1/admin/festivals"},
		{http.MethodPost, "/api/v1/admin/festivals"},
		{http.MethodPut, "/api/v1/admin/festivals/1"},
		{http.MethodDelete, "/api/v1/admin/festivals/1"},
	}

	checks := []struct {
		name       string
		authHeader string
		wantStatus int
	}{
		{"anon", "", http.StatusUnauthorized},
		{"invalid_jwt", "Bearer not-a-valid-jwt", http.StatusUnauthorized},
		{"disabled_admin", "Bearer " + disabledTok, http.StatusUnauthorized},
		{"role_user", "Bearer " + userTok, http.StatusForbidden},
		{"role_staff", "Bearer " + staffTok, http.StatusForbidden},
	}

	for _, rt := range routes {
		for _, ck := range checks {
			req := httptest.NewRequest(rt.method, rt.path, bytes.NewBufferString(`{}`))
			req.Header.Set("Content-Type", "application/json")
			if ck.authHeader != "" {
				req.Header.Set("Authorization", ck.authHeader)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != ck.wantStatus {
				t.Fatalf("%s %s [%s] = %d, want %d; body=%s", rt.method, rt.path, ck.name, rec.Code, ck.wantStatus, rec.Body.String())
			}
		}
	}
}

func TestHandlerFestivalsGetByIDReturns405AndStaticMovieRoutesResolve(t *testing.T) {
	router, mock, jwtSvc, _, _ := newTestRouter(t)
	adminTok, _ := jwtSvc.GenerateAccessToken("admin@cinema.vn")

	// GET /admin/festivals/1 -> 405 METHOD_NOT_ALLOWED
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/festivals/1", nil)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /admin/festivals/1 = %d, want 405; body=%s", rec.Code, rec.Body.String())
	}

	// /movies/now-playing resolves to static handler (not {id}) with clamping page=-2, size=500 -> page_no=0, page_size=100.
	mock.ExpectQuery("SELECT COUNT(*) FROM movies m WHERE (m.release_date IS NULL OR m.release_date <= ?) AND (m.end_date IS NULL OR m.end_date >= ?)").
		WithArgs("2026-12-26", "2026-12-26").
		WillReturnRows(sqlmock.NewRows([]string{"cnt"}).AddRow(int64(0)))
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/movies/now-playing?page=-2&size=500", nil)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("now-playing = %d; body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Header().Get("Cache-Control"), "no-store") {
		t.Fatalf("missing no-store Cache-Control: %q", rec.Header().Get("Cache-Control"))
	}
	var env map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &env)
	data := env["data"].(map[string]any)
	if data["page_no"] != float64(0) || data["page_size"] != float64(100) || data["total_elements"] != float64(0) || data["last"] != true {
		t.Fatalf("unexpected page response: %+v", data)
	}

	// /movies/upcoming resolves cleanly.
	mock.ExpectQuery("SELECT COUNT(*) FROM movies m WHERE m.release_date > ?").
		WithArgs("2026-12-26").
		WillReturnRows(sqlmock.NewRows([]string{"cnt"}).AddRow(int64(0)))
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/movies/upcoming", nil)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("upcoming = %d; body=%s", rec.Code, rec.Body.String())
	}

	// /movies?status=STOPPED maps to ENDED; invalid status returns 400.
	mock.ExpectQuery("SELECT COUNT(*) FROM movies m WHERE m.end_date < ?").
		WithArgs("2026-12-26").
		WillReturnRows(sqlmock.NewRows([]string{"cnt"}).AddRow(int64(0)))
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/movies?status=STOPPED", nil)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=STOPPED = %d; body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/movies?status=BOGUS", nil)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Invalid movie status: BOGUS") {
		t.Fatalf("status=BOGUS = %d; body=%s", rec.Code, rec.Body.String())
	}

	// /movies/search accepts camelCase genreId query parameter.
	mock.ExpectQuery("SELECT COUNT(DISTINCT m.id) FROM movies m INNER JOIN movie_genres_mapping mgm ON mgm.movie_id = m.id WHERE mgm.genre_id = ?").
		WithArgs(int32(3)).
		WillReturnRows(sqlmock.NewRows([]string{"cnt"}).AddRow(int64(0)))
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/movies/search?genreId=3", nil)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("search?genreId=3 = %d; body=%s", rec.Code, rec.Body.String())
	}

	// /movies/{id} returns 404 with exact Java message when missing.
	mock.ExpectQuery(
		"SELECT m.id, m.title, m.description, m.duration_minutes, m.release_date, m.end_date, m.age_limit, m.poster_url, m.trailer_url, m.type, m.country, m.created_at, m.updated_at, m.director_id, d.full_name FROM movies m LEFT JOIN directors d ON d.id = m.director_id WHERE m.id IN (?)",
	).WithArgs(int64(999)).WillReturnRows(sqlmock.NewRows([]string{
		"id", "title", "description", "duration_minutes", "release_date", "end_date", "age_limit", "poster_url", "trailer_url", "type", "country", "created_at", "updated_at", "director_id", "full_name",
	}))
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/movies/999", nil)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "Movie not found with id: 999") {
		t.Fatalf("GET /movies/999 = %d; body=%s", rec.Code, rec.Body.String())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestHandlerValidationAliasesJSONContractsAnd1048(t *testing.T) {
	router, mock, jwtSvc, _, now := newTestRouter(t)
	adminTok, _ := jwtSvc.GenerateAccessToken("admin@cinema.vn")

	// 1. Director response omits bio and preserves movie_count: 0.
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO directors (full_name, avatar_url) VALUES (?, ?)").
		WithArgs("Nolan", nil).
		WillReturnResult(sqlmock.NewResult(5, 1))
	mock.ExpectCommit()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/directors", bytes.NewBufferString(`{"full_name":"Nolan","bio":"Should be ignored"}`))
	req.Header.Set("Authorization", "Bearer "+adminTok)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("CreateDirector = %d; body=%s", rec.Code, rec.Body.String())
	}
	var dirEnv map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &dirEnv)
	dirData := dirEnv["data"].(map[string]any)
	if _, hasBio := dirData["bio"]; hasBio {
		t.Fatalf("director response must omit bio: %+v", dirData)
	}
	if dirData["movie_count"] != float64(0) || dirData["name"] != "Nolan" || dirData["full_name"] != "Nolan" {
		t.Fatalf("unexpected director payload: %+v", dirData)
	}

	// 2. PersonRequest avatar_url 500 runes allowed vs 501 rejected.
	long500 := strings.Repeat("a", 500)
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO actors (full_name, avatar_url, bio) VALUES (?, ?, ?)").
		WithArgs("A", long500, nil).
		WillReturnResult(sqlmock.NewResult(8, 1))
	mock.ExpectCommit()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/actors", bytes.NewBufferString(`{"full_name":"A","avatar_url":"`+long500+`"}`))
	req.Header.Set("Authorization", "Bearer "+adminTok)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("500 avatar_url = %d; body=%s", rec.Code, rec.Body.String())
	}

	long501 := strings.Repeat("a", 501)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/actors", bytes.NewBufferString(`{"full_name":"A","avatar_url":"`+long501+`"}`))
	req.Header.Set("Authorization", "Bearer "+adminTok)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "avatarUrl must not exceed 500 characters") {
		t.Fatalf("501 avatar_url = %d; body=%s", rec.Code, rec.Body.String())
	}

	// 3. DELETE omits data field completely.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, name, slug FROM genres WHERE id = ? FOR UPDATE").
		WithArgs(int32(1)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "slug"}).AddRow(int32(1), "Action", "action"))
	mock.ExpectExec("DELETE FROM movie_genres_mapping WHERE genre_id = ?").
		WithArgs(int32(1)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("DELETE FROM genres WHERE id = ?").
		WithArgs(int32(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/admin/genres/1", nil)
	req.Header.Set("Authorization", "Bearer "+adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("DeleteGenre = %d; body=%s", rec.Code, rec.Body.String())
	}
	var delEnv map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &delEnv)
	if _, hasData := delEnv["data"]; hasData {
		t.Fatalf("DELETE response must omit data: %s", rec.Body.String())
	}

	// 4. MovieCreateRequest accepts camelCase @JsonAlias fields, allows ageLimit=0, rejects [null] & bad date/enum.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM directors WHERE id = ?)").
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectExec("INSERT INTO movies (title, slug, description, duration_minutes, release_date, end_date, age_limit, poster_url, trailer_url, status, type, country, director_id, is_3d, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, b'0', ?, ?)").
		WithArgs("Alias Film", buildMovieSlug("Alias Film", now), "Desc", 100, "2026-12-01", "2027-01-01", 0, "https://p", "https://t", "NOW_SHOWING", "DRAMA", "VN", int64(5), now, now).
		WillReturnResult(sqlmock.NewResult(9, 1))
	mock.ExpectQuery("SELECT id FROM genres WHERE id IN (?) ORDER BY id ASC").
		WithArgs(int32(2)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int32(2)))
	mock.ExpectExec("INSERT INTO movie_genres_mapping (movie_id, genre_id) VALUES (?, ?)").
		WithArgs(int64(9), int32(2)).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT id FROM actors WHERE id IN (?) ORDER BY id ASC").
		WithArgs(int64(4)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(4)))
	mock.ExpectExec("INSERT INTO movie_actors (movie_id, actor_id, character_name) VALUES (?, ?, NULL)").
		WithArgs(int64(9), int64(4)).
		WillReturnResult(sqlmock.NewResult(1, 1))
	movieHydrateExpect(mock, 9, "Alias Film", "2026-12-01", "2027-01-01", 5, "Nolan", 2, "Drama", 4, "Actor", now)
	mock.ExpectCommit()

	camelBody := `{"title":"Alias Film","description":"Desc","durationMinutes":100,"releaseDate":"2026-12-01","endDate":"2027-01-01","ageLimit":0,"posterUrl":"https://p","trailerUrl":"https://t","country":"VN","type":"DRAMA","directorId":5,"genreIds":[2],"actorIds":[4]}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/movies", bytes.NewBufferString(camelBody))
	req.Header.Set("Authorization", "Bearer "+adminTok)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("CreateMovie camelCase = %d; body=%s", rec.Code, rec.Body.String())
	}

	// Bad JSON cases: [null] element, invalid date, invalid enum, top-level null, duration_minutes=0.
	badMovieBodies := []struct {
		name     string
		body     string
		wantCode string
	}{
		{"null_genre_element", `{"title":"T","description":"D","duration_minutes":100,"release_date":"2026-12-01","end_date":"2026-12-10","age_limit":0,"poster_url":"p","trailer_url":"t","country":"VN","director_id":1,"genre_ids":[null],"actor_ids":[1]}`, "INVALID_REQUEST_BODY"},
		{"bad_date", `{"title":"T","release_date":"2026/12/01"}`, "INVALID_REQUEST_BODY"},
		{"bad_enum", `{"title":"T","status":"NOT_REAL"}`, "INVALID_REQUEST_BODY"},
		{"top_level_null", `null`, "INVALID_REQUEST_BODY"},
		{"zero_duration", `{"title":"T","description":"D","duration_minutes":0,"release_date":"2026-12-01","end_date":"2026-12-10","age_limit":0,"poster_url":"p","trailer_url":"t","country":"VN","director_id":1,"genre_ids":[1],"actor_ids":[1]}`, "VALIDATION_ERROR"},
	}
	for _, tc := range badMovieBodies {
		req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/movies", bytes.NewBufferString(tc.body))
		req.Header.Set("Authorization", "Bearer "+adminTok)
		req.Header.Set("Content-Type", "application/json")
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), tc.wantCode) {
			t.Fatalf("%s = %d, want 400 %s; body=%s", tc.name, rec.Code, tc.wantCode, rec.Body.String())
		}
	}

	// UpdateMovie: snake_case takes precedence over camelCase; genre_ids=null preserves, actor_ids=[] clears.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, title, description, duration_minutes, release_date, end_date, age_limit, poster_url, trailer_url, type, country, director_id FROM movies WHERE id = ? FOR UPDATE").
		WithArgs(int64(9)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "description", "duration_minutes", "release_date", "end_date", "age_limit", "poster_url", "trailer_url", "type", "country", "director_id",
		}).AddRow(int64(9), "Alias Film", "Desc", 100, mustParseDate("2026-12-01"), mustParseDate("2027-01-01"), 0, "https://p", "https://t", "DRAMA", "VN", int64(5)))
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM showtimes WHERE movie_id = ? AND status <> 'CANCELLED' AND start_time >= ?)").
		WithArgs(int64(9), now).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectExec("UPDATE movies SET title = ?, description = ?, duration_minutes = ?, release_date = ?, end_date = ?, age_limit = ?, poster_url = ?, trailer_url = ?, status = ?, type = ?, country = ?, director_id = ?, updated_at = ? WHERE id = ?").
		WithArgs("Alias Film", "Desc", 111, "2026-12-01", "2027-01-01", 0, "https://p", "https://t", "NOW_SHOWING", "DRAMA", "VN", int64(5), now, int64(9)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM movie_actors WHERE movie_id = ?").
		WithArgs(int64(9)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	movieHydrateExpect(mock, 9, "Alias Film", "2026-12-01", "2027-01-01", 5, "Nolan", 2, "Drama", 0, "", now)
	mock.ExpectCommit()

	updateBody := `{"duration_minutes":111,"durationMinutes":999,"genre_ids":null,"actor_ids":[]}`
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/movies/9", bytes.NewBufferString(updateBody))
	req.Header.Set("Authorization", "Bearer "+adminTok)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("UpdateMovie = %d; body=%s", rec.Code, rec.Body.String())
	}

	// NewsPostRequest invalid category enum -> 400 INVALID_REQUEST_BODY.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/news", bytes.NewBufferString(`{"title":"T","content":"Body","category":"BOGUS"}`))
	req.Header.Set("Authorization", "Bearer "+adminTok)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "INVALID_REQUEST_BODY") {
		t.Fatalf("invalid news category = %d; body=%s", rec.Code, rec.Body.String())
	}

	// 5. News spoofing blocked & explicit false/0 preserved; missing title -> DB 1048 -> HTTP 400.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM news_posts WHERE slug = ?)").
		WithArgs("news-title").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)").
		WithArgs(int64(1)). // MUST be principal ID 1, NOT spoofed 999
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectExec("INSERT INTO news_posts (title, slug, thumbnail_url, summary, content, category, author_id, view_count, is_published, event_date, location, images, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, ?, ?, ?, ?, ?)").
		WithArgs("News Title", "news-title", nil, nil, "Body", "EVENT", int64(1), 0, 0, nil, nil, nil, now, now).
		WillReturnResult(sqlmock.NewResult(77, 1))
	mock.ExpectCommit()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/festivals", bytes.NewBufferString(`{"title":"News Title","content":"Body","category":"NEWS","author_id":999,"view_count":0,"is_published":false}`))
	req.Header.Set("Authorization", "Bearer "+adminTok)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("CreateFestival = %d; body=%s", rec.Code, rec.Body.String())
	}
	var festEnv map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &festEnv)
	festData := festEnv["data"].(map[string]any)
	if festData["category"] != "EVENT" || festData["author_id"] != float64(1) || festData["is_published"] != false || festData["view_count"] != float64(0) {
		t.Fatalf("unexpected festival payload: %+v", festData)
	}

	// DB 1048 (missing title on news_posts) maps to HTTP 400 (never 500).
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)").
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectExec("INSERT INTO news_posts (title, slug, thumbnail_url, summary, content, category, author_id, view_count, is_published, event_date, location, images, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, ?, ?, ?, ?, ?)").
		WithArgs(nil, nil, nil, nil, "Body", nil, int64(1), 0, 1, nil, nil, nil, now, now).
		WillReturnError(&mysql.MySQLError{Number: 1048, Message: "Column 'title' cannot be null"})
	mock.ExpectRollback()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/news", bytes.NewBufferString(`{"content":"Body"}`))
	req.Header.Set("Authorization", "Bearer "+adminTok)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Invalid or missing required field value.") {
		t.Fatalf("mysql 1048 = %d; body=%s", rec.Code, rec.Body.String())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
