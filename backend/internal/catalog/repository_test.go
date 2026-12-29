package catalog

import (
	"context"
	"regexp"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"
)

func newMockRepo(t *testing.T) (*SQLRepository, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return NewSQLRepository(db), mock, func() { _ = db.Close() }
}

func TestListMovieIDsAndHydrationPreservesOrder(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()
	ctx := context.Background()

	status := domain.MovieStatusComingSoon
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM movies m WHERE m.release_date > ?")).
		WithArgs("2026-12-26").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT m.id FROM movies m WHERE m.release_date > ? ORDER BY m.id ASC LIMIT ? OFFSET ?")).
		WithArgs("2026-12-26", 10, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(20).AddRow(10))

	ids, total, err := repo.ListMovieIDsByStatus(ctx, &status, "2026-12-26", 10, 0)
	if err != nil || total != 2 || len(ids) != 2 || ids[0] != 20 || ids[1] != 10 {
		t.Fatalf("ListMovieIDsByStatus = (%v, %d, %v)", ids, total, err)
	}

	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	rel := time.Date(2027, 1, 5, 0, 0, 0, 0, time.Local)
	// Return rows out of order (10 before 20) to verify Go reordering.
	mock.ExpectQuery(regexp.QuoteMeta("FROM movies m LEFT JOIN directors d ON d.id = m.director_id WHERE m.id IN (?,?)")).
		WithArgs(int64(20), int64(10)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "description", "duration_minutes", "release_date", "end_date",
			"age_limit", "poster_url", "trailer_url", "type", "country", "created_at", "updated_at",
			"director_id", "full_name",
		}).
			AddRow(10, "Ten", nil, 95, nil, nil, 0, nil, nil, "DRAMA", "VN", now, nil, nil, nil).
			AddRow(20, "Twenty", "desc", 120, rel, nil, 13, nil, nil, "ACTION", "US", now, now, 5, "Director"))

	mock.ExpectQuery(regexp.QuoteMeta("FROM movie_genres_mapping mgm JOIN genres g ON g.id = mgm.genre_id WHERE mgm.movie_id IN (?,?) ORDER BY g.id ASC")).
		WithArgs(int64(20), int64(10)).
		WillReturnRows(sqlmock.NewRows([]string{"movie_id", "id", "name"}).
			AddRow(20, 1, "Action").
			AddRow(20, 2, "Sci-Fi"))

	mock.ExpectQuery(regexp.QuoteMeta("FROM movie_actors ma JOIN actors a ON a.id = ma.actor_id WHERE ma.movie_id IN (?,?) ORDER BY a.id ASC")).
		WithArgs(int64(20), int64(10)).
		WillReturnRows(sqlmock.NewRows([]string{"movie_id", "id", "full_name"}).
			AddRow(20, 9, "Actor One"))

	movies, err := repo.HydrateMoviesByIDs(ctx, []int64{20, 10}, "2026-12-26")
	if err != nil {
		t.Fatalf("HydrateMoviesByIDs error: %v", err)
	}
	if len(movies) != 2 || movies[0].ID != 20 || movies[1].ID != 10 {
		t.Fatalf("order not preserved: %+v", movies)
	}
	if movies[0].Status != "COMING_SOON" || len(movies[0].GenreIDs) != 2 || len(movies[0].ActorNames) != 1 {
		t.Fatalf("unexpected hydrated movie[0]: %+v", movies[0])
	}
	if movies[1].Status != "NOW_SHOWING" || movies[1].GenreIDs == nil || movies[1].ActorIDs == nil {
		t.Fatalf("expected non-nil empty slices on movie[1]: %+v", movies[1])
	}

	// Empty ids must skip SQL entirely.
	empty, err := repo.HydrateMoviesByIDs(ctx, []int64{}, "2026-12-26")
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("empty HydrateMoviesByIDs = (%v, %v)", empty, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestSearchMovieIDsZeroTotalSkipsIDQueryAndDurationSort(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()
	ctx := context.Background()

	kw := "nope"
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COUNT(DISTINCT m.id) FROM movies m LEFT JOIN movie_actors ma ON ma.movie_id = m.id LEFT JOIN actors a ON a.id = ma.actor_id WHERE (LOWER(m.title) LIKE ? ESCAPE '\\' OR LOWER(a.full_name) LIKE ? ESCAPE '\\')`)).
		WithArgs("%nope%", "%nope%").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	ids, total, err := repo.SearchMovieIDs(ctx, MovieSearchFilter{Keyword: &kw}, 10, 0)
	if err != nil || total != 0 || len(ids) != 0 {
		t.Fatalf("SearchMovieIDs = (%v, %d, %v)", ids, total, err)
	}

	// Out-of-range page returns empty slice safely.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM movies")).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id FROM movies ORDER BY duration_minutes DESC, id ASC LIMIT ? OFFSET ?")).
		WithArgs(10, 50).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	ids, total, err = repo.ListMovieIDsSortedByDuration(ctx, true, 10, 50)
	if err != nil || total != 1 || len(ids) != 0 {
		t.Fatalf("ListMovieIDsSortedByDuration = (%v, %d, %v)", ids, total, err)
	}

	// ASC tie-break.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM movies")).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id FROM movies ORDER BY duration_minutes ASC, id ASC LIMIT ? OFFSET ?")).
		WithArgs(10, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))

	ids, total, err = repo.ListMovieIDsSortedByDuration(ctx, false, 10, 0)
	if err != nil || total != 1 || len(ids) != 1 || ids[0] != 7 {
		t.Fatalf("ListMovieIDsSortedByDuration ASC = (%v, %d, %v)", ids, total, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestCinemaShowtimeComboReviewPromotionNewsQueries(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)

	// Cinemas list includes inactive non-deleted (is_active = 0).
	mock.ExpectQuery(regexp.QuoteMeta("FROM cinemas WHERE is_deleted = b'0' ORDER BY id ASC")).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "address", "city", "phone", "parking_info", "latitude", "longitude", "is_active"}).
			AddRow(1, "Inactive Cinema", "Addr", "Hanoi", nil, nil, nil, nil, int64(0)))
	cinemas, err := repo.ListCinemas(ctx)
	if err != nil || len(cinemas) != 1 || cinemas[0].IsActive == nil || *cinemas[0].IsActive {
		t.Fatalf("ListCinemas = (%+v, %v)", cinemas, err)
	}

	// Nearby Haversine binds (lat, lng, lat).
	mock.ExpectQuery(`COS\(RADIANS\(\?\)\).*RADIANS\(\?\).*SIN\(RADIANS\(\?\)\).*ORDER BY distance ASC`).
		WithArgs(21.0285, 105.8542, 21.0285).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "address", "city", "phone", "parking_info", "latitude", "longitude", "is_active", "distance"}).
			AddRow(2, "Near", "Addr", "Hanoi", nil, nil, 21.03, 105.85, int64(1), 0.45))
	nearby, err := repo.ListNearbyCinemas(ctx, 21.0285, 105.8542)
	if err != nil || len(nearby) != 1 || nearby[0].Distance != 0.45 {
		t.Fatalf("ListNearbyCinemas = (%+v, %v)", nearby, err)
	}

	// Room count filters is_deleted = b'0' only (no is_active filter).
	mock.ExpectQuery(regexp.QuoteMeta("SELECT cinema_id, COUNT(*) FROM rooms WHERE is_deleted = b'0' GROUP BY cinema_id")).
		WillReturnRows(sqlmock.NewRows([]string{"cinema_id", "count"}).AddRow(2, 5))
	counts, err := repo.CountRoomsByCinema(ctx)
	if err != nil || counts[2] != 5 {
		t.Fatalf("CountRoomsByCinema = (%v, %v)", counts, err)
	}

	// Showtime joins movie, room, cinema in one query (filtering soft-deleted venues).
	mock.ExpectQuery(regexp.QuoteMeta("JOIN movies m ON m.id = s.movie_id JOIN rooms r ON r.id = s.room_id JOIN cinemas c ON c.id = r.cinema_id WHERE s.movie_id = ? AND s.start_time >= ? AND s.start_time < ? AND r.is_deleted = b'0' AND c.is_deleted = b'0' ORDER BY s.start_time ASC")).
		WithArgs(int64(3), now, now.Add(24*time.Hour)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "movie_id", "room_id", "room_name", "cinema_id", "cinema_name", "cinema_address",
			"start_time", "end_time", "base_price", "status", "created_at", "movie_title",
		}).AddRow(9, 3, 4, "Room 1", 2, "CGV", "123 St", now.Add(time.Hour), now.Add(3*time.Hour), []byte("90000"), "SCHEDULED", now, "Movie Title"))
	sts, err := repo.ListShowtimesByMovieAndWindow(ctx, 3, now, now.Add(24*time.Hour))
	if err != nil || len(sts) != 1 || sts[0].MovieTitle == nil || *sts[0].MovieTitle != "Movie Title" || sts[0].BasePrice != 90000 {
		t.Fatalf("ListShowtimesByMovieAndWindow = (%+v, %v)", sts, err)
	}

	// Showtime dates excludes CANCELLED.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT s.start_time FROM showtimes s WHERE s.movie_id = ? AND s.status <> 'CANCELLED' AND s.start_time >= ? ORDER BY s.start_time ASC")).
		WithArgs(int64(3), now).
		WillReturnRows(sqlmock.NewRows([]string{"start_time"}).AddRow(now.Add(time.Hour)))
	dates, err := repo.ListShowtimeStartTimesByMovie(ctx, 3, now)
	if err != nil || len(dates) != 1 {
		t.Fatalf("ListShowtimeStartTimesByMovie = (%v, %v)", dates, err)
	}

	// Active combos preserve stock = 0.
	mock.ExpectQuery(regexp.QuoteMeta("FROM concessions WHERE is_active = b'1' ORDER BY id ASC")).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "description", "price", "image_url", "category", "is_active", "stock"}).
			AddRow(1, "Solo", nil, []byte("55000"), nil, "COMBO", int64(1), 0))
	combos, err := repo.ListActiveConcessions(ctx)
	if err != nil || len(combos) != 1 || combos[0].Stock != 0 || combos[0].Price != 55000 {
		t.Fatalf("ListActiveConcessions = (%+v, %v)", combos, err)
	}

	// Reviews ordered created_at DESC with user_name & user_avatar.
	mock.ExpectQuery(regexp.QuoteMeta("FROM reviews r LEFT JOIN users u ON u.id = r.user_id WHERE r.movie_id = ? ORDER BY r.created_at DESC")).
		WithArgs(int64(3)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "movie_id", "rating", "comment", "is_spoiler", "created_at", "full_name", "avatar_url"}).
			AddRow(1, 5, 3, 5, "Great", nil, now, "Alice", "https://img/a.png"))
	revs, err := repo.ListReviewsByMovie(ctx, 3)
	if err != nil || len(revs) != 1 || revs[0].UserName == nil || *revs[0].UserName != "Alice" || revs[0].IsSpoiler != nil {
		t.Fatalf("ListReviewsByMovie = (%+v, %v)", revs, err)
	}

	// Public promotions ordered end_time ASC, id DESC.
	mock.ExpectQuery(regexp.QuoteMeta("ORDER BY end_time ASC, id DESC")).
		WithArgs(now, now).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "code", "description", "discount_type", "discount_value", "min_order_value",
			"max_discount", "usage_limit", "used_count", "start_time", "end_time", "is_active", "created_at",
		}).AddRow(1, "SAVE10", nil, "PERCENT", []byte("10"), nil, nil, 100, 0, now.Add(-time.Hour), now.Add(time.Hour), int64(1), now))
	promos, err := repo.ListPublicPromotions(ctx, now)
	if err != nil || len(promos) != 1 || promos[0].UsedCount != 0 {
		t.Fatalf("ListPublicPromotions = (%+v, %v)", promos, err)
	}

	// News published only, no UPDATE view_count.
	mock.ExpectQuery(regexp.QuoteMeta("FROM news_posts WHERE id = ? AND is_published = b'1'")).
		WithArgs(int64(11)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "slug", "thumbnail_url", "summary", "content", "category", "author_id", "view_count", "is_published", "event_date", "location", "images", "created_at", "updated_at",
		}).AddRow(11, "News", "news", nil, nil, "<p>hi</p>", "NEWS", nil, 0, int64(1), nil, nil, nil, now, now))
	post, err := repo.GetPublishedNewsByID(ctx, 11)
	if err != nil || post == nil || post.ViewCount == nil || *post.ViewCount != 0 {
		t.Fatalf("GetPublishedNewsByID = (%+v, %v)", post, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestActionLockingConditionalUpdateAndDupEntry(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, user_id, status, expires_at, subtotal_ticket, subtotal_food, discount_amount, final_amount, points_used, points_discount FROM bookings WHERE id = ? FOR UPDATE")).
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "status", "expires_at", "subtotal_ticket", "subtotal_food", "discount_amount", "final_amount", "points_used", "points_discount"}).
			AddRow(42, 7, "PENDING", now.Add(10*time.Minute), []byte("100000"), nil, nil, []byte("100000"), 0, []byte("0")))
	if b, err := repo.FindBookingForUpdate(ctx, 42); err != nil || b == nil || b.FinalAmount.Int64 != 100000 {
		t.Fatalf("FindBookingForUpdate = (%+v, %v)", b, err)
	}

	mock.ExpectQuery(regexp.QuoteMeta("FROM concessions WHERE id = ? FOR UPDATE")).
		WithArgs(int64(8)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "price", "is_active", "stock"}).
			AddRow(8, "Combo A", []byte("65000"), int64(1), 5))
	if c, err := repo.FindConcessionForUpdate(ctx, 8); err != nil || c == nil || c.Price != 65000 {
		t.Fatalf("FindConcessionForUpdate = (%+v, %v)", c, err)
	}

	mock.ExpectExec(regexp.QuoteMeta("UPDATE promotions SET used_count = COALESCE(used_count, 0) + 1, version = COALESCE(version, 0) + 1 WHERE id = ? AND (usage_limit IS NULL OR COALESCE(used_count, 0) < usage_limit)")).
		WithArgs(int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if aff, err := repo.IncrementPromotionUsedCount(ctx, 5); err != nil || aff != 0 {
		t.Fatalf("IncrementPromotionUsedCount = (%d, %v)", aff, err)
	}

	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO reviews (user_id, movie_id, rating, comment, is_spoiler, created_at) VALUES (?, ?, ?, ?, NULL, ?)")).
		WithArgs(int64(7), int64(3), 5, "Good", now).
		WillReturnError(&mysql.MySQLError{Number: 1062, Message: "Duplicate entry '7-3' for key 'reviews.uq_user_movie'"})
	if _, err := repo.InsertReview(ctx, 7, 3, 5, "Good", now); !isMySQLDupEntry(err, "uq_user_movie") {
		t.Fatalf("expected wrapped MySQL 1062 uq_user_movie, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
