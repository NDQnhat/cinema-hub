package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

type queryExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// ShowtimeRecord carries raw showtime DB columns so the service layer computes dynamic status.
type ShowtimeRecord struct {
	ID            int64
	MovieID       int64
	RoomID        int64
	RoomName      string
	CinemaID      int64
	CinemaName    string
	CinemaAddress string
	StartTime     time.Time
	EndTime       time.Time
	BasePrice     int64
	StoredStatus  *domain.ShowtimeStatus
	CreatedAt     *string
	MovieTitle    *string
}

// CinemaNearbyRow pairs a cinema DTO with its Haversine distance in kilometers.
type CinemaNearbyRow struct {
	Cinema   CinemaResponse
	Distance float64
}

// BookingForUpdate represents locked booking columns for combo and promotion mutations.
type BookingForUpdate struct {
	ID             int64
	UserID         sql.NullInt64
	Status         sql.NullString
	ExpiresAt      sql.NullTime
	SubtotalTicket nullDecimalInt64
	SubtotalFood   nullDecimalInt64
	DiscountAmount nullDecimalInt64
	FinalAmount    nullDecimalInt64
	PointsUsed     int
	PointsDiscount nullDecimalInt64
}

// BookingConcessionRow represents an existing booking_concessions line item.
type BookingConcessionRow struct {
	ConcessionID int64
	Quantity     int
}

// ConcessionForUpdate represents locked concession columns for combo additions.
type ConcessionForUpdate struct {
	ID       int64
	Name     string
	Price    int64
	IsActive *bool
	Stock    sql.NullInt64
}

// PromotionForApply represents promotion columns used during voucher application.
type PromotionForApply struct {
	ID            int64
	Code          string
	DiscountType  domain.DiscountType
	DiscountValue int64
	MinOrderValue *int64
	MaxDiscount   *int64
	UsageLimit    *int
	UsedCount     sql.NullInt64
	Version       sql.NullInt64
	StartTime     time.Time
	EndTime       time.Time
	IsActive      *bool
}

// UserSummary holds user metadata returned on review creation.
type UserSummary struct {
	ID        int64
	FullName  string
	AvatarURL *string
}

// Repository defines all SQL operations for Wave 1 catalog, content, and client actions.
type Repository interface {
	// Movies
	ListMovieIDsByStatus(ctx context.Context, status *domain.MovieStatus, today string, limit, offset int) ([]int64, int64, error)
	ListMovieIDsSortedByDuration(ctx context.Context, desc bool, limit, offset int) ([]int64, int64, error)
	ListMovieIDsByType(ctx context.Context, movieType domain.MovieType, limit, offset int) ([]int64, int64, error)
	SearchMovieIDs(ctx context.Context, filter MovieSearchFilter, limit, offset int) ([]int64, int64, error)
	HydrateMoviesByIDs(ctx context.Context, ids []int64, today string) ([]MovieResponseDTO, error)
	MovieExists(ctx context.Context, id int64) (bool, error)

	// Genres
	ListGenres(ctx context.Context) ([]GenreResponse, error)
	GetGenreByID(ctx context.Context, id int32) (*GenreResponse, error)

	// Cinemas
	ListCinemas(ctx context.Context) ([]CinemaResponse, error)
	GetCinemaByID(ctx context.Context, id int64) (*CinemaResponse, error)
	ListCinemasByCity(ctx context.Context, city string) ([]CinemaResponse, error)
	ListNearbyCinemas(ctx context.Context, lat, lng float64) ([]CinemaNearbyRow, error)
	CountRoomsByCinema(ctx context.Context) (map[int64]int, error)
	CountRoomsForCinema(ctx context.Context, cinemaID int64) (int, error)

	// Showtimes
	GetShowtimeByID(ctx context.Context, id int64) (*ShowtimeRecord, error)
	ListShowtimesByMovieAndWindow(ctx context.Context, movieID int64, start, end time.Time) ([]ShowtimeRecord, error)
	ListShowtimesByCinemaAndWindow(ctx context.Context, cinemaID int64, start, end time.Time) ([]ShowtimeRecord, error)
	ListShowtimeStartTimesByMovie(ctx context.Context, movieID int64, now time.Time) ([]time.Time, error)

	// Combos
	ListActiveConcessions(ctx context.Context) ([]ConcessionResponse, error)
	FindBookingForUpdate(ctx context.Context, bookingID int64) (*BookingForUpdate, error)
	FindConcessionForUpdate(ctx context.Context, concessionID int64) (*ConcessionForUpdate, error)
	DecrementConcessionStock(ctx context.Context, concessionID int64, quantity int) error
	IncrementConcessionStock(ctx context.Context, concessionID int64, quantity int) error
	ListBookingConcessions(ctx context.Context, bookingID int64) ([]BookingConcessionRow, error)
	DeleteBookingConcessions(ctx context.Context, bookingID int64) error
	InsertBookingConcession(ctx context.Context, bookingID, concessionID int64, quantity int, unitPrice int64) error
	AddBookingFoodAmount(ctx context.Context, bookingID, addedAmount int64) error
	SetBookingFoodAndFinal(ctx context.Context, bookingID, subtotalFood, finalAmount int64) error
	FailPendingPaymentsByBookingID(ctx context.Context, bookingID int64, now time.Time) error

	// Reviews
	ListReviewsByMovie(ctx context.Context, movieID int64) ([]ReviewResponse, error)
	ReviewExists(ctx context.Context, userID, movieID int64) (bool, error)
	HasPurchasedMovie(ctx context.Context, userID, movieID int64) (bool, error)
	HasCheckedInMovie(ctx context.Context, userID, movieID int64) (bool, error)
	FindUserSummary(ctx context.Context, userID int64) (*UserSummary, error)
	InsertReview(ctx context.Context, userID, movieID int64, rating int, comment string, createdAt time.Time) (int64, error)

	// Promotions
	ListPublicPromotions(ctx context.Context, now time.Time) ([]PromotionResponse, error)
	FindPromotionByCode(ctx context.Context, code string) (*PromotionForApply, error)
	InitPromotionCountersIfNull(ctx context.Context, promoID int64) error
	PromotionUsageExistsForBooking(ctx context.Context, bookingID int64) (bool, error)
	ApplyDiscountToBooking(ctx context.Context, bookingID, discount, newFinal int64) error
	IncrementPromotionUsedCount(ctx context.Context, promoID int64) (int64, error)
	InsertPromotionUsage(ctx context.Context, promoID, userID, bookingID int64, usedAt time.Time) error
	UserExists(ctx context.Context, userID int64) (bool, error)
	UserPromotionExists(ctx context.Context, userID int64, normalizedCode string) (bool, error)
	InsertUserPromotion(ctx context.Context, userID int64, normalizedCode string, savedAt time.Time) error
	ListSavedPromoCodes(ctx context.Context, userID int64) ([]string, error)

	// News
	ListPublishedNews(ctx context.Context) ([]NewsPostResponse, error)
	ListPublishedNewsByCategory(ctx context.Context, category domain.NewsCategory) ([]NewsPostResponse, error)
	GetPublishedNewsByID(ctx context.Context, id int64) (*NewsPostResponse, error)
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

// ListMovieIDsByStatus pages movie IDs using dynamic release_date/end_date predicates.
func (r *SQLRepository) ListMovieIDsByStatus(
	ctx context.Context,
	status *domain.MovieStatus,
	today string,
	limit, offset int,
) ([]int64, int64, error) {
	where := ""
	var args []any
	if status != nil {
		switch *status {
		case domain.MovieStatusComingSoon:
			where = " WHERE m.release_date > ?"
			args = []any{today}
		case domain.MovieStatusNowShowing:
			where = " WHERE (m.release_date IS NULL OR m.release_date <= ?) AND (m.end_date IS NULL OR m.end_date >= ?)"
			args = []any{today, today}
		case domain.MovieStatusEnded:
			where = " WHERE m.end_date < ?"
			args = []any{today}
		}
	}
	countSQL := "SELECT COUNT(*) FROM movies m" + where
	idSQL := "SELECT m.id FROM movies m" + where + " ORDER BY m.id ASC LIMIT ? OFFSET ?"
	return r.queryPagedIDs(ctx, countSQL, args, idSQL, append(append([]any(nil), args...), limit, offset))
}

// ListMovieIDsSortedByDuration pages movie IDs sorted by duration_minutes with deterministic id ASC tie-break.
func (r *SQLRepository) ListMovieIDsSortedByDuration(ctx context.Context, desc bool, limit, offset int) ([]int64, int64, error) {
	dir := "ASC"
	if desc {
		dir = "DESC"
	}
	countSQL := "SELECT COUNT(*) FROM movies"
	idSQL := fmt.Sprintf("SELECT id FROM movies ORDER BY duration_minutes %s, id ASC LIMIT ? OFFSET ?", dir)
	return r.queryPagedIDs(ctx, countSQL, nil, idSQL, []any{limit, offset})
}

// ListMovieIDsByType pages movie IDs matching the given MovieType.
func (r *SQLRepository) ListMovieIDsByType(ctx context.Context, movieType domain.MovieType, limit, offset int) ([]int64, int64, error) {
	countSQL := "SELECT COUNT(*) FROM movies WHERE type = ?"
	idSQL := "SELECT id FROM movies WHERE type = ? ORDER BY id ASC LIMIT ? OFFSET ?"
	return r.queryPagedIDs(ctx, countSQL, []any{string(movieType)}, idSQL, []any{string(movieType), limit, offset})
}

// SearchMovieIDs runs MovieSpecification dynamic SQL with COUNT(DISTINCT m.id) and DISTINCT m.id.
func (r *SQLRepository) SearchMovieIDs(ctx context.Context, filter MovieSearchFilter, limit, offset int) ([]int64, int64, error) {
	spec := buildMovieSearchQuery(filter, limit, offset)
	return r.queryPagedIDs(ctx, spec.countSQL, spec.countArgs, spec.idSQL, spec.idArgs)
}

func (r *SQLRepository) queryPagedIDs(ctx context.Context, countSQL string, countArgs []any, idSQL string, idArgs []any) ([]int64, int64, error) {
	qe := r.q(ctx)
	var total int64
	if err := qe.QueryRowContext(ctx, countSQL, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count movies: %w", err)
	}
	if total == 0 {
		return []int64{}, 0, nil
	}

	rows, err := qe.QueryContext(ctx, idSQL, idArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list movie ids: %w", err)
	}
	defer rows.Close()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, 0, fmt.Errorf("scan movie id: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate movie ids: %w", err)
	}
	return ids, total, nil
}

// HydrateMoviesByIDs executes 3 parameterized IN queries (base+director, genres, actors)
// avoiding Cartesian products and preserving the caller's exact ids order.
func (r *SQLRepository) HydrateMoviesByIDs(ctx context.Context, ids []int64, today string) ([]MovieResponseDTO, error) {
	if len(ids) == 0 {
		return []MovieResponseDTO{}, nil
	}
	qe := r.q(ctx)
	ph := makePlaceholders(len(ids))
	args := int64Args(ids)

	baseSQL := "SELECT m.id, m.title, m.description, m.duration_minutes, m.release_date, m.end_date, " +
		"m.age_limit, m.poster_url, m.trailer_url, m.type, m.country, m.created_at, m.updated_at, " +
		"m.director_id, d.full_name " +
		"FROM movies m LEFT JOIN directors d ON d.id = m.director_id " +
		"WHERE m.id IN (" + ph + ")"

	rows, err := qe.QueryContext(ctx, baseSQL, args...)
	if err != nil {
		return nil, fmt.Errorf("query movies detail: %w", err)
	}
	defer rows.Close()

	byID := make(map[int64]*MovieResponseDTO, len(ids))
	for rows.Next() {
		var (
			id              int64
			title           string
			description     sql.NullString
			durationMinutes int
			releaseDate     sql.NullTime
			endDate         sql.NullTime
			ageLimit        int
			posterURL       sql.NullString
			trailerURL      sql.NullString
			movieType       sql.NullString
			country         sql.NullString
			createdAt       sql.NullTime
			updatedAt       sql.NullTime
			directorID      sql.NullInt64
			directorName    sql.NullString
		)
		if err := rows.Scan(
			&id, &title, &description, &durationMinutes, &releaseDate, &endDate,
			&ageLimit, &posterURL, &trailerURL, &movieType, &country, &createdAt, &updatedAt,
			&directorID, &directorName,
		); err != nil {
			return nil, fmt.Errorf("scan movie row: %w", err)
		}
		relPtr := nullDatePtr(releaseDate)
		endPtr := nullDatePtr(endDate)
		dto := &MovieResponseDTO{
			ID:              id,
			Title:           title,
			Description:     nullStringPtr(description),
			DurationMinutes: durationMinutes,
			ReleaseDate:     relPtr,
			EndDate:         endPtr,
			AgeLimit:        ageLimit,
			PosterURL:       nullStringPtr(posterURL),
			TrailerURL:      nullStringPtr(trailerURL),
			Status:          string(resolveMovieStatus(relPtr, endPtr, today)),
			Type:            nullStringPtr(movieType),
			Country:         nullStringPtr(country),
			CreatedAt:       nullTimestampPtr(createdAt),
			UpdatedAt:       nullTimestampPtr(updatedAt),
			DirectorID:      nullInt64Ptr(directorID),
			DirectorName:    nullStringPtr(directorName),
			GenreIDs:        []int32{},
			GenreNames:      []string{},
			ActorIDs:        []int64{},
			ActorNames:      []string{},
		}
		byID[id] = dto
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate movies detail: %w", err)
	}
	if len(byID) == 0 {
		return []MovieResponseDTO{}, nil
	}

	genreSQL := "SELECT mgm.movie_id, g.id, g.name " +
		"FROM movie_genres_mapping mgm JOIN genres g ON g.id = mgm.genre_id " +
		"WHERE mgm.movie_id IN (" + ph + ") ORDER BY g.id ASC"
	gRows, err := qe.QueryContext(ctx, genreSQL, args...)
	if err != nil {
		return nil, fmt.Errorf("query movie genres: %w", err)
	}
	defer gRows.Close()

	for gRows.Next() {
		var (
			movieID int64
			genreID int32
			name    string
		)
		if err := gRows.Scan(&movieID, &genreID, &name); err != nil {
			return nil, fmt.Errorf("scan movie genre: %w", err)
		}
		if dto, ok := byID[movieID]; ok {
			dto.GenreIDs = append(dto.GenreIDs, genreID)
			dto.GenreNames = append(dto.GenreNames, name)
		}
	}
	if err := gRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate movie genres: %w", err)
	}

	actorSQL := "SELECT ma.movie_id, a.id, a.full_name " +
		"FROM movie_actors ma JOIN actors a ON a.id = ma.actor_id " +
		"WHERE ma.movie_id IN (" + ph + ") ORDER BY a.id ASC"
	aRows, err := qe.QueryContext(ctx, actorSQL, args...)
	if err != nil {
		return nil, fmt.Errorf("query movie actors: %w", err)
	}
	defer aRows.Close()

	for aRows.Next() {
		var (
			movieID int64
			actorID int64
			name    string
		)
		if err := aRows.Scan(&movieID, &actorID, &name); err != nil {
			return nil, fmt.Errorf("scan movie actor: %w", err)
		}
		if dto, ok := byID[movieID]; ok {
			dto.ActorIDs = append(dto.ActorIDs, actorID)
			dto.ActorNames = append(dto.ActorNames, name)
		}
	}
	if err := aRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate movie actors: %w", err)
	}

	ordered := make([]MovieResponseDTO, 0, len(ids))
	for _, id := range ids {
		if dto, ok := byID[id]; ok {
			ordered = append(ordered, *dto)
		}
	}
	return ordered, nil
}

// MovieExists checks whether a movie row exists by ID.
func (r *SQLRepository) MovieExists(ctx context.Context, id int64) (bool, error) {
	var exists bool
	err := r.q(ctx).QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM movies WHERE id = ?)", id).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check movie exists: %w", err)
	}
	return exists, nil
}

// ListGenres returns all genres ordered by ID.
func (r *SQLRepository) ListGenres(ctx context.Context) ([]GenreResponse, error) {
	rows, err := r.q(ctx).QueryContext(ctx, "SELECT id, name, slug FROM genres ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("list genres: %w", err)
	}
	defer rows.Close()

	out := make([]GenreResponse, 0)
	for rows.Next() {
		var g GenreResponse
		if err := rows.Scan(&g.ID, &g.Name, &g.Slug); err != nil {
			return nil, fmt.Errorf("scan genre: %w", err)
		}
		out = append(out, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate genres: %w", err)
	}
	return out, nil
}

// GetGenreByID returns one genre or (nil, nil) if not found.
func (r *SQLRepository) GetGenreByID(ctx context.Context, id int32) (*GenreResponse, error) {
	var g GenreResponse
	err := r.q(ctx).QueryRowContext(ctx, "SELECT id, name, slug FROM genres WHERE id = ?", id).Scan(&g.ID, &g.Name, &g.Slug)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get genre: %w", err)
	}
	return &g, nil
}

const cinemaColumns = "id, name, address, city, phone, parking_info, latitude, longitude, " +
	"CASE WHEN is_active IS NULL THEN NULL WHEN is_active = b'1' THEN 1 ELSE 0 END AS is_active"

func scanCinema(scanner interface{ Scan(dest ...any) error }) (CinemaResponse, error) {
	var (
		c           CinemaResponse
		phone       sql.NullString
		parkingInfo sql.NullString
		latitude    sql.NullFloat64
		longitude   sql.NullFloat64
		isActive    nullBitBool
	)
	err := scanner.Scan(&c.ID, &c.Name, &c.Address, &c.City, &phone, &parkingInfo, &latitude, &longitude, &isActive)
	if err != nil {
		return CinemaResponse{}, err
	}
	c.Phone = nullStringPtr(phone)
	c.ParkingInfo = nullStringPtr(parkingInfo)
	c.Latitude = nullFloat64Ptr(latitude)
	c.Longitude = nullFloat64Ptr(longitude)
	c.IsActive = isActive.Ptr()
	return c, nil
}

// ListCinemas returns all non-deleted cinemas (including inactive non-deleted rows).
func (r *SQLRepository) ListCinemas(ctx context.Context) ([]CinemaResponse, error) {
	rows, err := r.q(ctx).QueryContext(ctx, "SELECT "+cinemaColumns+" FROM cinemas WHERE is_deleted = b'0' ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("list cinemas: %w", err)
	}
	defer rows.Close()

	out := make([]CinemaResponse, 0)
	for rows.Next() {
		c, err := scanCinema(rows)
		if err != nil {
			return nil, fmt.Errorf("scan cinema: %w", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate cinemas: %w", err)
	}
	return out, nil
}

// GetCinemaByID returns a non-deleted cinema or (nil, nil) if missing or soft-deleted.
func (r *SQLRepository) GetCinemaByID(ctx context.Context, id int64) (*CinemaResponse, error) {
	row := r.q(ctx).QueryRowContext(ctx, "SELECT "+cinemaColumns+" FROM cinemas WHERE id = ? AND is_deleted = b'0'", id)
	c, err := scanCinema(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get cinema: %w", err)
	}
	return &c, nil
}

// ListCinemasByCity returns active non-deleted cinemas matching city case-insensitively.
func (r *SQLRepository) ListCinemasByCity(ctx context.Context, city string) ([]CinemaResponse, error) {
	query := "SELECT " + cinemaColumns + " FROM cinemas WHERE LOWER(city) = LOWER(?) AND is_active = b'1' AND is_deleted = b'0' ORDER BY id ASC"
	rows, err := r.q(ctx).QueryContext(ctx, query, city)
	if err != nil {
		return nil, fmt.Errorf("list cinemas by city: %w", err)
	}
	defer rows.Close()

	out := make([]CinemaResponse, 0)
	for rows.Next() {
		c, err := scanCinema(rows)
		if err != nil {
			return nil, fmt.Errorf("scan cinema by city: %w", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate cinemas by city: %w", err)
	}
	return out, nil
}

// ListNearbyCinemas runs the Haversine distance query ordered by distance ASC.
func (r *SQLRepository) ListNearbyCinemas(ctx context.Context, lat, lng float64) ([]CinemaNearbyRow, error) {
	query := "SELECT c.id, c.name, c.address, c.city, c.phone, c.parking_info, c.latitude, c.longitude, " +
		"CASE WHEN c.is_active IS NULL THEN NULL WHEN c.is_active = b'1' THEN 1 ELSE 0 END AS is_active, " +
		"(6371 * ACOS(LEAST(1.0, GREATEST(-1.0, " +
		"COS(RADIANS(?)) * COS(RADIANS(c.latitude)) * COS(RADIANS(c.longitude) - RADIANS(?)) " +
		"+ SIN(RADIANS(?)) * SIN(RADIANS(c.latitude)))))) AS distance " +
		"FROM cinemas c " +
		"WHERE c.is_active = b'1' AND c.is_deleted = b'0' AND c.latitude IS NOT NULL AND c.longitude IS NOT NULL " +
		"ORDER BY distance ASC"

	rows, err := r.q(ctx).QueryContext(ctx, query, lat, lng, lat)
	if err != nil {
		return nil, fmt.Errorf("list nearby cinemas: %w", err)
	}
	defer rows.Close()

	out := make([]CinemaNearbyRow, 0)
	for rows.Next() {
		var (
			c           CinemaResponse
			phone       sql.NullString
			parkingInfo sql.NullString
			latitude    sql.NullFloat64
			longitude   sql.NullFloat64
			isActive    nullBitBool
			distance    float64
		)
		if err := rows.Scan(
			&c.ID, &c.Name, &c.Address, &c.City, &phone, &parkingInfo, &latitude, &longitude, &isActive, &distance,
		); err != nil {
			return nil, fmt.Errorf("scan nearby cinema: %w", err)
		}
		c.Phone = nullStringPtr(phone)
		c.ParkingInfo = nullStringPtr(parkingInfo)
		c.Latitude = nullFloat64Ptr(latitude)
		c.Longitude = nullFloat64Ptr(longitude)
		c.IsActive = isActive.Ptr()
		out = append(out, CinemaNearbyRow{Cinema: c, Distance: distance})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate nearby cinemas: %w", err)
	}
	return out, nil
}

// CountRoomsByCinema counts non-deleted rooms per cinema (ignoring is_active).
func (r *SQLRepository) CountRoomsByCinema(ctx context.Context) (map[int64]int, error) {
	rows, err := r.q(ctx).QueryContext(ctx, "SELECT cinema_id, COUNT(*) FROM rooms WHERE is_deleted = b'0' GROUP BY cinema_id")
	if err != nil {
		return nil, fmt.Errorf("count rooms by cinema: %w", err)
	}
	defer rows.Close()

	counts := make(map[int64]int)
	for rows.Next() {
		var cinemaID int64
		var count int
		if err := rows.Scan(&cinemaID, &count); err != nil {
			return nil, fmt.Errorf("scan room count: %w", err)
		}
		counts[cinemaID] = count
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate room counts: %w", err)
	}
	return counts, nil
}

// CountRoomsForCinema counts non-deleted rooms for a single cinema.
func (r *SQLRepository) CountRoomsForCinema(ctx context.Context, cinemaID int64) (int, error) {
	var count int
	err := r.q(ctx).QueryRowContext(ctx, "SELECT COUNT(*) FROM rooms WHERE cinema_id = ? AND is_deleted = b'0'", cinemaID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count rooms for cinema: %w", err)
	}
	return count, nil
}

const showtimeSelectBase = "SELECT s.id, s.movie_id, s.room_id, r.name, c.id, c.name, c.address, " +
	"s.start_time, s.end_time, s.base_price, s.status, s.created_at, m.title " +
	"FROM showtimes s " +
	"JOIN movies m ON m.id = s.movie_id " +
	"JOIN rooms r ON r.id = s.room_id " +
	"JOIN cinemas c ON c.id = r.cinema_id "

func scanShowtime(scanner interface{ Scan(dest ...any) error }) (ShowtimeRecord, error) {
	var (
		rec        ShowtimeRecord
		basePrice  decimalInt64
		status     sql.NullString
		createdAt  sql.NullTime
		movieTitle sql.NullString
	)
	err := scanner.Scan(
		&rec.ID, &rec.MovieID, &rec.RoomID, &rec.RoomName,
		&rec.CinemaID, &rec.CinemaName, &rec.CinemaAddress,
		&rec.StartTime, &rec.EndTime, &basePrice, &status, &createdAt, &movieTitle,
	)
	if err != nil {
		return ShowtimeRecord{}, err
	}
	rec.BasePrice = int64(basePrice)
	if status.Valid {
		if parsed, parseErr := domain.ParseShowtimeStatus(status.String); parseErr == nil {
			rec.StoredStatus = &parsed
		}
	}
	rec.CreatedAt = nullTimestampPtr(createdAt)
	rec.MovieTitle = nullStringPtr(movieTitle)
	return rec, nil
}

// GetShowtimeByID fetches one showtime with movie, room, and cinema joined (excluding soft-deleted venues).
func (r *SQLRepository) GetShowtimeByID(ctx context.Context, id int64) (*ShowtimeRecord, error) {
	row := r.q(ctx).QueryRowContext(ctx, showtimeSelectBase+"WHERE s.id = ? AND r.is_deleted = b'0' AND c.is_deleted = b'0'", id)
	rec, err := scanShowtime(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get showtime: %w", err)
	}
	return &rec, nil
}

// ListShowtimesByMovieAndWindow fetches showtimes for a movie in [start, end) joining movie/room/cinema.
func (r *SQLRepository) ListShowtimesByMovieAndWindow(ctx context.Context, movieID int64, start, end time.Time) ([]ShowtimeRecord, error) {
	query := showtimeSelectBase + "WHERE s.movie_id = ? AND s.start_time >= ? AND s.start_time < ? AND r.is_deleted = b'0' AND c.is_deleted = b'0' ORDER BY s.start_time ASC"
	return r.listShowtimes(ctx, query, movieID, start, end)
}

// ListShowtimesByCinemaAndWindow fetches showtimes for a cinema in [start, end) joining movie/room/cinema.
func (r *SQLRepository) ListShowtimesByCinemaAndWindow(ctx context.Context, cinemaID int64, start, end time.Time) ([]ShowtimeRecord, error) {
	query := showtimeSelectBase + "WHERE c.id = ? AND s.start_time >= ? AND s.start_time < ? AND r.is_deleted = b'0' AND c.is_deleted = b'0' ORDER BY s.start_time ASC"
	return r.listShowtimes(ctx, query, cinemaID, start, end)
}

func (r *SQLRepository) listShowtimes(ctx context.Context, query string, args ...any) ([]ShowtimeRecord, error) {
	rows, err := r.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list showtimes: %w", err)
	}
	defer rows.Close()

	out := make([]ShowtimeRecord, 0)
	for rows.Next() {
		rec, err := scanShowtime(rows)
		if err != nil {
			return nil, fmt.Errorf("scan showtime: %w", err)
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate showtimes: %w", err)
	}
	return out, nil
}

// ListShowtimeStartTimesByMovie returns upcoming non-cancelled showtime start timestamps.
func (r *SQLRepository) ListShowtimeStartTimesByMovie(ctx context.Context, movieID int64, now time.Time) ([]time.Time, error) {
	query := "SELECT s.start_time FROM showtimes s WHERE s.movie_id = ? AND s.status <> 'CANCELLED' AND s.start_time >= ? ORDER BY s.start_time ASC"
	rows, err := r.q(ctx).QueryContext(ctx, query, movieID, now)
	if err != nil {
		return nil, fmt.Errorf("list showtime dates: %w", err)
	}
	defer rows.Close()

	out := make([]time.Time, 0)
	for rows.Next() {
		var st time.Time
		if err := rows.Scan(&st); err != nil {
			return nil, fmt.Errorf("scan showtime start_time: %w", err)
		}
		out = append(out, st)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate showtime start_times: %w", err)
	}
	return out, nil
}

// ListActiveConcessions returns all active concessions ordered by ID.
func (r *SQLRepository) ListActiveConcessions(ctx context.Context) ([]ConcessionResponse, error) {
	query := "SELECT id, name, description, price, image_url, category, " +
		"CASE WHEN is_active IS NULL THEN NULL WHEN is_active = b'1' THEN 1 ELSE 0 END AS is_active, " +
		"stock FROM concessions WHERE is_active = b'1' ORDER BY id ASC"
	rows, err := r.q(ctx).QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list active concessions: %w", err)
	}
	defer rows.Close()

	out := make([]ConcessionResponse, 0)
	for rows.Next() {
		var (
			c           ConcessionResponse
			description sql.NullString
			price       decimalInt64
			imageURL    sql.NullString
			isActive    nullBitBool
			stock       sql.NullInt64
		)
		if err := rows.Scan(&c.ID, &c.Name, &description, &price, &imageURL, &c.Category, &isActive, &stock); err != nil {
			return nil, fmt.Errorf("scan concession: %w", err)
		}
		c.Description = nullStringPtr(description)
		c.Price = int64(price)
		c.ImageURL = nullStringPtr(imageURL)
		c.IsActive = isActive.Ptr()
		if stock.Valid {
			c.Stock = int(stock.Int64)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate concessions: %w", err)
	}
	return out, nil
}

// ListReviewsByMovie returns reviews for a movie ordered newest first with reviewer profile fields.
func (r *SQLRepository) ListReviewsByMovie(ctx context.Context, movieID int64) ([]ReviewResponse, error) {
	query := "SELECT r.id, r.user_id, r.movie_id, r.rating, r.comment, " +
		"CASE WHEN r.is_spoiler IS NULL THEN NULL WHEN r.is_spoiler = b'1' THEN 1 ELSE 0 END AS is_spoiler, " +
		"r.created_at, u.full_name, u.avatar_url " +
		"FROM reviews r LEFT JOIN users u ON u.id = r.user_id " +
		"WHERE r.movie_id = ? ORDER BY r.created_at DESC"
	rows, err := r.q(ctx).QueryContext(ctx, query, movieID)
	if err != nil {
		return nil, fmt.Errorf("list reviews: %w", err)
	}
	defer rows.Close()

	out := make([]ReviewResponse, 0)
	for rows.Next() {
		var (
			resp       ReviewResponse
			userID     sql.NullInt64
			comment    sql.NullString
			isSpoiler  nullBitBool
			createdAt  sql.NullTime
			userName   sql.NullString
			userAvatar sql.NullString
		)
		if err := rows.Scan(
			&resp.ID, &userID, &resp.MovieID, &resp.Rating, &comment, &isSpoiler, &createdAt, &userName, &userAvatar,
		); err != nil {
			return nil, fmt.Errorf("scan review: %w", err)
		}
		resp.UserID = nullInt64Ptr(userID)
		resp.Comment = nullStringPtr(comment)
		resp.IsSpoiler = isSpoiler.Ptr()
		resp.CreatedAt = nullTimestampPtr(createdAt)
		resp.UserName = nullStringPtr(userName)
		resp.UserAvatar = nullStringPtr(userAvatar)
		out = append(out, resp)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate reviews: %w", err)
	}
	return out, nil
}

// ListPublicPromotions returns active, in-window, under-limit promotions ordered by end_time ASC, id DESC.
func (r *SQLRepository) ListPublicPromotions(ctx context.Context, now time.Time) ([]PromotionResponse, error) {
	query := "SELECT id, code, description, discount_type, discount_value, min_order_value, max_discount, " +
		"usage_limit, COALESCE(used_count, 0), start_time, end_time, " +
		"CASE WHEN is_active IS NULL THEN NULL WHEN is_active = b'1' THEN 1 ELSE 0 END AS is_active, " +
		"created_at " +
		"FROM promotions " +
		"WHERE is_active = b'1' AND start_time <= ? AND end_time >= ? " +
		"AND (usage_limit IS NULL OR COALESCE(used_count, 0) < usage_limit) " +
		"ORDER BY end_time ASC, id DESC"
	rows, err := r.q(ctx).QueryContext(ctx, query, now, now)
	if err != nil {
		return nil, fmt.Errorf("list public promotions: %w", err)
	}
	defer rows.Close()

	out := make([]PromotionResponse, 0)
	for rows.Next() {
		var (
			p             PromotionResponse
			description   sql.NullString
			discountValue decimalInt64
			minOrder      nullDecimalInt64
			maxDiscount   nullDecimalInt64
			usageLimit    sql.NullInt64
			usedCount     int
			startTime     time.Time
			endTime       time.Time
			isActive      nullBitBool
			createdAt     sql.NullTime
		)
		if err := rows.Scan(
			&p.ID, &p.Code, &description, &p.DiscountType, &discountValue,
			&minOrder, &maxDiscount, &usageLimit, &usedCount,
			&startTime, &endTime, &isActive, &createdAt,
		); err != nil {
			return nil, fmt.Errorf("scan promotion: %w", err)
		}
		p.Description = nullStringPtr(description)
		p.DiscountValue = int64(discountValue)
		p.MinOrderValue = minOrder.Ptr()
		p.MaxDiscount = maxDiscount.Ptr()
		p.UsageLimit = nullIntPtr(usageLimit)
		p.UsedCount = usedCount
		p.StartTime = httpx.FormatTimestamp(startTime)
		p.EndTime = httpx.FormatTimestamp(endTime)
		p.IsActive = isActive.Ptr()
		p.CreatedAt = nullTimestampPtr(createdAt)
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate promotions: %w", err)
	}
	return out, nil
}

// ListSavedPromoCodes returns a user's saved promo codes ordered by saved_at DESC.
func (r *SQLRepository) ListSavedPromoCodes(ctx context.Context, userID int64) ([]string, error) {
	query := "SELECT promo_code FROM user_promotions WHERE user_id = ? ORDER BY saved_at DESC"
	rows, err := r.q(ctx).QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list saved promo codes: %w", err)
	}
	defer rows.Close()

	out := make([]string, 0)
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, fmt.Errorf("scan saved promo code: %w", err)
		}
		out = append(out, code)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate saved promo codes: %w", err)
	}
	return out, nil
}

const newsColumns = "id, title, slug, thumbnail_url, summary, content, category, author_id, view_count, " +
	"CASE WHEN is_published IS NULL THEN NULL WHEN is_published = b'1' THEN 1 ELSE 0 END AS is_published, " +
	"event_date, location, images, created_at, updated_at"

func scanNewsPost(scanner interface{ Scan(dest ...any) error }) (NewsPostResponse, error) {
	var (
		n            NewsPostResponse
		thumbnailURL sql.NullString
		summary      sql.NullString
		category     sql.NullString
		authorID     sql.NullInt64
		viewCount    sql.NullInt64
		isPublished  nullBitBool
		eventDate    sql.NullTime
		location     sql.NullString
		images       sql.NullString
		createdAt    sql.NullTime
		updatedAt    sql.NullTime
	)
	err := scanner.Scan(
		&n.ID, &n.Title, &n.Slug, &thumbnailURL, &summary, &n.Content,
		&category, &authorID, &viewCount, &isPublished,
		&eventDate, &location, &images, &createdAt, &updatedAt,
	)
	if err != nil {
		return NewsPostResponse{}, err
	}
	n.ThumbnailURL = nullStringPtr(thumbnailURL)
	n.Summary = nullStringPtr(summary)
	n.Category = nullStringPtr(category)
	n.AuthorID = nullInt64Ptr(authorID)
	n.ViewCount = nullIntPtr(viewCount)
	n.IsPublished = isPublished.Ptr()
	n.EventDate = nullTimestampPtr(eventDate)
	n.Location = nullStringPtr(location)
	n.Images = nullStringPtr(images)
	n.CreatedAt = nullTimestampPtr(createdAt)
	n.UpdatedAt = nullTimestampPtr(updatedAt)
	return n, nil
}

// ListPublishedNews returns published news posts ordered newest first.
func (r *SQLRepository) ListPublishedNews(ctx context.Context) ([]NewsPostResponse, error) {
	return r.listNews(ctx, "SELECT "+newsColumns+" FROM news_posts WHERE is_published = b'1' ORDER BY created_at DESC")
}

// ListPublishedNewsByCategory returns published news posts in a category ordered newest first.
func (r *SQLRepository) ListPublishedNewsByCategory(ctx context.Context, category domain.NewsCategory) ([]NewsPostResponse, error) {
	query := "SELECT " + newsColumns + " FROM news_posts WHERE category = ? AND is_published = b'1' ORDER BY created_at DESC"
	return r.listNews(ctx, query, string(category))
}

func (r *SQLRepository) listNews(ctx context.Context, query string, args ...any) ([]NewsPostResponse, error) {
	rows, err := r.q(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list news posts: %w", err)
	}
	defer rows.Close()

	out := make([]NewsPostResponse, 0)
	for rows.Next() {
		n, err := scanNewsPost(rows)
		if err != nil {
			return nil, fmt.Errorf("scan news post: %w", err)
		}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate news posts: %w", err)
	}
	return out, nil
}

// GetPublishedNewsByID fetches one published news post without mutating view_count.
func (r *SQLRepository) GetPublishedNewsByID(ctx context.Context, id int64) (*NewsPostResponse, error) {
	row := r.q(ctx).QueryRowContext(ctx, "SELECT "+newsColumns+" FROM news_posts WHERE id = ? AND is_published = b'1'", id)
	n, err := scanNewsPost(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get news post: %w", err)
	}
	return &n, nil
}
