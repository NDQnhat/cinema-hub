package admincatalog

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/catalog"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"
)

func newTestService(t *testing.T, now time.Time) (*Service, sqlmock.Sqlmock, *cache.Manager, *sql.DB) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	cacheMgr := cache.NewManager(cache.WithClock(func() time.Time { return now }))
	catRepo := catalog.NewSQLRepository(db)
	catSvc := catalog.NewService(db, catRepo, cacheMgr, catalog.WithClock(func() time.Time { return now }))
	repo := NewSQLRepository(db)
	svc := NewService(db, repo, catSvc, catRepo, cacheMgr, WithClock(func() time.Time { return now }))
	return svc, mock, cacheMgr, db
}

func movieHydrateExpect(mock sqlmock.Sqlmock, id int64, title, rel, end string, directorID int64, directorName string, genreID int32, genreName string, actorID int64, actorName string, now time.Time) {
	mock.ExpectQuery(
		"SELECT m.id, m.title, m.description, m.duration_minutes, m.release_date, m.end_date, m.age_limit, m.poster_url, m.trailer_url, m.type, m.country, m.created_at, m.updated_at, m.director_id, d.full_name FROM movies m LEFT JOIN directors d ON d.id = m.director_id WHERE m.id IN (?)",
	).WithArgs(id).WillReturnRows(sqlmock.NewRows([]string{
		"id", "title", "description", "duration_minutes", "release_date", "end_date", "age_limit", "poster_url", "trailer_url", "type", "country", "created_at", "updated_at", "director_id", "full_name",
	}).AddRow(
		id, title, "Desc", 120,
		mustParseDate(rel), mustParseDate(end),
		13, "https://p", "https://t", "ACTION", "VN", now, now, directorID, directorName,
	))
	gRows := sqlmock.NewRows([]string{"movie_id", "id", "name"})
	if genreID > 0 {
		gRows.AddRow(id, genreID, genreName)
	}
	mock.ExpectQuery(
		"SELECT mgm.movie_id, g.id, g.name FROM movie_genres_mapping mgm JOIN genres g ON g.id = mgm.genre_id WHERE mgm.movie_id IN (?) ORDER BY g.id ASC",
	).WithArgs(id).WillReturnRows(gRows)
	aRows := sqlmock.NewRows([]string{"movie_id", "id", "full_name"})
	if actorID > 0 {
		aRows.AddRow(id, actorID, actorName)
	}
	mock.ExpectQuery(
		"SELECT ma.movie_id, a.id, a.full_name FROM movie_actors ma JOIN actors a ON a.id = ma.actor_id WHERE ma.movie_id IN (?) ORDER BY a.id ASC",
	).WithArgs(id).WillReturnRows(aRows)
}

func mustParseDate(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestServiceActorAndDirectorGuards(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	svc, mock, _, _ := newTestService(t, now)
	ctx := context.Background()

	// CreateActor trims full_name and blankToNulls avatar/bio.
	blank := "   "
	bio := "  Veteran actor  "
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO actors (full_name, avatar_url, bio) VALUES (?, ?, ?)").
		WithArgs("Tran Thanh", nil, "Veteran actor").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	actor, err := svc.CreateActor(ctx, PersonRequest{FullName: "  Tran Thanh  ", AvatarURL: &blank, Bio: &bio})
	if err != nil || actor.Name != "Tran Thanh" || actor.FullName != "Tran Thanh" || actor.AvatarURL != nil || actor.Bio == nil || *actor.Bio != "Veteran actor" || actor.MovieCount != 0 {
		t.Fatalf("CreateActor = %+v, err=%v", actor, err)
	}

	// DeleteActor blocked with 400 BusinessException (NOT 409) when related movies exist.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, full_name, avatar_url, bio FROM actors WHERE id = ? FOR UPDATE").
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "full_name", "avatar_url", "bio"}).AddRow(int64(1), "Tran Thanh", nil, nil))
	mock.ExpectQuery("SELECT COUNT(*) FROM movie_actors WHERE actor_id = ?").
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"cnt"}).AddRow(int64(2)))
	mock.ExpectRollback()
	err = svc.DeleteActor(ctx, 1)
	var bErr *domain.BusinessException
	if !errors.As(err, &bErr) || bErr.Message != "Cannot delete actor because related movies still exist" {
		t.Fatalf("DeleteActor err = %v, want BusinessException", err)
	}

	// CreateDirector ignores bio completely.
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO directors (full_name, avatar_url) VALUES (?, ?)").
		WithArgs("Ly Hai", nil).
		WillReturnResult(sqlmock.NewResult(2, 1))
	mock.ExpectCommit()
	dir, err := svc.CreateDirector(ctx, PersonRequest{FullName: " Ly Hai ", AvatarURL: &blank, Bio: &bio})
	if err != nil || dir.Bio != nil || dir.MovieCount != 0 {
		t.Fatalf("CreateDirector = %+v, err=%v", dir, err)
	}

	// DeleteDirector missing -> 404 ResourceNotFoundException.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, full_name, avatar_url FROM directors WHERE id = ? FOR UPDATE").
		WithArgs(int64(999)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "full_name", "avatar_url"}))
	mock.ExpectRollback()
	err = svc.DeleteDirector(ctx, 999)
	var nfErr *domain.ResourceNotFoundException
	if !errors.As(err, &nfErr) || nfErr.Message != "Director not found: 999" {
		t.Fatalf("DeleteDirector(999) err = %v", err)
	}

	// DeleteDirector blocked with 400 BusinessException.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, full_name, avatar_url FROM directors WHERE id = ? FOR UPDATE").
		WithArgs(int64(2)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "full_name", "avatar_url"}).AddRow(int64(2), "Ly Hai", nil))
	mock.ExpectQuery("SELECT COUNT(*) FROM movies WHERE director_id = ?").
		WithArgs(int64(2)).
		WillReturnRows(sqlmock.NewRows([]string{"cnt"}).AddRow(int64(1)))
	mock.ExpectRollback()
	err = svc.DeleteDirector(ctx, 2)
	if !errors.As(err, &bErr) || bErr.Message != "Cannot delete director because related movies still exist" {
		t.Fatalf("DeleteDirector(2) err = %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestServiceGenreUntrimmedUpdateSlugRegenAndTxUnlinkDelete(t *testing.T) {
	now := time.UnixMilli(1700000000500)
	svc, mock, _, _ := newTestService(t, now)
	ctx := context.Background()

	// CreateGenre preserves untrimmed name and generates slug with diacritics.
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO genres (name, slug) VALUES (?, ?)").
		WithArgs("  Hành Động  ", "hành-động-1700000000500").
		WillReturnResult(sqlmock.NewResult(3, 1))
	mock.ExpectCommit()
	g, err := svc.CreateGenre(ctx, GenreRequest{Name: "  Hành Động  "})
	if err != nil || g.Name != "  Hành Động  " || g.Slug != "hành-động-1700000000500" {
		t.Fatalf("CreateGenre = %+v, err=%v", g, err)
	}

	// UpdateGenre without slug regenerates slug matching GenreServiceImpl quirk.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, name, slug FROM genres WHERE id = ? FOR UPDATE").
		WithArgs(int32(3)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "slug"}).AddRow(int32(3), "Old", "old-slug"))
	mock.ExpectExec("UPDATE genres SET name = ?, slug = ? WHERE id = ?").
		WithArgs("Sci Fi", "sci-fi-1700000000500", int32(3)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	gUp, err := svc.UpdateGenre(ctx, 3, GenreRequest{Name: "Sci Fi"})
	if err != nil || gUp.Slug != "sci-fi-1700000000500" {
		t.Fatalf("UpdateGenre = %+v, err=%v", gUp, err)
	}

	// Duplicate 1062 propagates cleanly.
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO genres (name, slug) VALUES (?, ?)").
		WithArgs("Sci Fi", "custom").
		WillReturnError(&mysql.MySQLError{Number: 1062, Message: "Duplicate entry"})
	mock.ExpectRollback()
	slug := "custom"
	_, err = svc.CreateGenre(ctx, GenreRequest{Name: "Sci Fi", Slug: &slug})
	var myErr *mysql.MySQLError
	if !errors.As(err, &myErr) || myErr.Number != 1062 {
		t.Fatalf("CreateGenre dup err = %v, want 1062", err)
	}

	// DeleteGenre removes movie_genres_mapping BEFORE deleting genre.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, name, slug FROM genres WHERE id = ? FOR UPDATE").
		WithArgs(int32(3)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "slug"}).AddRow(int32(3), "Sci Fi", "sci-fi-1700000000500"))
	mock.ExpectExec("DELETE FROM movie_genres_mapping WHERE genre_id = ?").
		WithArgs(int32(3)).
		WillReturnResult(sqlmock.NewResult(0, 4))
	mock.ExpectExec("DELETE FROM genres WHERE id = ?").
		WithArgs(int32(3)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := svc.DeleteGenre(ctx, 3); err != nil {
		t.Fatalf("DeleteGenre: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestServiceMovieCreateUpdateDeleteAndAfterCommitCacheEviction(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	svc, mock, cacheMgr, _ := newTestService(t, now)
	ctx := context.Background()

	cacheKey := cache.MovieListKey("ALL", 0, 10, "UNSORTED")
	warm := func() {
		cacheMgr.Set(cache.CacheMovies, cacheKey, httpx.NewPageResponse([]catalog.MovieResponseDTO{{ID: 1, Title: "Cached"}}, 0, 10, 1))
	}
	isWarm := func() bool {
		_, ok := cacheMgr.Get(cache.CacheMovies, cacheKey)
		return ok
	}

	// 1. Invalid screening dates MUST rollback and NOT evict CacheMovies.
	warm()
	badRel, badEnd := "2026-12-30", "2026-12-20"
	dur, age, dirID := 120, 0, int64(5)
	mock.ExpectBegin()
	mock.ExpectRollback()
	_, err := svc.CreateMovie(ctx, MovieCreateRequest{
		Title: "Bad", Description: "D", DurationMinutes: &dur, ReleaseDate: &badRel, EndDate: &badEnd,
		AgeLimit: &age, PosterURL: "p", TrailerURL: "t", Country: "VN", DirectorID: &dirID,
		GenreIDs: []int32{1}, ActorIDs: []int64{1},
	})
	var bErr *domain.BusinessException
	if !errors.As(err, &bErr) || bErr.Message != "endDate must be on or after releaseDate" {
		t.Fatalf("bad dates err = %v", err)
	}
	if !isWarm() {
		t.Fatal("CacheMovies was evicted on failed CreateMovie")
	}

	// 2. CreateMovie ignores client status, dedupes & skips unknown genre/actor IDs, clears cache ONLY after commit.
	rel, end := "2027-01-10", "2027-02-10"
	clientStatus := domain.MovieStatusEnded
	mtype := domain.MovieTypeAction
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM directors WHERE id = ?)").
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectExec("INSERT INTO movies (title, slug, description, duration_minutes, release_date, end_date, age_limit, poster_url, trailer_url, status, type, country, director_id, is_3d, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, b'0', ?, ?)").
		WithArgs("Future Film", buildMovieSlug("Future Film", now), "Desc", 120, rel, end, 0, "https://p", "https://t", "COMING_SOON", "ACTION", "VN", int64(5), now, now).
		WillReturnResult(sqlmock.NewResult(42, 1))
	mock.ExpectQuery("SELECT id FROM genres WHERE id IN (?,?) ORDER BY id ASC").
		WithArgs(int32(1), int32(99)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int32(1)))
	mock.ExpectExec("INSERT INTO movie_genres_mapping (movie_id, genre_id) VALUES (?, ?)").
		WithArgs(int64(42), int32(1)).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT id FROM actors WHERE id IN (?,?) ORDER BY id ASC").
		WithArgs(int64(7), int64(88)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(7)))
	mock.ExpectExec("INSERT INTO movie_actors (movie_id, actor_id, character_name) VALUES (?, ?, NULL)").
		WithArgs(int64(42), int64(7)).
		WillReturnResult(sqlmock.NewResult(1, 1))
	movieHydrateExpect(mock, 42, "Future Film", rel, end, 5, "Nolan", 1, "Action", 7, "Leo", now)
	mock.ExpectCommit()

	created, err := svc.CreateMovie(ctx, MovieCreateRequest{
		Title: "Future Film", Description: "Desc", DurationMinutes: &dur, ReleaseDate: &rel, EndDate: &end,
		AgeLimit: &age, PosterURL: "https://p", TrailerURL: "https://t", Status: &clientStatus,
		Country: "VN", Type: &mtype, DirectorID: &dirID,
		GenreIDs: []int32{1, 1, 99}, ActorIDs: []int64{7, 7, 88},
	})
	if err != nil || created.ID != 42 || created.Status != "COMING_SOON" {
		t.Fatalf("CreateMovie = %+v, err=%v", created, err)
	}
	if isWarm() {
		t.Fatal("CacheMovies was NOT evicted after committed CreateMovie")
	}

	// 3. Commit failure MUST NOT evict CacheMovies.
	warm()
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, title, description, duration_minutes, release_date, end_date, age_limit, poster_url, trailer_url, type, country, director_id FROM movies WHERE id = ? FOR UPDATE").
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "description", "duration_minutes", "release_date", "end_date", "age_limit", "poster_url", "trailer_url", "type", "country", "director_id",
		}).AddRow(int64(42), "Future Film", "Desc", 120, mustParseDate(rel), mustParseDate(end), 0, "https://p", "https://t", "ACTION", "VN", int64(5)))
	mock.ExpectExec("UPDATE movies SET title = ?, description = ?, duration_minutes = ?, release_date = ?, end_date = ?, age_limit = ?, poster_url = ?, trailer_url = ?, status = ?, type = ?, country = ?, director_id = ?, updated_at = ? WHERE id = ?").
		WithArgs("Future Film", "Desc", 120, rel, end, 0, "https://p", "https://t", "COMING_SOON", "ACTION", "VN", int64(5), now, int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	emptyGenres := []int32{}
	mock.ExpectExec("DELETE FROM movie_genres_mapping WHERE movie_id = ?").
		WithArgs(int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	movieHydrateExpect(mock, 42, "Future Film", rel, end, 5, "Nolan", 0, "", 7, "Leo", now)
	mock.ExpectCommit().WillReturnError(errors.New("commit failed"))

	_, err = svc.UpdateMovie(ctx, 42, MovieUpdateRequest{GenreIDs: &emptyGenres, ActorIDs: nil})
	if err == nil {
		t.Fatal("expected commit error")
	}
	if !isWarm() {
		t.Fatal("CacheMovies was evicted even though Commit failed")
	}

	// 4. DeleteMovie blocked by active showtime MUST preserve cache.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, title, description, duration_minutes, release_date, end_date, age_limit, poster_url, trailer_url, type, country, director_id FROM movies WHERE id = ? FOR UPDATE").
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "description", "duration_minutes", "release_date", "end_date", "age_limit", "poster_url", "trailer_url", "type", "country", "director_id",
		}).AddRow(int64(42), "Future Film", "Desc", 120, mustParseDate(rel), mustParseDate(end), 0, "https://p", "https://t", "ACTION", "VN", int64(5)))
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM showtimes WHERE movie_id = ? AND status <> 'CANCELLED' AND end_time >= ?)").
		WithArgs(int64(42), now).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectRollback()
	err = svc.DeleteMovie(ctx, 42)
	if !errors.As(err, &bErr) || bErr.Message != "Cannot delete movie with active showtimes. Cancel them first." {
		t.Fatalf("DeleteMovie active err = %v", err)
	}
	if !isWarm() {
		t.Fatal("CacheMovies evicted on active showtime guard")
	}

	// 5. DeleteMovie blocked by bookings MUST preserve cache.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, title, description, duration_minutes, release_date, end_date, age_limit, poster_url, trailer_url, type, country, director_id FROM movies WHERE id = ? FOR UPDATE").
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "description", "duration_minutes", "release_date", "end_date", "age_limit", "poster_url", "trailer_url", "type", "country", "director_id",
		}).AddRow(int64(42), "Future Film", "Desc", 120, mustParseDate(rel), mustParseDate(end), 0, "https://p", "https://t", "ACTION", "VN", int64(5)))
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM showtimes WHERE movie_id = ? AND status <> 'CANCELLED' AND end_time >= ?)").
		WithArgs(int64(42), now).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectQuery("SELECT id FROM showtimes WHERE movie_id = ? ORDER BY id ASC FOR UPDATE").
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(10)).AddRow(int64(20)))
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM bookings WHERE showtime_id IN (?,?))").
		WithArgs(int64(10), int64(20)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectRollback()
	err = svc.DeleteMovie(ctx, 42)
	if !errors.As(err, &bErr) || bErr.Message != "Cannot delete movie with showtimes that already have bookings." {
		t.Fatalf("DeleteMovie booked err = %v", err)
	}
	if !isWarm() {
		t.Fatal("CacheMovies evicted on booked showtime guard")
	}

	// 6. DeleteMovie clean cascade clears cache on commit.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, title, description, duration_minutes, release_date, end_date, age_limit, poster_url, trailer_url, type, country, director_id FROM movies WHERE id = ? FOR UPDATE").
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "description", "duration_minutes", "release_date", "end_date", "age_limit", "poster_url", "trailer_url", "type", "country", "director_id",
		}).AddRow(int64(42), "Future Film", "Desc", 120, mustParseDate(rel), mustParseDate(end), 0, "https://p", "https://t", "ACTION", "VN", int64(5)))
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM showtimes WHERE movie_id = ? AND status <> 'CANCELLED' AND end_time >= ?)").
		WithArgs(int64(42), now).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectQuery("SELECT id FROM showtimes WHERE movie_id = ? ORDER BY id ASC FOR UPDATE").
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(10)).AddRow(int64(20)))
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM bookings WHERE showtime_id IN (?,?))").
		WithArgs(int64(10), int64(20)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectExec("DELETE sh FROM seat_holds sh JOIN showtime_seats ss ON ss.id = sh.showtime_seat_id WHERE ss.showtime_id IN (?,?)").
		WithArgs(int64(10), int64(20)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("DELETE FROM showtime_seats WHERE showtime_id IN (?,?)").
		WithArgs(int64(10), int64(20)).
		WillReturnResult(sqlmock.NewResult(0, 8))
	mock.ExpectExec("DELETE FROM showtimes WHERE movie_id = ?").
		WithArgs(int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec("DELETE FROM reviews WHERE movie_id = ?").
		WithArgs(int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("DELETE FROM movie_genres_mapping WHERE movie_id = ?").
		WithArgs(int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM movie_actors WHERE movie_id = ?").
		WithArgs(int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("DELETE FROM movies WHERE id = ?").
		WithArgs(int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	if err := svc.DeleteMovie(ctx, 42); err != nil {
		t.Fatalf("DeleteMovie cascade err = %v", err)
	}
	if isWarm() {
		t.Fatal("CacheMovies was NOT evicted after committed DeleteMovie")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestServiceNewsSlugDisambiguationAndFestivalEnforcement(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	svc, mock, _, _ := newTestService(t, now)
	ctx := context.Background()

	// CreateNews disambiguates Vietnamese duplicate slug to -2, overrides client author_id, defaults published=true/views=0.
	title := "  Liên Hoan Phim Mùa Hè 2026 — Đặc Biệt!  "
	content := "Details"
	spoofedAuthor := int64(999)
	adminID := int64(10)
	catNews := domain.NewsCategoryNews

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM news_posts WHERE slug = ?)").
		WithArgs("lien-hoan-phim-mua-he-2026-dac-biet").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM news_posts WHERE slug = ?)").
		WithArgs("lien-hoan-phim-mua-he-2026-dac-biet-2").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)").
		WithArgs(adminID).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectExec("INSERT INTO news_posts (title, slug, thumbnail_url, summary, content, category, author_id, view_count, is_published, event_date, location, images, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, ?, ?, ?, ?, ?)").
		WithArgs("Liên Hoan Phim Mùa Hè 2026 — Đặc Biệt!", "lien-hoan-phim-mua-he-2026-dac-biet-2", nil, nil, "Details", "NEWS", adminID, 0, 1, nil, nil, nil, now, now).
		WillReturnResult(sqlmock.NewResult(12, 1))
	mock.ExpectCommit()

	post, err := svc.CreateNews(ctx, &adminID, NewsPostRequest{
		Title:    &title,
		Content:  &content,
		Category: &catNews,
		AuthorID: &spoofedAuthor,
	})
	if err != nil {
		t.Fatalf("CreateNews: %v", err)
	}
	if post.Slug != "lien-hoan-phim-mua-he-2026-dac-biet-2" || *post.AuthorID != adminID || *post.IsPublished != true || *post.ViewCount != 0 {
		t.Fatalf("CreateNews = %+v", post)
	}

	// UpdateNews without slug preserves existing slug and created_at, keeps explicit false/0.
	pubFalse := false
	vcZero := 0
	newTitle := "New Title"
	origCreated := now.Add(-24 * time.Hour)
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT " + newsColumns + " FROM news_posts WHERE id = ? FOR UPDATE").
		WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "slug", "thumbnail_url", "summary", "content", "category", "author_id", "view_count", "is_published", "event_date", "location", "images", "created_at", "updated_at",
		}).AddRow(int64(12), "Old Title", "kept-slug", nil, nil, "Old Body", "EVENT", int64(5), int64(9), int64(1), nil, nil, nil, origCreated, origCreated))
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)").
		WithArgs(adminID).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectExec("UPDATE news_posts SET title = ?, slug = ?, thumbnail_url = ?, summary = ?, content = ?, category = ?, author_id = ?, view_count = ?, is_published = CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, event_date = ?, location = ?, images = ?, updated_at = ? WHERE id = ?").
		WithArgs("New Title", "kept-slug", nil, nil, "Old Body", "EVENT", adminID, 0, 0, nil, nil, nil, now, int64(12)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	// UpdateFestival forces EVENT on existing EVENT row (and rejects non-EVENT posts).
	festUp, err := svc.UpdateFestival(ctx, 12, &adminID, NewsPostRequest{
		Title:       &newTitle,
		Category:    &catNews,
		AuthorID:    &spoofedAuthor,
		ViewCount:   &vcZero,
		IsPublished: &pubFalse,
	})
	if err != nil {
		t.Fatalf("UpdateFestival: %v", err)
	}
	if festUp.Slug != "kept-slug" || *festUp.Category != "EVENT" || *festUp.AuthorID != adminID || *festUp.IsPublished != false || *festUp.ViewCount != 0 || *festUp.CreatedAt != httpx.FormatTimestamp(origCreated) {
		t.Fatalf("UpdateFestival = %+v", festUp)
	}

	// ADM-9: UpdateFestival MUST reject modifying a non-EVENT news post.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT " + newsColumns + " FROM news_posts WHERE id = ? FOR UPDATE").
		WithArgs(int64(13)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "slug", "thumbnail_url", "summary", "content", "category", "author_id", "view_count", "is_published", "event_date", "location", "images", "created_at", "updated_at",
		}).AddRow(int64(13), "News Post", "news-post", nil, nil, "Old Body", "NEWS", int64(5), int64(1), int64(1), nil, nil, nil, origCreated, origCreated))
	mock.ExpectRollback()
	if _, err := svc.UpdateFestival(ctx, 13, &adminID, NewsPostRequest{Title: &newTitle}); err == nil {
		t.Fatal("expected UpdateFestival to reject non-EVENT post")
	}

	// Author missing -> 404.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM news_posts WHERE slug = ?)").
		WithArgs("new-title").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)").
		WithArgs(int64(777)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectRollback()
	missingAuthor := int64(777)
	_, err = svc.CreateFestival(ctx, &missingAuthor, NewsPostRequest{Title: &newTitle, Content: &content})
	var nfErr *domain.ResourceNotFoundException
	if !errors.As(err, &nfErr) || nfErr.Message != "Author not found: 777" {
		t.Fatalf("CreateFestival missing author err = %v", err)
	}

	// DeleteNews (used by DeleteFestival) does NOT check category == EVENT.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT " + newsColumns + " FROM news_posts WHERE id = ? FOR UPDATE").
		WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "slug", "thumbnail_url", "summary", "content", "category", "author_id", "view_count", "is_published", "event_date", "location", "images", "created_at", "updated_at",
		}).AddRow(int64(12), "Old Title", "kept-slug", nil, nil, "Old Body", "NEWS", int64(5), int64(9), int64(1), nil, nil, nil, origCreated, origCreated))
	mock.ExpectExec("DELETE FROM news_posts WHERE id = ?").
		WithArgs(int64(12)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := svc.DeleteNews(ctx, 12); err != nil {
		t.Fatalf("DeleteNews: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestCacheMoviesConcurrentReadAndClearRace(t *testing.T) {
	mgr := cache.NewManager()
	key := cache.MovieListKey("ALL", 0, 10, "UNSORTED")
	var hits atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				mgr.Set(cache.CacheMovies, key, httpx.NewPageResponse([]catalog.MovieResponseDTO{{ID: int64(id)}}, 0, 10, 1))
				if v, ok := mgr.Get(cache.CacheMovies, key); ok {
					page, valid := v.(httpx.PageResponse[catalog.MovieResponseDTO])
					if !valid || len(page.Content) != 1 || page.TotalElements != 1 {
						t.Errorf("unexpected cached movie page: valid=%v page=%+v", valid, page)
					}
					hits.Add(1)
				}
			}
		}(i)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				mgr.Clear(cache.CacheMovies)
			}
		}()
	}
	wg.Wait()
	if hits.Load() == 0 {
		t.Log("all reads raced with Clear; verifying final post-clear Set/Get")
	}
	mgr.Set(cache.CacheMovies, key, httpx.NewPageResponse([]catalog.MovieResponseDTO{{ID: 99}}, 0, 10, 1))
	v, ok := mgr.Get(cache.CacheMovies, key)
	if !ok {
		t.Fatal("expected final cached entry to be present")
	}
	page, valid := v.(httpx.PageResponse[catalog.MovieResponseDTO])
	if !valid || len(page.Content) != 1 || page.Content[0].ID != 99 {
		t.Fatalf("unexpected final cached movie page: valid=%v page=%+v", valid, page)
	}
}
