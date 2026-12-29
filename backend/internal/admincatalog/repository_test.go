package admincatalog

import (
	"context"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestSQLRepositoryActorQueries(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	repo := NewSQLRepository(db)
	ctx := context.Background()

	mock.ExpectQuery("SELECT id, full_name, avatar_url, bio FROM actors ORDER BY id ASC").
		WillReturnRows(sqlmock.NewRows([]string{"id", "full_name", "avatar_url", "bio"}).
			AddRow(int64(1), "Tran Thanh", "https://a.jpg", "Bio 1").
			AddRow(int64(2), "Phuong Anh Dao", nil, nil))
	actors, err := repo.ListActors(ctx)
	if err != nil || len(actors) != 2 || actors[0].Bio == nil || actors[1].AvatarURL != nil {
		t.Fatalf("ListActors = %+v, err=%v", actors, err)
	}

	mock.ExpectQuery("SELECT actor_id, COUNT(*) FROM movie_actors GROUP BY actor_id").
		WillReturnRows(sqlmock.NewRows([]string{"actor_id", "cnt"}).AddRow(int64(1), int64(3)))
	counts, err := repo.CountMoviesByActor(ctx)
	if err != nil || counts[1] != 3 {
		t.Fatalf("CountMoviesByActor = %+v, err=%v", counts, err)
	}

	mock.ExpectQuery("SELECT COUNT(*) FROM movie_actors WHERE actor_id = ?").
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"cnt"}).AddRow(int64(3)))
	if cnt, err := repo.CountActorMovies(ctx, 1); err != nil || cnt != 3 {
		t.Fatalf("CountActorMovies = %d, err=%v", cnt, err)
	}

	mock.ExpectQuery("SELECT id, full_name, avatar_url, bio FROM actors WHERE id = ? FOR UPDATE").
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "full_name", "avatar_url", "bio"}).
			AddRow(int64(1), "Tran Thanh", nil, nil))
	if a, err := repo.GetActorByIDForUpdate(ctx, 1); err != nil || a == nil || a.ID != 1 {
		t.Fatalf("GetActorByIDForUpdate = %+v, err=%v", a, err)
	}

	mock.ExpectExec("INSERT INTO actors (full_name, avatar_url, bio) VALUES (?, ?, ?)").
		WithArgs("New Actor", nil, "Actor bio").
		WillReturnResult(sqlmock.NewResult(9, 1))
	bio := "Actor bio"
	if id, err := repo.CreateActor(ctx, "New Actor", nil, &bio); err != nil || id != 9 {
		t.Fatalf("CreateActor = %d, err=%v", id, err)
	}

	mock.ExpectExec("UPDATE actors SET full_name = ?, avatar_url = ?, bio = ? WHERE id = ?").
		WithArgs("Updated Actor", "https://u.jpg", nil, int64(9)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	avatar := "https://u.jpg"
	if err := repo.UpdateActor(ctx, 9, "Updated Actor", &avatar, nil); err != nil {
		t.Fatalf("UpdateActor: %v", err)
	}

	mock.ExpectExec("DELETE FROM actors WHERE id = ?").
		WithArgs(int64(9)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.DeleteActor(ctx, 9); err != nil {
		t.Fatalf("DeleteActor: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestSQLRepositoryDirectorAndGenreQueries(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	repo := NewSQLRepository(db)
	ctx := context.Background()

	mock.ExpectQuery("SELECT director_id, COUNT(*) FROM movies WHERE director_id IS NOT NULL GROUP BY director_id").
		WillReturnRows(sqlmock.NewRows([]string{"director_id", "cnt"}).AddRow(int64(4), int64(2)))
	counts, err := repo.CountMoviesByDirector(ctx)
	if err != nil || counts[4] != 2 {
		t.Fatalf("CountMoviesByDirector = %+v, err=%v", counts, err)
	}

	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM directors WHERE id = ?)").
		WithArgs(int64(4)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	if ok, err := repo.DirectorExists(ctx, 4); err != nil || !ok {
		t.Fatalf("DirectorExists = %v, err=%v", ok, err)
	}

	mock.ExpectQuery("SELECT id, name, slug FROM genres WHERE id = ? FOR UPDATE").
		WithArgs(int32(3)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "slug"}).AddRow(int32(3), "Drama", "drama-1"))
	g, err := repo.GetGenreByIDForUpdate(ctx, 3)
	if err != nil || g == nil || g.Name != "Drama" {
		t.Fatalf("GetGenreByIDForUpdate = %+v, err=%v", g, err)
	}

	mock.ExpectExec("DELETE FROM movie_genres_mapping WHERE genre_id = ?").
		WithArgs(int32(3)).
		WillReturnResult(sqlmock.NewResult(0, 2))
	if err := repo.DeleteGenreMovieMappings(ctx, 3); err != nil {
		t.Fatalf("DeleteGenreMovieMappings: %v", err)
	}

	mock.ExpectExec("DELETE FROM genres WHERE id = ?").
		WithArgs(int32(3)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.DeleteGenre(ctx, 3); err != nil {
		t.Fatalf("DeleteGenre: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestSQLRepositoryMovieLockingAndCascadeSQL(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	repo := NewSQLRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)

	// Empty filter slices MUST NOT hit SQL.
	if res, err := repo.FilterExistingGenreIDs(ctx, nil); err != nil || len(res) != 0 {
		t.Fatalf("FilterExistingGenreIDs(nil) = %v, %v", res, err)
	}
	if res, err := repo.FilterExistingActorIDs(ctx, nil); err != nil || len(res) != 0 {
		t.Fatalf("FilterExistingActorIDs(nil) = %v, %v", res, err)
	}

	desc, rel, end, poster, trailer, mtype, country := "Desc", "2026-12-01", "2026-12-31", "https://p", "https://t", "ACTION", "VN"
	dirID := int64(5)
	mock.ExpectExec(
		"INSERT INTO movies (title, slug, description, duration_minutes, release_date, end_date, age_limit, poster_url, trailer_url, status, type, country, director_id, is_3d, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, b'0', ?, ?)",
	).WithArgs(
		"Film", "film-1", desc, 120, rel, end, 13, poster, trailer, "NOW_SHOWING", mtype, country, dirID, now, now,
	).WillReturnResult(sqlmock.NewResult(10, 1))
	id, err := repo.CreateMovie(ctx, MovieWriteRecord{
		Title: "Film", Slug: "film-1", Description: &desc, DurationMinutes: 120,
		ReleaseDate: &rel, EndDate: &end, AgeLimit: 13, PosterURL: &poster, TrailerURL: &trailer,
		Status: domain.MovieStatusNowShowing, Type: &mtype, Country: &country, DirectorID: &dirID,
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil || id != 10 {
		t.Fatalf("CreateMovie = %d, %v", id, err)
	}

	mock.ExpectExec("INSERT INTO movie_actors (movie_id, actor_id, character_name) VALUES (?, ?, NULL)").
		WithArgs(int64(10), int64(7)).
		WillReturnResult(sqlmock.NewResult(1, 1))
	if err := repo.InsertMovieActors(ctx, 10, []int64{7}); err != nil {
		t.Fatalf("InsertMovieActors: %v", err)
	}

	mock.ExpectQuery(
		"SELECT id, title, description, duration_minutes, release_date, end_date, age_limit, poster_url, trailer_url, type, country, director_id FROM movies WHERE id = ? FOR UPDATE",
	).WithArgs(int64(10)).WillReturnRows(sqlmock.NewRows([]string{
		"id", "title", "description", "duration_minutes", "release_date", "end_date", "age_limit", "poster_url", "trailer_url", "type", "country", "director_id",
	}).AddRow(int64(10), "Film", desc, 120, mustParseDate(rel), mustParseDate(end), 13, poster, trailer, mtype, country, dirID))
	locked, err := repo.GetMovieForUpdate(ctx, 10)
	if err != nil || locked == nil || locked.ID != 10 || *locked.ReleaseDate != rel {
		t.Fatalf("GetMovieForUpdate = %+v, err=%v", locked, err)
	}

	mock.ExpectExec(
		"UPDATE movies SET title = ?, description = ?, duration_minutes = ?, release_date = ?, end_date = ?, age_limit = ?, poster_url = ?, trailer_url = ?, status = ?, type = ?, country = ?, director_id = ?, updated_at = ? WHERE id = ?",
	).WithArgs("Film 2", desc, 125, rel, end, 16, poster, trailer, "NOW_SHOWING", mtype, country, dirID, now, int64(10)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateMovie(ctx, MovieWriteRecord{
		ID: 10, Title: "Film 2", Description: &desc, DurationMinutes: 125,
		ReleaseDate: &rel, EndDate: &end, AgeLimit: 16, PosterURL: &poster, TrailerURL: &trailer,
		Status: domain.MovieStatusNowShowing, Type: &mtype, Country: &country, DirectorID: &dirID,
		UpdatedAt: now,
	}); err != nil {
		t.Fatalf("UpdateMovie: %v", err)
	}

	mock.ExpectExec("DELETE FROM showtimes WHERE movie_id = ?").
		WithArgs(int64(10)).
		WillReturnResult(sqlmock.NewResult(0, 2))
	if err := repo.DeleteShowtimesByMovie(ctx, 10); err != nil {
		t.Fatalf("DeleteShowtimesByMovie: %v", err)
	}
	mock.ExpectExec("DELETE FROM movie_genres_mapping WHERE movie_id = ?").
		WithArgs(int64(10)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.DeleteMovieGenres(ctx, 10); err != nil {
		t.Fatalf("DeleteMovieGenres: %v", err)
	}
	mock.ExpectExec("DELETE FROM movie_actors WHERE movie_id = ?").
		WithArgs(int64(10)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.DeleteMovieActors(ctx, 10); err != nil {
		t.Fatalf("DeleteMovieActors: %v", err)
	}
	mock.ExpectExec("DELETE FROM movies WHERE id = ?").
		WithArgs(int64(10)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.DeleteMovie(ctx, 10); err != nil {
		t.Fatalf("DeleteMovie: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestSQLRepositoryMovieShowtimeLockOrderAndNewsBitEncoding(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	repo := NewSQLRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)

	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM showtimes WHERE movie_id = ? AND status <> 'CANCELLED' AND end_time >= ?)").
		WithArgs(int64(10), now).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	if active, err := repo.HasActiveShowtime(ctx, 10, now); err != nil || active {
		t.Fatalf("HasActiveShowtime = %v, %v", active, err)
	}

	mock.ExpectQuery("SELECT id FROM showtimes WHERE movie_id = ? ORDER BY id ASC FOR UPDATE").
		WithArgs(int64(10)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(101)).AddRow(int64(102)))
	stIDs, err := repo.LockShowtimeIDsByMovie(ctx, 10)
	if err != nil || len(stIDs) != 2 || stIDs[0] != 101 || stIDs[1] != 102 {
		t.Fatalf("LockShowtimeIDsByMovie = %v, %v", stIDs, err)
	}

	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM bookings WHERE showtime_id IN (?,?))").
		WithArgs(int64(101), int64(102)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	if booked, err := repo.HasBookingsForShowtimes(ctx, stIDs); err != nil || booked {
		t.Fatalf("HasBookingsForShowtimes = %v, %v", booked, err)
	}

	mock.ExpectExec("DELETE FROM showtime_seats WHERE showtime_id IN (?,?)").
		WithArgs(int64(101), int64(102)).
		WillReturnResult(sqlmock.NewResult(0, 4))
	if err := repo.DeleteShowtimeSeatsByShowtimes(ctx, stIDs); err != nil {
		t.Fatalf("DeleteShowtimeSeatsByShowtimes: %v", err)
	}

	// News list MUST NOT filter is_published = b'1'
	mock.ExpectQuery("SELECT " + newsColumns + " FROM news_posts ORDER BY id ASC").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "slug", "thumbnail_url", "summary", "content", "category", "author_id", "view_count", "is_published", "event_date", "location", "images", "created_at", "updated_at",
		}).AddRow(int64(1), "Draft", "draft", nil, nil, "Body", "NEWS", int64(99), int64(0), int64(0), nil, nil, nil, now, now))
	allNews, err := repo.ListAllNews(ctx)
	if err != nil || len(allNews) != 1 || allNews[0].IsPublished == nil || *allNews[0].IsPublished != false || *allNews[0].ViewCount != 0 {
		t.Fatalf("ListAllNews = %+v, %v", allNews, err)
	}

	mock.ExpectQuery("SELECT " + newsColumns + " FROM news_posts WHERE category = ? ORDER BY created_at DESC").
		WithArgs("EVENT").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "slug", "thumbnail_url", "summary", "content", "category", "author_id", "view_count", "is_published", "event_date", "location", "images", "created_at", "updated_at",
		}).AddRow(int64(2), "Fest", "fest", nil, nil, "Body", "EVENT", int64(99), int64(5), nil, now, "Ha Noi", `["https://img"]`, now, now))
	fests, err := repo.ListNewsByCategory(ctx, domain.NewsCategoryEvent)
	if err != nil || len(fests) != 1 || fests[0].IsPublished != nil {
		t.Fatalf("ListNewsByCategory = %+v, %v", fests, err)
	}

	// BIT(1) CASE write checks: false -> 0, nil -> nil
	title, slug, content, cat := "Title", "title", "Content", "EVENT"
	authorID := int64(7)
	pubFalse := false
	vcZero := 0
	mock.ExpectExec("INSERT INTO news_posts (title, slug, thumbnail_url, summary, content, category, author_id, view_count, is_published, event_date, location, images, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, ?, ?, ?, ?, ?)").
		WithArgs(title, slug, nil, nil, content, cat, authorID, vcZero, 0, nil, nil, nil, now, nil).
		WillReturnResult(sqlmock.NewResult(55, 1))
	nid, err := repo.CreateNews(ctx, NewsWriteRecord{
		Title: &title, Slug: &slug, Content: &content, Category: &cat,
		AuthorID: &authorID, ViewCount: &vcZero, IsPublished: &pubFalse, CreatedAt: now,
	})
	if err != nil || nid != 55 {
		t.Fatalf("CreateNews = %d, %v", nid, err)
	}

	mock.ExpectExec("UPDATE news_posts SET title = ?, slug = ?, thumbnail_url = ?, summary = ?, content = ?, category = ?, author_id = ?, view_count = ?, is_published = CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, event_date = ?, location = ?, images = ?, updated_at = ? WHERE id = ?").
		WithArgs(title, slug, nil, nil, content, cat, authorID, vcZero, nil, nil, nil, nil, nil, int64(55)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateNews(ctx, NewsWriteRecord{
		ID: 55, Title: &title, Slug: &slug, Content: &content, Category: &cat,
		AuthorID: &authorID, ViewCount: &vcZero, IsPublished: nil,
	}); err != nil {
		t.Fatalf("UpdateNews: %v", err)
	}

	mock.ExpectQuery("SELECT EXISTS(SELECT 1 FROM news_posts WHERE slug = ? AND id <> ?)").
		WithArgs("title", int64(55)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	if exists, err := repo.ExistsNewsBySlugAndIDNot(ctx, "title", 55); err != nil || !exists {
		t.Fatalf("ExistsNewsBySlugAndIDNot = %v, %v", exists, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
