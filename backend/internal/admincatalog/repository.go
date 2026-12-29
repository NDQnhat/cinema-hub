package admincatalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/catalog"
	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

const localDateDBLayout = "2006-01-02"

type queryExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// MovieReader is satisfied by *catalog.Service for cached list/search/detail reads.
type MovieReader interface {
	GetMovies(ctx context.Context, status *domain.MovieStatus, page, size int) (httpx.PageResponse[catalog.MovieResponseDTO], error)
	SearchMovies(ctx context.Context, filter catalog.MovieSearchFilter, page, size int) (httpx.PageResponse[catalog.MovieResponseDTO], error)
	GetMovieByID(ctx context.Context, id int64) (catalog.MovieResponseDTO, error)
}

// CatalogLookup is satisfied by *catalog.SQLRepository (joining any active database.Tx in ctx).
type CatalogLookup interface {
	ListGenres(ctx context.Context) ([]catalog.GenreResponse, error)
	GetGenreByID(ctx context.Context, id int32) (*catalog.GenreResponse, error)
	HydrateMoviesByIDs(ctx context.Context, ids []int64, today string) ([]catalog.MovieResponseDTO, error)
	UserExists(ctx context.Context, userID int64) (bool, error)
}

// ActorRecord represents a row in the actors table.
type ActorRecord struct {
	ID        int64
	FullName  string
	AvatarURL *string
	Bio       *string
}

// DirectorRecord represents a row in the directors table.
type DirectorRecord struct {
	ID        int64
	FullName  string
	AvatarURL *string
}

// MovieWriteRecord holds values for INSERT/UPDATE on the movies table.
type MovieWriteRecord struct {
	ID              int64
	Title           string
	Slug            string
	Description     *string
	DurationMinutes int
	ReleaseDate     *string
	EndDate         *string
	AgeLimit        int
	PosterURL       *string
	TrailerURL      *string
	Status          domain.MovieStatus
	Type            *string
	Country         *string
	DirectorID      *int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// NewsWriteRecord holds values for INSERT/UPDATE on the news_posts table.
type NewsWriteRecord struct {
	ID           int64
	Title        *string
	Slug         *string
	ThumbnailURL *string
	Summary      *string
	Content      *string
	Category     *string
	AuthorID     *int64
	ViewCount    *int
	IsPublished  *bool
	EventDate    *time.Time
	Location     *string
	Images       *string
	CreatedAt    time.Time
	UpdatedAt    *time.Time
}

// Repository defines all Wave 3A parameterized SQL operations.
type Repository interface {
	// Actors
	ListActors(ctx context.Context) ([]ActorRecord, error)
	CountMoviesByActor(ctx context.Context) (map[int64]int64, error)
	CountActorMovies(ctx context.Context, actorID int64) (int64, error)
	GetActorByID(ctx context.Context, id int64) (*ActorRecord, error)
	GetActorByIDForUpdate(ctx context.Context, id int64) (*ActorRecord, error)
	CreateActor(ctx context.Context, fullName string, avatarURL, bio *string) (int64, error)
	UpdateActor(ctx context.Context, id int64, fullName string, avatarURL, bio *string) error
	DeleteActor(ctx context.Context, id int64) error

	// Directors
	ListDirectors(ctx context.Context) ([]DirectorRecord, error)
	CountMoviesByDirector(ctx context.Context) (map[int64]int64, error)
	CountDirectorMovies(ctx context.Context, directorID int64) (int64, error)
	GetDirectorByID(ctx context.Context, id int64) (*DirectorRecord, error)
	GetDirectorByIDForUpdate(ctx context.Context, id int64) (*DirectorRecord, error)
	DirectorExists(ctx context.Context, id int64) (bool, error)
	CreateDirector(ctx context.Context, fullName string, avatarURL *string) (int64, error)
	UpdateDirector(ctx context.Context, id int64, fullName string, avatarURL *string) error
	DeleteDirector(ctx context.Context, id int64) error

	// Genres (reads reused from CatalogLookup)
	GetGenreByIDForUpdate(ctx context.Context, id int32) (*catalog.GenreResponse, error)
	CreateGenre(ctx context.Context, name, slug string) (int32, error)
	UpdateGenre(ctx context.Context, id int32, name, slug string) error
	DeleteGenreMovieMappings(ctx context.Context, genreID int32) error
	DeleteGenre(ctx context.Context, id int32) error

	// Movies (reads/search reused from MovieReader)
	FilterExistingGenreIDs(ctx context.Context, ids []int32) ([]int32, error)
	FilterExistingActorIDs(ctx context.Context, ids []int64) ([]int64, error)
	CreateMovie(ctx context.Context, rec MovieWriteRecord) (int64, error)
	GetMovieForUpdate(ctx context.Context, id int64) (*MovieWriteRecord, error)
	UpdateMovie(ctx context.Context, rec MovieWriteRecord) error
	DeleteMovieGenres(ctx context.Context, movieID int64) error
	InsertMovieGenres(ctx context.Context, movieID int64, genreIDs []int32) error
	DeleteMovieActors(ctx context.Context, movieID int64) error
	DeleteReviewsByMovie(ctx context.Context, movieID int64) error
	InsertMovieActors(ctx context.Context, movieID int64, actorIDs []int64) error
	HasActiveShowtime(ctx context.Context, movieID int64, now time.Time) (bool, error)
	HasFutureNonCancelledShowtime(ctx context.Context, movieID int64, now time.Time) (bool, error)
	GetNonCancelledShowtimeDateBounds(ctx context.Context, movieID int64) (minDate, maxDate *string, err error)
	LockShowtimeIDsByMovie(ctx context.Context, movieID int64) ([]int64, error)
	DeleteSeatHoldsByShowtimes(ctx context.Context, showtimeIDs []int64) error
	HasBookingsForShowtimes(ctx context.Context, showtimeIDs []int64) (bool, error)
	DeleteShowtimeSeatsByShowtimes(ctx context.Context, showtimeIDs []int64) error
	DeleteShowtimesByMovie(ctx context.Context, movieID int64) error
	DeleteMovie(ctx context.Context, id int64) error

	// News & Festivals (news_posts)
	ListAllNews(ctx context.Context) ([]catalog.NewsPostResponse, error)
	ListNewsByCategory(ctx context.Context, category domain.NewsCategory) ([]catalog.NewsPostResponse, error)
	GetNewsByID(ctx context.Context, id int64) (*catalog.NewsPostResponse, error)
	GetNewsByIDForUpdate(ctx context.Context, id int64) (*catalog.NewsPostResponse, error)
	ExistsNewsBySlug(ctx context.Context, slug string) (bool, error)
	ExistsNewsBySlugAndIDNot(ctx context.Context, slug string, excludeID int64) (bool, error)
	CreateNews(ctx context.Context, rec NewsWriteRecord) (int64, error)
	UpdateNews(ctx context.Context, rec NewsWriteRecord) error
	DeleteNews(ctx context.Context, id int64) error
}

// SQLRepository implements Repository using database/sql and joins any active database.Tx in ctx.
type SQLRepository struct {
	db *sql.DB
}

// NewSQLRepository creates a SQLRepository backed by db.
func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

func (r *SQLRepository) q(ctx context.Context) queryExecer {
	if tx, ok := database.TxFromContext(ctx); ok {
		return tx
	}
	return r.db
}

// --- Actors ---

func (r *SQLRepository) ListActors(ctx context.Context) ([]ActorRecord, error) {
	rows, err := r.q(ctx).QueryContext(ctx, "SELECT id, full_name, avatar_url, bio FROM actors ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("list actors: %w", err)
	}
	defer rows.Close()

	out := make([]ActorRecord, 0)
	for rows.Next() {
		rec, err := scanActor(rows)
		if err != nil {
			return nil, fmt.Errorf("scan actor: %w", err)
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate actors: %w", err)
	}
	return out, nil
}

func (r *SQLRepository) CountMoviesByActor(ctx context.Context) (map[int64]int64, error) {
	return r.queryGroupedCounts(ctx, "SELECT actor_id, COUNT(*) FROM movie_actors GROUP BY actor_id", "count movies by actor")
}

func (r *SQLRepository) CountActorMovies(ctx context.Context, actorID int64) (int64, error) {
	var count int64
	if err := r.q(ctx).QueryRowContext(ctx, "SELECT COUNT(*) FROM movie_actors WHERE actor_id = ?", actorID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count actor movies: %w", err)
	}
	return count, nil
}

func (r *SQLRepository) GetActorByID(ctx context.Context, id int64) (*ActorRecord, error) {
	return r.getActor(ctx, "SELECT id, full_name, avatar_url, bio FROM actors WHERE id = ?", id)
}

func (r *SQLRepository) GetActorByIDForUpdate(ctx context.Context, id int64) (*ActorRecord, error) {
	return r.getActor(ctx, "SELECT id, full_name, avatar_url, bio FROM actors WHERE id = ? FOR UPDATE", id)
}

func (r *SQLRepository) getActor(ctx context.Context, query string, id int64) (*ActorRecord, error) {
	rec, err := scanActor(r.q(ctx).QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get actor: %w", err)
	}
	return &rec, nil
}

func scanActor(scanner interface{ Scan(dest ...any) error }) (ActorRecord, error) {
	var (
		rec    ActorRecord
		avatar sql.NullString
		bio    sql.NullString
	)
	if err := scanner.Scan(&rec.ID, &rec.FullName, &avatar, &bio); err != nil {
		return ActorRecord{}, err
	}
	rec.AvatarURL = nullStringPtr(avatar)
	rec.Bio = nullStringPtr(bio)
	return rec, nil
}

func (r *SQLRepository) CreateActor(ctx context.Context, fullName string, avatarURL, bio *string) (int64, error) {
	res, err := r.q(ctx).ExecContext(
		ctx,
		"INSERT INTO actors (full_name, avatar_url, bio) VALUES (?, ?, ?)",
		fullName, nullStringArg(avatarURL), nullStringArg(bio),
	)
	if err != nil {
		return 0, fmt.Errorf("create actor: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("actor last insert id: %w", err)
	}
	return id, nil
}

func (r *SQLRepository) UpdateActor(ctx context.Context, id int64, fullName string, avatarURL, bio *string) error {
	_, err := r.q(ctx).ExecContext(
		ctx,
		"UPDATE actors SET full_name = ?, avatar_url = ?, bio = ? WHERE id = ?",
		fullName, nullStringArg(avatarURL), nullStringArg(bio), id,
	)
	if err != nil {
		return fmt.Errorf("update actor: %w", err)
	}
	return nil
}

func (r *SQLRepository) DeleteActor(ctx context.Context, id int64) error {
	if _, err := r.q(ctx).ExecContext(ctx, "DELETE FROM actors WHERE id = ?", id); err != nil {
		return fmt.Errorf("delete actor: %w", err)
	}
	return nil
}

// --- Directors ---

func (r *SQLRepository) ListDirectors(ctx context.Context) ([]DirectorRecord, error) {
	rows, err := r.q(ctx).QueryContext(ctx, "SELECT id, full_name, avatar_url FROM directors ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("list directors: %w", err)
	}
	defer rows.Close()

	out := make([]DirectorRecord, 0)
	for rows.Next() {
		rec, err := scanDirector(rows)
		if err != nil {
			return nil, fmt.Errorf("scan director: %w", err)
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate directors: %w", err)
	}
	return out, nil
}

func (r *SQLRepository) CountMoviesByDirector(ctx context.Context) (map[int64]int64, error) {
	return r.queryGroupedCounts(ctx, "SELECT director_id, COUNT(*) FROM movies WHERE director_id IS NOT NULL GROUP BY director_id", "count movies by director")
}

func (r *SQLRepository) CountDirectorMovies(ctx context.Context, directorID int64) (int64, error) {
	var count int64
	if err := r.q(ctx).QueryRowContext(ctx, "SELECT COUNT(*) FROM movies WHERE director_id = ?", directorID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count director movies: %w", err)
	}
	return count, nil
}

func (r *SQLRepository) GetDirectorByID(ctx context.Context, id int64) (*DirectorRecord, error) {
	return r.getDirector(ctx, "SELECT id, full_name, avatar_url FROM directors WHERE id = ?", id)
}

func (r *SQLRepository) GetDirectorByIDForUpdate(ctx context.Context, id int64) (*DirectorRecord, error) {
	return r.getDirector(ctx, "SELECT id, full_name, avatar_url FROM directors WHERE id = ? FOR UPDATE", id)
}

func (r *SQLRepository) getDirector(ctx context.Context, query string, id int64) (*DirectorRecord, error) {
	rec, err := scanDirector(r.q(ctx).QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get director: %w", err)
	}
	return &rec, nil
}

func scanDirector(scanner interface{ Scan(dest ...any) error }) (DirectorRecord, error) {
	var (
		rec    DirectorRecord
		avatar sql.NullString
	)
	if err := scanner.Scan(&rec.ID, &rec.FullName, &avatar); err != nil {
		return DirectorRecord{}, err
	}
	rec.AvatarURL = nullStringPtr(avatar)
	return rec, nil
}

func (r *SQLRepository) DirectorExists(ctx context.Context, id int64) (bool, error) {
	var exists bool
	if err := r.q(ctx).QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM directors WHERE id = ?)", id).Scan(&exists); err != nil {
		return false, fmt.Errorf("check director exists: %w", err)
	}
	return exists, nil
}

func (r *SQLRepository) CreateDirector(ctx context.Context, fullName string, avatarURL *string) (int64, error) {
	res, err := r.q(ctx).ExecContext(
		ctx,
		"INSERT INTO directors (full_name, avatar_url) VALUES (?, ?)",
		fullName, nullStringArg(avatarURL),
	)
	if err != nil {
		return 0, fmt.Errorf("create director: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("director last insert id: %w", err)
	}
	return id, nil
}

func (r *SQLRepository) UpdateDirector(ctx context.Context, id int64, fullName string, avatarURL *string) error {
	_, err := r.q(ctx).ExecContext(
		ctx,
		"UPDATE directors SET full_name = ?, avatar_url = ? WHERE id = ?",
		fullName, nullStringArg(avatarURL), id,
	)
	if err != nil {
		return fmt.Errorf("update director: %w", err)
	}
	return nil
}

func (r *SQLRepository) DeleteDirector(ctx context.Context, id int64) error {
	if _, err := r.q(ctx).ExecContext(ctx, "DELETE FROM directors WHERE id = ?", id); err != nil {
		return fmt.Errorf("delete director: %w", err)
	}
	return nil
}

// --- Genres ---

func (r *SQLRepository) GetGenreByIDForUpdate(ctx context.Context, id int32) (*catalog.GenreResponse, error) {
	var g catalog.GenreResponse
	err := r.q(ctx).QueryRowContext(ctx, "SELECT id, name, slug FROM genres WHERE id = ? FOR UPDATE", id).Scan(&g.ID, &g.Name, &g.Slug)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get genre for update: %w", err)
	}
	return &g, nil
}

func (r *SQLRepository) CreateGenre(ctx context.Context, name, slug string) (int32, error) {
	res, err := r.q(ctx).ExecContext(ctx, "INSERT INTO genres (name, slug) VALUES (?, ?)", name, slug)
	if err != nil {
		return 0, fmt.Errorf("create genre: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("genre last insert id: %w", err)
	}
	return int32(id), nil
}

func (r *SQLRepository) UpdateGenre(ctx context.Context, id int32, name, slug string) error {
	if _, err := r.q(ctx).ExecContext(ctx, "UPDATE genres SET name = ?, slug = ? WHERE id = ?", name, slug, id); err != nil {
		return fmt.Errorf("update genre: %w", err)
	}
	return nil
}

func (r *SQLRepository) DeleteGenreMovieMappings(ctx context.Context, genreID int32) error {
	if _, err := r.q(ctx).ExecContext(ctx, "DELETE FROM movie_genres_mapping WHERE genre_id = ?", genreID); err != nil {
		return fmt.Errorf("delete genre movie mappings: %w", err)
	}
	return nil
}

func (r *SQLRepository) DeleteGenre(ctx context.Context, id int32) error {
	if _, err := r.q(ctx).ExecContext(ctx, "DELETE FROM genres WHERE id = ?", id); err != nil {
		return fmt.Errorf("delete genre: %w", err)
	}
	return nil
}

// --- Movies ---

func (r *SQLRepository) FilterExistingGenreIDs(ctx context.Context, ids []int32) ([]int32, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	query := "SELECT id FROM genres WHERE id IN (" + makePlaceholders(len(ids)) + ") ORDER BY id ASC"
	rows, err := r.q(ctx).QueryContext(ctx, query, int32Args(ids)...)
	if err != nil {
		return nil, fmt.Errorf("filter existing genres: %w", err)
	}
	defer rows.Close()

	out := make([]int32, 0, len(ids))
	for rows.Next() {
		var id int32
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan existing genre id: %w", err)
		}
		out = append(out, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate existing genre ids: %w", err)
	}
	return out, nil
}

func (r *SQLRepository) FilterExistingActorIDs(ctx context.Context, ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	query := "SELECT id FROM actors WHERE id IN (" + makePlaceholders(len(ids)) + ") ORDER BY id ASC"
	rows, err := r.q(ctx).QueryContext(ctx, query, int64Args(ids)...)
	if err != nil {
		return nil, fmt.Errorf("filter existing actors: %w", err)
	}
	defer rows.Close()

	out := make([]int64, 0, len(ids))
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan existing actor id: %w", err)
		}
		out = append(out, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate existing actor ids: %w", err)
	}
	return out, nil
}

func (r *SQLRepository) CreateMovie(ctx context.Context, rec MovieWriteRecord) (int64, error) {
	const query = "INSERT INTO movies (" +
		"title, slug, description, duration_minutes, release_date, end_date, " +
		"age_limit, poster_url, trailer_url, status, type, country, " +
		"director_id, is_3d, created_at, updated_at" +
		") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, b'0', ?, ?)"
	res, err := r.q(ctx).ExecContext(
		ctx,
		query,
		rec.Title,
		rec.Slug,
		nullStringArg(rec.Description),
		rec.DurationMinutes,
		nullStringArg(rec.ReleaseDate),
		nullStringArg(rec.EndDate),
		rec.AgeLimit,
		nullStringArg(rec.PosterURL),
		nullStringArg(rec.TrailerURL),
		string(rec.Status),
		nullStringArg(rec.Type),
		nullStringArg(rec.Country),
		nullInt64Arg(rec.DirectorID),
		rec.CreatedAt,
		rec.UpdatedAt,
	)
	if err != nil {
		return 0, fmt.Errorf("create movie: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("movie last insert id: %w", err)
	}
	return id, nil
}

func (r *SQLRepository) GetMovieForUpdate(ctx context.Context, id int64) (*MovieWriteRecord, error) {
	const query = "SELECT id, title, description, duration_minutes, release_date, end_date, " +
		"age_limit, poster_url, trailer_url, type, country, director_id " +
		"FROM movies WHERE id = ? FOR UPDATE"
	var (
		rec         MovieWriteRecord
		description sql.NullString
		releaseDate sql.NullTime
		endDate     sql.NullTime
		posterURL   sql.NullString
		trailerURL  sql.NullString
		movieType   sql.NullString
		country     sql.NullString
		directorID  sql.NullInt64
	)
	err := r.q(ctx).QueryRowContext(ctx, query, id).Scan(
		&rec.ID,
		&rec.Title,
		&description,
		&rec.DurationMinutes,
		&releaseDate,
		&endDate,
		&rec.AgeLimit,
		&posterURL,
		&trailerURL,
		&movieType,
		&country,
		&directorID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get movie for update: %w", err)
	}
	rec.Description = nullStringPtr(description)
	rec.ReleaseDate = nullDatePtr(releaseDate)
	rec.EndDate = nullDatePtr(endDate)
	rec.PosterURL = nullStringPtr(posterURL)
	rec.TrailerURL = nullStringPtr(trailerURL)
	rec.Type = nullStringPtr(movieType)
	rec.Country = nullStringPtr(country)
	rec.DirectorID = nullInt64Ptr(directorID)
	return &rec, nil
}

func (r *SQLRepository) UpdateMovie(ctx context.Context, rec MovieWriteRecord) error {
	const query = "UPDATE movies " +
		"SET title = ?, description = ?, duration_minutes = ?, release_date = ?, end_date = ?, " +
		"age_limit = ?, poster_url = ?, trailer_url = ?, status = ?, type = ?, country = ?, " +
		"director_id = ?, updated_at = ? " +
		"WHERE id = ?"
	_, err := r.q(ctx).ExecContext(
		ctx,
		query,
		rec.Title,
		nullStringArg(rec.Description),
		rec.DurationMinutes,
		nullStringArg(rec.ReleaseDate),
		nullStringArg(rec.EndDate),
		rec.AgeLimit,
		nullStringArg(rec.PosterURL),
		nullStringArg(rec.TrailerURL),
		string(rec.Status),
		nullStringArg(rec.Type),
		nullStringArg(rec.Country),
		nullInt64Arg(rec.DirectorID),
		rec.UpdatedAt,
		rec.ID,
	)
	if err != nil {
		return fmt.Errorf("update movie: %w", err)
	}
	return nil
}

func (r *SQLRepository) DeleteMovieGenres(ctx context.Context, movieID int64) error {
	if _, err := r.q(ctx).ExecContext(ctx, "DELETE FROM movie_genres_mapping WHERE movie_id = ?", movieID); err != nil {
		return fmt.Errorf("delete movie genres: %w", err)
	}
	return nil
}

func (r *SQLRepository) InsertMovieGenres(ctx context.Context, movieID int64, genreIDs []int32) error {
	qe := r.q(ctx)
	for _, genreID := range genreIDs {
		if _, err := qe.ExecContext(ctx, "INSERT INTO movie_genres_mapping (movie_id, genre_id) VALUES (?, ?)", movieID, genreID); err != nil {
			return fmt.Errorf("insert movie genre: %w", err)
		}
	}
	return nil
}

func (r *SQLRepository) DeleteMovieActors(ctx context.Context, movieID int64) error {
	if _, err := r.q(ctx).ExecContext(ctx, "DELETE FROM movie_actors WHERE movie_id = ?", movieID); err != nil {
		return fmt.Errorf("delete movie actors: %w", err)
	}
	return nil
}

func (r *SQLRepository) DeleteReviewsByMovie(ctx context.Context, movieID int64) error {
	if _, err := r.q(ctx).ExecContext(ctx, "DELETE FROM reviews WHERE movie_id = ?", movieID); err != nil {
		return fmt.Errorf("delete movie reviews: %w", err)
	}
	return nil
}

func (r *SQLRepository) DeleteSeatHoldsByShowtimes(ctx context.Context, showtimeIDs []int64) error {
	if len(showtimeIDs) == 0 {
		return nil
	}
	query := "DELETE sh FROM seat_holds sh JOIN showtime_seats ss ON ss.id = sh.showtime_seat_id WHERE ss.showtime_id IN (" + makePlaceholders(len(showtimeIDs)) + ")"
	if _, err := r.q(ctx).ExecContext(ctx, query, int64Args(showtimeIDs)...); err != nil {
		return fmt.Errorf("delete seat holds: %w", err)
	}
	return nil
}

func (r *SQLRepository) HasFutureNonCancelledShowtime(ctx context.Context, movieID int64, now time.Time) (bool, error) {
	var exists bool
	err := r.q(ctx).QueryRowContext(
		ctx,
		"SELECT EXISTS(SELECT 1 FROM showtimes WHERE movie_id = ? AND status <> 'CANCELLED' AND start_time >= ?)",
		movieID,
		now,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check future non-cancelled showtime: %w", err)
	}
	return exists, nil
}

func (r *SQLRepository) GetNonCancelledShowtimeDateBounds(ctx context.Context, movieID int64) (minDate, maxDate *string, err error) {
	var minNS, maxNS sql.NullString
	err = r.q(ctx).QueryRowContext(
		ctx,
		"SELECT DATE_FORMAT(MIN(start_time), '%Y-%m-%d'), DATE_FORMAT(MAX(start_time), '%Y-%m-%d') FROM showtimes WHERE movie_id = ? AND status <> 'CANCELLED'",
		movieID,
	).Scan(&minNS, &maxNS)
	if err != nil {
		return nil, nil, fmt.Errorf("get showtime date bounds: %w", err)
	}
	if minNS.Valid {
		v := minNS.String
		minDate = &v
	}
	if maxNS.Valid {
		v := maxNS.String
		maxDate = &v
	}
	return minDate, maxDate, nil
}

func (r *SQLRepository) InsertMovieActors(ctx context.Context, movieID int64, actorIDs []int64) error {
	qe := r.q(ctx)
	for _, actorID := range actorIDs {
		if _, err := qe.ExecContext(ctx, "INSERT INTO movie_actors (movie_id, actor_id, character_name) VALUES (?, ?, NULL)", movieID, actorID); err != nil {
			return fmt.Errorf("insert movie actor: %w", err)
		}
	}
	return nil
}

func (r *SQLRepository) HasActiveShowtime(ctx context.Context, movieID int64, now time.Time) (bool, error) {
	var exists bool
	err := r.q(ctx).QueryRowContext(
		ctx,
		"SELECT EXISTS(SELECT 1 FROM showtimes WHERE movie_id = ? AND status <> 'CANCELLED' AND end_time >= ?)",
		movieID, now,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check active showtimes: %w", err)
	}
	return exists, nil
}

func (r *SQLRepository) LockShowtimeIDsByMovie(ctx context.Context, movieID int64) ([]int64, error) {
	rows, err := r.q(ctx).QueryContext(ctx, "SELECT id FROM showtimes WHERE movie_id = ? ORDER BY id ASC FOR UPDATE", movieID)
	if err != nil {
		return nil, fmt.Errorf("lock showtimes by movie: %w", err)
	}
	defer rows.Close()

	out := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan showtime id: %w", err)
		}
		out = append(out, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate showtime ids: %w", err)
	}
	return out, nil
}

func (r *SQLRepository) HasBookingsForShowtimes(ctx context.Context, showtimeIDs []int64) (bool, error) {
	if len(showtimeIDs) == 0 {
		return false, nil
	}
	query := "SELECT EXISTS(SELECT 1 FROM bookings WHERE showtime_id IN (" + makePlaceholders(len(showtimeIDs)) + "))"
	var exists bool
	if err := r.q(ctx).QueryRowContext(ctx, query, int64Args(showtimeIDs)...).Scan(&exists); err != nil {
		return false, fmt.Errorf("check bookings for showtimes: %w", err)
	}
	return exists, nil
}

func (r *SQLRepository) DeleteShowtimeSeatsByShowtimes(ctx context.Context, showtimeIDs []int64) error {
	if len(showtimeIDs) == 0 {
		return nil
	}
	query := "DELETE FROM showtime_seats WHERE showtime_id IN (" + makePlaceholders(len(showtimeIDs)) + ")"
	if _, err := r.q(ctx).ExecContext(ctx, query, int64Args(showtimeIDs)...); err != nil {
		return fmt.Errorf("delete showtime seats: %w", err)
	}
	return nil
}

func (r *SQLRepository) DeleteShowtimesByMovie(ctx context.Context, movieID int64) error {
	if _, err := r.q(ctx).ExecContext(ctx, "DELETE FROM showtimes WHERE movie_id = ?", movieID); err != nil {
		return fmt.Errorf("delete showtimes by movie: %w", err)
	}
	return nil
}

func (r *SQLRepository) DeleteMovie(ctx context.Context, id int64) error {
	if _, err := r.q(ctx).ExecContext(ctx, "DELETE FROM movies WHERE id = ?", id); err != nil {
		return fmt.Errorf("delete movie: %w", err)
	}
	return nil
}

// --- News & Festivals ---

const newsColumns = "id, title, slug, thumbnail_url, summary, content, category, author_id, view_count, " +
	"CASE WHEN is_published IS NULL THEN NULL WHEN is_published = b'1' THEN 1 ELSE 0 END AS is_published, " +
	"event_date, location, images, created_at, updated_at"

func (r *SQLRepository) ListAllNews(ctx context.Context) ([]catalog.NewsPostResponse, error) {
	return r.listNews(ctx, "SELECT "+newsColumns+" FROM news_posts ORDER BY id ASC")
}

func (r *SQLRepository) ListNewsByCategory(ctx context.Context, category domain.NewsCategory) ([]catalog.NewsPostResponse, error) {
	return r.listNews(ctx, "SELECT "+newsColumns+" FROM news_posts WHERE category = ? ORDER BY created_at DESC", string(category))
}

func (r *SQLRepository) listNews(ctx context.Context, query string, args ...any) ([]catalog.NewsPostResponse, error) {
	rows, err := r.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list news: %w", err)
	}
	defer rows.Close()

	out := make([]catalog.NewsPostResponse, 0)
	for rows.Next() {
		post, err := scanNewsPost(rows)
		if err != nil {
			return nil, fmt.Errorf("scan news post: %w", err)
		}
		out = append(out, post)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate news posts: %w", err)
	}
	return out, nil
}

func (r *SQLRepository) GetNewsByID(ctx context.Context, id int64) (*catalog.NewsPostResponse, error) {
	return r.getNews(ctx, "SELECT "+newsColumns+" FROM news_posts WHERE id = ?", id)
}

func (r *SQLRepository) GetNewsByIDForUpdate(ctx context.Context, id int64) (*catalog.NewsPostResponse, error) {
	return r.getNews(ctx, "SELECT "+newsColumns+" FROM news_posts WHERE id = ? FOR UPDATE", id)
}

func (r *SQLRepository) getNews(ctx context.Context, query string, id int64) (*catalog.NewsPostResponse, error) {
	post, err := scanNewsPost(r.q(ctx).QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get news post: %w", err)
	}
	return &post, nil
}

func scanNewsPost(scanner interface{ Scan(dest ...any) error }) (catalog.NewsPostResponse, error) {
	var (
		n            catalog.NewsPostResponse
		thumbnailURL sql.NullString
		summary      sql.NullString
		category     sql.NullString
		authorID     sql.NullInt64
		viewCount    sql.NullInt64
		isPublished  sql.NullInt64
		eventDate    sql.NullTime
		location     sql.NullString
		images       sql.NullString
		createdAt    sql.NullTime
		updatedAt    sql.NullTime
	)
	if err := scanner.Scan(
		&n.ID, &n.Title, &n.Slug, &thumbnailURL, &summary, &n.Content,
		&category, &authorID, &viewCount, &isPublished,
		&eventDate, &location, &images, &createdAt, &updatedAt,
	); err != nil {
		return catalog.NewsPostResponse{}, err
	}
	n.ThumbnailURL = nullStringPtr(thumbnailURL)
	n.Summary = nullStringPtr(summary)
	n.Category = nullStringPtr(category)
	n.AuthorID = nullInt64Ptr(authorID)
	n.ViewCount = nullIntPtr(viewCount)
	if isPublished.Valid {
		v := isPublished.Int64 != 0
		n.IsPublished = &v
	}
	n.EventDate = nullTimestampPtr(eventDate)
	n.Location = nullStringPtr(location)
	n.Images = nullStringPtr(images)
	n.CreatedAt = nullTimestampPtr(createdAt)
	n.UpdatedAt = nullTimestampPtr(updatedAt)
	return n, nil
}

func (r *SQLRepository) ExistsNewsBySlug(ctx context.Context, slug string) (bool, error) {
	var exists bool
	if err := r.q(ctx).QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM news_posts WHERE slug = ?)", slug).Scan(&exists); err != nil {
		return false, fmt.Errorf("check news slug exists: %w", err)
	}
	return exists, nil
}

func (r *SQLRepository) ExistsNewsBySlugAndIDNot(ctx context.Context, slug string, excludeID int64) (bool, error) {
	var exists bool
	if err := r.q(ctx).QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM news_posts WHERE slug = ? AND id <> ?)", slug, excludeID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check news slug exists excl id: %w", err)
	}
	return exists, nil
}

func (r *SQLRepository) CreateNews(ctx context.Context, rec NewsWriteRecord) (int64, error) {
	const query = "INSERT INTO news_posts (" +
		"title, slug, thumbnail_url, summary, content, category, " +
		"author_id, view_count, is_published, event_date, location, images, created_at, updated_at" +
		") VALUES (?, ?, ?, ?, ?, ?, ?, ?, CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, ?, ?, ?, ?, ?)"
	res, err := r.q(ctx).ExecContext(
		ctx,
		query,
		nullStringArg(rec.Title),
		nullStringArg(rec.Slug),
		nullStringArg(rec.ThumbnailURL),
		nullStringArg(rec.Summary),
		nullStringArg(rec.Content),
		nullStringArg(rec.Category),
		nullInt64Arg(rec.AuthorID),
		nullIntArg(rec.ViewCount),
		nullBitArg(rec.IsPublished),
		nullTimeArg(rec.EventDate),
		nullStringArg(rec.Location),
		nullStringArg(rec.Images),
		rec.CreatedAt,
		nullTimeArg(rec.UpdatedAt),
	)
	if err != nil {
		return 0, fmt.Errorf("create news post: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("news post last insert id: %w", err)
	}
	return id, nil
}

func (r *SQLRepository) UpdateNews(ctx context.Context, rec NewsWriteRecord) error {
	const query = "UPDATE news_posts " +
		"SET title = ?, slug = ?, thumbnail_url = ?, summary = ?, content = ?, " +
		"category = ?, author_id = ?, view_count = ?, " +
		"is_published = CASE ? WHEN 1 THEN b'1' WHEN 0 THEN b'0' ELSE NULL END, " +
		"event_date = ?, location = ?, images = ?, updated_at = ? " +
		"WHERE id = ?"
	_, err := r.q(ctx).ExecContext(
		ctx,
		query,
		nullStringArg(rec.Title),
		nullStringArg(rec.Slug),
		nullStringArg(rec.ThumbnailURL),
		nullStringArg(rec.Summary),
		nullStringArg(rec.Content),
		nullStringArg(rec.Category),
		nullInt64Arg(rec.AuthorID),
		nullIntArg(rec.ViewCount),
		nullBitArg(rec.IsPublished),
		nullTimeArg(rec.EventDate),
		nullStringArg(rec.Location),
		nullStringArg(rec.Images),
		nullTimeArg(rec.UpdatedAt),
		rec.ID,
	)
	if err != nil {
		return fmt.Errorf("update news post: %w", err)
	}
	return nil
}

func (r *SQLRepository) DeleteNews(ctx context.Context, id int64) error {
	if _, err := r.q(ctx).ExecContext(ctx, "DELETE FROM news_posts WHERE id = ?", id); err != nil {
		return fmt.Errorf("delete news post: %w", err)
	}
	return nil
}

// --- Shared helpers ---

func (r *SQLRepository) queryGroupedCounts(ctx context.Context, query, label string) (map[int64]int64, error) {
	rows, err := r.q(ctx).QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", label, err)
	}
	defer rows.Close()

	counts := make(map[int64]int64)
	for rows.Next() {
		var id, count int64
		if err := rows.Scan(&id, &count); err != nil {
			return nil, fmt.Errorf("scan %s: %w", label, err)
		}
		counts[id] = count
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate %s: %w", label, err)
	}
	return counts, nil
}

func makePlaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func int32Args(ids []int32) []any {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return args
}

func int64Args(ids []int64) []any {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return args
}

func nullStringArg(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullTimeArg(p *time.Time) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullIntArg(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullInt64Arg(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullBitArg(p *bool) any {
	if p == nil {
		return nil
	}
	if *p {
		return 1
	}
	return 0
}

func nullStringPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}

func nullInt64Ptr(ni sql.NullInt64) *int64 {
	if !ni.Valid {
		return nil
	}
	v := ni.Int64
	return &v
}

func nullIntPtr(ni sql.NullInt64) *int {
	if !ni.Valid {
		return nil
	}
	v := int(ni.Int64)
	return &v
}

func nullDatePtr(nt sql.NullTime) *string {
	if !nt.Valid {
		return nil
	}
	s := nt.Time.Format(localDateDBLayout)
	return &s
}

func nullTimestampPtr(nt sql.NullTime) *string {
	if !nt.Valid {
		return nil
	}
	s := httpx.FormatTimestamp(nt.Time)
	return &s
}
