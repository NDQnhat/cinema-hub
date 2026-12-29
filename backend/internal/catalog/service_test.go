package catalog

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"net/http"
	"reflect"
	"sync"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"
)

type fakeRepo struct {
	mu sync.Mutex

	callOrder []string

	listMovieIDsByStatusFn     func(ctx context.Context, status *domain.MovieStatus, today string, limit, offset int) ([]int64, int64, error)
	listMovieIDsSortedFn       func(ctx context.Context, desc bool, limit, offset int) ([]int64, int64, error)
	listMovieIDsByTypeFn       func(ctx context.Context, movieType domain.MovieType, limit, offset int) ([]int64, int64, error)
	searchMovieIDsFn           func(ctx context.Context, filter MovieSearchFilter, limit, offset int) ([]int64, int64, error)
	hydrateMoviesByIDsFn       func(ctx context.Context, ids []int64, today string) ([]MovieResponseDTO, error)
	movieExistsFn              func(ctx context.Context, id int64) (bool, error)
	listGenresFn               func(ctx context.Context) ([]GenreResponse, error)
	getGenreByIDFn             func(ctx context.Context, id int32) (*GenreResponse, error)
	listCinemasFn              func(ctx context.Context) ([]CinemaResponse, error)
	getCinemaByIDFn            func(ctx context.Context, id int64) (*CinemaResponse, error)
	listCinemasByCityFn        func(ctx context.Context, city string) ([]CinemaResponse, error)
	listNearbyCinemasFn        func(ctx context.Context, lat, lng float64) ([]CinemaNearbyRow, error)
	countRoomsByCinemaFn       func(ctx context.Context) (map[int64]int, error)
	countRoomsForCinemaFn      func(ctx context.Context, cinemaID int64) (int, error)
	getShowtimeByIDFn          func(ctx context.Context, id int64) (*ShowtimeRecord, error)
	listShowtimesByMovieFn     func(ctx context.Context, movieID int64, start, end time.Time) ([]ShowtimeRecord, error)
	listShowtimesByCinemaFn    func(ctx context.Context, cinemaID int64, start, end time.Time) ([]ShowtimeRecord, error)
	listShowtimeStartTimesFn   func(ctx context.Context, movieID int64, now time.Time) ([]time.Time, error)
	listActiveConcessionsFn    func(ctx context.Context) ([]ConcessionResponse, error)
	findBookingForUpdateFn     func(ctx context.Context, bookingID int64) (*BookingForUpdate, error)
	findConcessionForUpdateFn  func(ctx context.Context, concessionID int64) (*ConcessionForUpdate, error)
	decrementConcessionStockFn func(ctx context.Context, concessionID int64, quantity int) error
	insertBookingConcessionFn  func(ctx context.Context, bookingID, concessionID int64, quantity int, unitPrice int64) error
	addBookingFoodAmountFn     func(ctx context.Context, bookingID, addedAmount int64) error
	setBookingFoodAndFinalFn   func(ctx context.Context, bookingID, subtotalFood, finalAmount int64) error
	listReviewsByMovieFn       func(ctx context.Context, movieID int64) ([]ReviewResponse, error)
	reviewExistsFn             func(ctx context.Context, userID, movieID int64) (bool, error)
	hasPurchasedMovieFn        func(ctx context.Context, userID, movieID int64) (bool, error)
	hasCheckedInMovieFn        func(ctx context.Context, userID, movieID int64) (bool, error)
	findUserSummaryFn          func(ctx context.Context, userID int64) (*UserSummary, error)
	insertReviewFn             func(ctx context.Context, userID, movieID int64, rating int, comment string, createdAt time.Time) (int64, error)
	listPublicPromotionsFn     func(ctx context.Context, now time.Time) ([]PromotionResponse, error)
	findPromotionByCodeFn      func(ctx context.Context, code string) (*PromotionForApply, error)
	initPromotionCountersFn    func(ctx context.Context, promoID int64) error
	promotionUsageExistsFn     func(ctx context.Context, bookingID int64) (bool, error)
	applyDiscountToBookingFn   func(ctx context.Context, bookingID, discount, newFinal int64) error
	incrementPromotionUsedFn   func(ctx context.Context, promoID int64) (int64, error)
	insertPromotionUsageFn     func(ctx context.Context, promoID, userID, bookingID int64, usedAt time.Time) error
	userExistsFn               func(ctx context.Context, userID int64) (bool, error)
	userPromotionExistsFn      func(ctx context.Context, userID int64, normalizedCode string) (bool, error)
	insertUserPromotionFn      func(ctx context.Context, userID int64, normalizedCode string, savedAt time.Time) error
	listSavedPromoCodesFn      func(ctx context.Context, userID int64) ([]string, error)
	listPublishedNewsFn        func(ctx context.Context) ([]NewsPostResponse, error)
	listPublishedNewsByCatFn   func(ctx context.Context, category domain.NewsCategory) ([]NewsPostResponse, error)
	getPublishedNewsByIDFn     func(ctx context.Context, id int64) (*NewsPostResponse, error)
}

func (f *fakeRepo) record(op string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.callOrder = append(f.callOrder, op)
}

func (f *fakeRepo) ListMovieIDsByStatus(ctx context.Context, status *domain.MovieStatus, today string, limit, offset int) ([]int64, int64, error) {
	if f.listMovieIDsByStatusFn != nil {
		return f.listMovieIDsByStatusFn(ctx, status, today, limit, offset)
	}
	return []int64{}, 0, nil
}
func (f *fakeRepo) ListMovieIDsSortedByDuration(ctx context.Context, desc bool, limit, offset int) ([]int64, int64, error) {
	if f.listMovieIDsSortedFn != nil {
		return f.listMovieIDsSortedFn(ctx, desc, limit, offset)
	}
	return []int64{}, 0, nil
}
func (f *fakeRepo) ListMovieIDsByType(ctx context.Context, movieType domain.MovieType, limit, offset int) ([]int64, int64, error) {
	if f.listMovieIDsByTypeFn != nil {
		return f.listMovieIDsByTypeFn(ctx, movieType, limit, offset)
	}
	return []int64{}, 0, nil
}
func (f *fakeRepo) SearchMovieIDs(ctx context.Context, filter MovieSearchFilter, limit, offset int) ([]int64, int64, error) {
	if f.searchMovieIDsFn != nil {
		return f.searchMovieIDsFn(ctx, filter, limit, offset)
	}
	return []int64{}, 0, nil
}
func (f *fakeRepo) HydrateMoviesByIDs(ctx context.Context, ids []int64, today string) ([]MovieResponseDTO, error) {
	if f.hydrateMoviesByIDsFn != nil {
		return f.hydrateMoviesByIDsFn(ctx, ids, today)
	}
	return []MovieResponseDTO{}, nil
}
func (f *fakeRepo) MovieExists(ctx context.Context, id int64) (bool, error) {
	if f.movieExistsFn != nil {
		return f.movieExistsFn(ctx, id)
	}
	return true, nil
}
func (f *fakeRepo) ListGenres(ctx context.Context) ([]GenreResponse, error) {
	if f.listGenresFn != nil {
		return f.listGenresFn(ctx)
	}
	return []GenreResponse{}, nil
}
func (f *fakeRepo) GetGenreByID(ctx context.Context, id int32) (*GenreResponse, error) {
	if f.getGenreByIDFn != nil {
		return f.getGenreByIDFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeRepo) ListCinemas(ctx context.Context) ([]CinemaResponse, error) {
	if f.listCinemasFn != nil {
		return f.listCinemasFn(ctx)
	}
	return []CinemaResponse{}, nil
}
func (f *fakeRepo) GetCinemaByID(ctx context.Context, id int64) (*CinemaResponse, error) {
	if f.getCinemaByIDFn != nil {
		return f.getCinemaByIDFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeRepo) ListCinemasByCity(ctx context.Context, city string) ([]CinemaResponse, error) {
	if f.listCinemasByCityFn != nil {
		return f.listCinemasByCityFn(ctx, city)
	}
	return []CinemaResponse{}, nil
}
func (f *fakeRepo) ListNearbyCinemas(ctx context.Context, lat, lng float64) ([]CinemaNearbyRow, error) {
	if f.listNearbyCinemasFn != nil {
		return f.listNearbyCinemasFn(ctx, lat, lng)
	}
	return []CinemaNearbyRow{}, nil
}
func (f *fakeRepo) CountRoomsByCinema(ctx context.Context) (map[int64]int, error) {
	if f.countRoomsByCinemaFn != nil {
		return f.countRoomsByCinemaFn(ctx)
	}
	return map[int64]int{}, nil
}
func (f *fakeRepo) CountRoomsForCinema(ctx context.Context, cinemaID int64) (int, error) {
	if f.countRoomsForCinemaFn != nil {
		return f.countRoomsForCinemaFn(ctx, cinemaID)
	}
	return 0, nil
}
func (f *fakeRepo) GetShowtimeByID(ctx context.Context, id int64) (*ShowtimeRecord, error) {
	if f.getShowtimeByIDFn != nil {
		return f.getShowtimeByIDFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeRepo) ListShowtimesByMovieAndWindow(ctx context.Context, movieID int64, start, end time.Time) ([]ShowtimeRecord, error) {
	if f.listShowtimesByMovieFn != nil {
		return f.listShowtimesByMovieFn(ctx, movieID, start, end)
	}
	return []ShowtimeRecord{}, nil
}
func (f *fakeRepo) ListShowtimesByCinemaAndWindow(ctx context.Context, cinemaID int64, start, end time.Time) ([]ShowtimeRecord, error) {
	if f.listShowtimesByCinemaFn != nil {
		return f.listShowtimesByCinemaFn(ctx, cinemaID, start, end)
	}
	return []ShowtimeRecord{}, nil
}
func (f *fakeRepo) ListShowtimeStartTimesByMovie(ctx context.Context, movieID int64, now time.Time) ([]time.Time, error) {
	if f.listShowtimeStartTimesFn != nil {
		return f.listShowtimeStartTimesFn(ctx, movieID, now)
	}
	return []time.Time{}, nil
}
func (f *fakeRepo) ListActiveConcessions(ctx context.Context) ([]ConcessionResponse, error) {
	if f.listActiveConcessionsFn != nil {
		return f.listActiveConcessionsFn(ctx)
	}
	return []ConcessionResponse{}, nil
}
func (f *fakeRepo) FindBookingForUpdate(ctx context.Context, bookingID int64) (*BookingForUpdate, error) {
	f.record("lock_booking")
	if f.findBookingForUpdateFn != nil {
		return f.findBookingForUpdateFn(ctx, bookingID)
	}
	return nil, nil
}
func (f *fakeRepo) FindConcessionForUpdate(ctx context.Context, concessionID int64) (*ConcessionForUpdate, error) {
	f.record("lock_concession")
	if f.findConcessionForUpdateFn != nil {
		return f.findConcessionForUpdateFn(ctx, concessionID)
	}
	return nil, nil
}
func (f *fakeRepo) DecrementConcessionStock(ctx context.Context, concessionID int64, quantity int) error {
	f.record("dec_stock")
	if f.decrementConcessionStockFn != nil {
		return f.decrementConcessionStockFn(ctx, concessionID, quantity)
	}
	return nil
}
func (f *fakeRepo) IncrementConcessionStock(_ context.Context, _ int64, _ int) error {
	f.record("inc_stock")
	return nil
}
func (f *fakeRepo) ListBookingConcessions(_ context.Context, _ int64) ([]BookingConcessionRow, error) {
	return nil, nil
}
func (f *fakeRepo) DeleteBookingConcessions(_ context.Context, _ int64) error {
	return nil
}
func (f *fakeRepo) SetBookingFoodAndFinal(ctx context.Context, bookingID, subtotalFood, finalAmount int64) error {
	f.record("set_food")
	if f.setBookingFoodAndFinalFn != nil {
		return f.setBookingFoodAndFinalFn(ctx, bookingID, subtotalFood, finalAmount)
	}
	return nil
}
func (f *fakeRepo) FailPendingPaymentsByBookingID(_ context.Context, _ int64, _ time.Time) error {
	return nil
}
func (f *fakeRepo) InsertBookingConcession(ctx context.Context, bookingID, concessionID int64, quantity int, unitPrice int64) error {
	f.record("insert_bc")
	if f.insertBookingConcessionFn != nil {
		return f.insertBookingConcessionFn(ctx, bookingID, concessionID, quantity, unitPrice)
	}
	return nil
}
func (f *fakeRepo) AddBookingFoodAmount(ctx context.Context, bookingID, addedAmount int64) error {
	f.record("add_food")
	if f.addBookingFoodAmountFn != nil {
		return f.addBookingFoodAmountFn(ctx, bookingID, addedAmount)
	}
	return nil
}
func (f *fakeRepo) ListReviewsByMovie(ctx context.Context, movieID int64) ([]ReviewResponse, error) {
	if f.listReviewsByMovieFn != nil {
		return f.listReviewsByMovieFn(ctx, movieID)
	}
	return []ReviewResponse{}, nil
}
func (f *fakeRepo) ReviewExists(ctx context.Context, userID, movieID int64) (bool, error) {
	if f.reviewExistsFn != nil {
		return f.reviewExistsFn(ctx, userID, movieID)
	}
	return false, nil
}
func (f *fakeRepo) HasPurchasedMovie(ctx context.Context, userID, movieID int64) (bool, error) {
	if f.hasPurchasedMovieFn != nil {
		return f.hasPurchasedMovieFn(ctx, userID, movieID)
	}
	return true, nil
}
func (f *fakeRepo) HasCheckedInMovie(ctx context.Context, userID, movieID int64) (bool, error) {
	if f.hasCheckedInMovieFn != nil {
		return f.hasCheckedInMovieFn(ctx, userID, movieID)
	}
	return true, nil
}
func (f *fakeRepo) FindUserSummary(ctx context.Context, userID int64) (*UserSummary, error) {
	if f.findUserSummaryFn != nil {
		return f.findUserSummaryFn(ctx, userID)
	}
	return &UserSummary{ID: userID, FullName: "Test User"}, nil
}
func (f *fakeRepo) InsertReview(ctx context.Context, userID, movieID int64, rating int, comment string, createdAt time.Time) (int64, error) {
	if f.insertReviewFn != nil {
		return f.insertReviewFn(ctx, userID, movieID, rating, comment, createdAt)
	}
	return 101, nil
}
func (f *fakeRepo) ListPublicPromotions(ctx context.Context, now time.Time) ([]PromotionResponse, error) {
	if f.listPublicPromotionsFn != nil {
		return f.listPublicPromotionsFn(ctx, now)
	}
	return []PromotionResponse{}, nil
}
func (f *fakeRepo) FindPromotionByCode(ctx context.Context, code string) (*PromotionForApply, error) {
	f.record("find_promo")
	if f.findPromotionByCodeFn != nil {
		return f.findPromotionByCodeFn(ctx, code)
	}
	return nil, nil
}
func (f *fakeRepo) InitPromotionCountersIfNull(ctx context.Context, promoID int64) error {
	f.record("init_promo_counters")
	if f.initPromotionCountersFn != nil {
		return f.initPromotionCountersFn(ctx, promoID)
	}
	return nil
}
func (f *fakeRepo) PromotionUsageExistsForBooking(ctx context.Context, bookingID int64) (bool, error) {
	if f.promotionUsageExistsFn != nil {
		return f.promotionUsageExistsFn(ctx, bookingID)
	}
	return false, nil
}
func (f *fakeRepo) ApplyDiscountToBooking(ctx context.Context, bookingID, discount, newFinal int64) error {
	if f.applyDiscountToBookingFn != nil {
		return f.applyDiscountToBookingFn(ctx, bookingID, discount, newFinal)
	}
	return nil
}
func (f *fakeRepo) IncrementPromotionUsedCount(ctx context.Context, promoID int64) (int64, error) {
	if f.incrementPromotionUsedFn != nil {
		return f.incrementPromotionUsedFn(ctx, promoID)
	}
	return 1, nil
}
func (f *fakeRepo) InsertPromotionUsage(ctx context.Context, promoID, userID, bookingID int64, usedAt time.Time) error {
	if f.insertPromotionUsageFn != nil {
		return f.insertPromotionUsageFn(ctx, promoID, userID, bookingID, usedAt)
	}
	return nil
}
func (f *fakeRepo) UserExists(ctx context.Context, userID int64) (bool, error) {
	if f.userExistsFn != nil {
		return f.userExistsFn(ctx, userID)
	}
	return true, nil
}
func (f *fakeRepo) UserPromotionExists(ctx context.Context, userID int64, normalizedCode string) (bool, error) {
	if f.userPromotionExistsFn != nil {
		return f.userPromotionExistsFn(ctx, userID, normalizedCode)
	}
	return false, nil
}
func (f *fakeRepo) InsertUserPromotion(ctx context.Context, userID int64, normalizedCode string, savedAt time.Time) error {
	if f.insertUserPromotionFn != nil {
		return f.insertUserPromotionFn(ctx, userID, normalizedCode, savedAt)
	}
	return nil
}
func (f *fakeRepo) ListSavedPromoCodes(ctx context.Context, userID int64) ([]string, error) {
	if f.listSavedPromoCodesFn != nil {
		return f.listSavedPromoCodesFn(ctx, userID)
	}
	return []string{}, nil
}
func (f *fakeRepo) ListPublishedNews(ctx context.Context) ([]NewsPostResponse, error) {
	if f.listPublishedNewsFn != nil {
		return f.listPublishedNewsFn(ctx)
	}
	return []NewsPostResponse{}, nil
}
func (f *fakeRepo) ListPublishedNewsByCategory(ctx context.Context, category domain.NewsCategory) ([]NewsPostResponse, error) {
	if f.listPublishedNewsByCatFn != nil {
		return f.listPublishedNewsByCatFn(ctx, category)
	}
	return []NewsPostResponse{}, nil
}
func (f *fakeRepo) GetPublishedNewsByID(ctx context.Context, id int64) (*NewsPostResponse, error) {
	if f.getPublishedNewsByIDFn != nil {
		return f.getPublishedNewsByIDFn(ctx, id)
	}
	return nil, nil
}

func newMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock, func() { _ = db.Close() }
}

func TestMoviesCacheHitMissCloneSafetyAndConcurrency(t *testing.T) {
	repo := &fakeRepo{}
	calls := 0
	var mu sync.Mutex
	repo.listMovieIDsByStatusFn = func(ctx context.Context, status *domain.MovieStatus, today string, limit, offset int) ([]int64, int64, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		return []int64{1}, 1, nil
	}
	repo.hydrateMoviesByIDsFn = func(ctx context.Context, ids []int64, today string) ([]MovieResponseDTO, error) {
		return []MovieResponseDTO{{
			ID:         1,
			Title:      "Original",
			Status:     "COMING_SOON",
			GenreIDs:   []int32{10},
			GenreNames: []string{"Action"},
			ActorIDs:   []int64{20},
			ActorNames: []string{"Lead"},
		}}, nil
	}

	cm := cache.NewManager()
	svc := NewService(nil, repo, cm, WithClock(func() time.Time {
		return time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	}))

	// Miss via GetComingSoonMovies, then mutate returned DTO thoroughly.
	p1, err := svc.GetComingSoonMovies(context.Background(), -1, 500)
	if err != nil {
		t.Fatalf("GetComingSoonMovies: %v", err)
	}
	if p1.PageNo != 0 || p1.PageSize != 100 || len(p1.Content) != 1 {
		t.Fatalf("unexpected page clamp: %+v", p1)
	}
	p1.Content[0].Title = "CORRUPTED"
	p1.Content[0].GenreIDs[0] = 999
	p1.Content[0].ActorNames[0] = "MUTATED"

	// Hit via GetMovies(COMING_SOON, 0, 100) shares exact key and must stay uncorrupted.
	cs := domain.MovieStatusComingSoon
	p2, err := svc.GetMovies(context.Background(), &cs, 0, 100)
	if err != nil {
		t.Fatalf("GetMovies cache hit: %v", err)
	}
	if p2.Content[0].Title != "Original" || p2.Content[0].GenreIDs[0] != 10 || p2.Content[0].ActorNames[0] != "Lead" {
		t.Fatalf("cache entry corrupted: %+v", p2.Content[0])
	}
	if calls != 1 {
		t.Fatalf("expected 1 repo call, got %d", calls)
	}

	stats := cm.Stats()[cache.CacheMovies]
	if stats.Misses != 1 || stats.Hits != 1 {
		t.Fatalf("unexpected cache stats: %+v", stats)
	}

	// Concurrent reads + mutations under -race.
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			got, err := svc.GetMovies(context.Background(), &cs, 0, 100)
			if err != nil || got.Content[0].Title != "Original" {
				t.Errorf("goroutine %d saw bad cached movie: %+v err=%v", i, got, err)
			}
			got.Content[0].GenreNames[0] = "race-write"
		}(i)
	}
	wg.Wait()
}

func TestShowtimesPastDateWindowAndDatesDedup(t *testing.T) {
	now := time.Date(2026, 12, 26, 14, 30, 0, 0, time.Local)
	repo := &fakeRepo{}
	movieQueries := 0
	var gotStart, gotEnd time.Time
	repo.listShowtimesByMovieFn = func(ctx context.Context, movieID int64, start, end time.Time) ([]ShowtimeRecord, error) {
		movieQueries++
		gotStart, gotEnd = start, end
		cancelled := domain.ShowtimeStatusCancelled
		return []ShowtimeRecord{
			{ID: 1, MovieID: 5, RoomID: 11, StartTime: now.Add(time.Hour), EndTime: now.Add(3 * time.Hour), BasePrice: 90000},
			{ID: 2, MovieID: 5, RoomID: 11, StartTime: now, EndTime: now.Add(2 * time.Hour), BasePrice: 90000},                        // ONGOING -> excluded
			{ID: 3, MovieID: 5, RoomID: 11, StartTime: now.Add(time.Hour), EndTime: now.Add(3 * time.Hour), StoredStatus: &cancelled}, // CANCELLED -> excluded
		}, nil
	}
	repo.listShowtimeStartTimesFn = func(ctx context.Context, movieID int64, n time.Time) ([]time.Time, error) {
		return []time.Time{
			time.Date(2026, 12, 28, 19, 0, 0, 0, time.Local),
			time.Date(2026, 12, 26, 20, 0, 0, 0, time.Local),
			time.Date(2026, 12, 28, 10, 0, 0, 0, time.Local),
		}, nil
	}

	svc := NewService(nil, repo, nil, WithClock(func() time.Time { return now }))

	// Past date returns [] with ZERO DB query.
	past, err := svc.GetShowtimesByMovieAndDate(context.Background(), 5, now.AddDate(0, 0, -1))
	if err != nil || past == nil || len(past) != 0 || movieQueries != 0 {
		t.Fatalf("past date = (%v, %v), queries=%d", past, err, movieQueries)
	}

	// Today uses start=now, end=tomorrow 00:00:00, filters SCHEDULED only, sets screen_id=room_id.
	todayResp, err := svc.GetShowtimesByMovieAndDate(context.Background(), 5, now)
	if err != nil || len(todayResp) != 1 || todayResp[0].ID != 1 || todayResp[0].ScreenID != 11 {
		t.Fatalf("today showtimes = (%+v, %v)", todayResp, err)
	}
	wantEnd := time.Date(2026, 12, 27, 0, 0, 0, 0, time.Local)
	if !gotStart.Equal(now) || !gotEnd.Equal(wantEnd) {
		t.Fatalf("window = [%v, %v), want [%v, %v)", gotStart, gotEnd, now, wantEnd)
	}

	// Dates are distinct & sorted ascending.
	dates, err := svc.GetShowtimeDatesByMovie(context.Background(), 5)
	if err != nil || !reflect.DeepEqual(dates, []string{"2026-12-26", "2026-12-28"}) {
		t.Fatalf("dates = (%v, %v)", dates, err)
	}
}

func TestAddComboToBookingLockOrderAndRollback(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)

	t.Run("happy path commits with authoritative price and booking->concession lock order", func(t *testing.T) {
		db, mock, cleanup := newMockDB(t)
		defer cleanup()
		mock.ExpectBegin()
		mock.ExpectCommit()

		var gotUnitPrice, gotAdded int64
		repo := &fakeRepo{
			findBookingForUpdateFn: func(ctx context.Context, bookingID int64) (*BookingForUpdate, error) {
				return &BookingForUpdate{
					ID:        bookingID,
					UserID:    sql.NullInt64{Int64: 10, Valid: true},
					Status:    sql.NullString{String: "PENDING", Valid: true},
					ExpiresAt: sql.NullTime{Time: now.Add(5 * time.Minute), Valid: true},
				}, nil
			},
			findConcessionForUpdateFn: func(ctx context.Context, concessionID int64) (*ConcessionForUpdate, error) {
				return &ConcessionForUpdate{
					ID:       concessionID,
					Name:     "Couple Combo",
					Price:    99000,
					IsActive: boolPtr(true),
					Stock:    sql.NullInt64{Int64: 3, Valid: true},
				}, nil
			},
			insertBookingConcessionFn: func(ctx context.Context, bookingID, concessionID int64, quantity int, unitPrice int64) error {
				gotUnitPrice = unitPrice
				return nil
			},
			setBookingFoodAndFinalFn: func(ctx context.Context, bookingID, subtotalFood, finalAmount int64) error {
				gotAdded = subtotalFood
				return nil
			},
		}

		svc := NewService(db, repo, nil, WithClock(func() time.Time { return now }))
		if err := svc.AddComboToBooking(context.Background(), 1, 10, 2, 3); err != nil {
			t.Fatalf("AddComboToBooking failed: %v", err)
		}
		wantOrder := []string{"lock_booking", "lock_concession", "dec_stock", "insert_bc", "set_food"}
		if !reflect.DeepEqual(repo.callOrder, wantOrder) {
			t.Fatalf("callOrder = %v, want %v", repo.callOrder, wantOrder)
		}
		if gotUnitPrice != 99000 || gotAdded != 297000 {
			t.Fatalf("unitPrice=%d added=%d", gotUnitPrice, gotAdded)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("mock expectations: %v", err)
		}
	})

	t.Run("quantity > 50 fails before tx", func(t *testing.T) {
		svc := NewService(nil, &fakeRepo{}, nil)
		err := svc.AddComboToBooking(context.Background(), 1, 10, 2, 51)
		var biz *domain.BusinessException
		if !errors.As(err, &biz) || biz.Message != "Combo quantity exceeds maximum allowed per request" {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("IDOR, expiry, status, inactive, and stock rollback", func(t *testing.T) {
		cases := []struct {
			name     string
			booking  *BookingForUpdate
			combo    *ConcessionForUpdate
			wantType any
		}{
			{
				name:     "IDOR 403",
				booking:  &BookingForUpdate{ID: 1, UserID: sql.NullInt64{Int64: 99, Valid: true}, Status: sql.NullString{String: "PENDING", Valid: true}, ExpiresAt: sql.NullTime{Time: now.Add(time.Minute), Valid: true}},
				wantType: &domain.ForbiddenException{},
			},
			{
				name:     "non-modifiable status 400",
				booking:  &BookingForUpdate{ID: 1, UserID: sql.NullInt64{Int64: 10, Valid: true}, Status: sql.NullString{String: "PAID", Valid: true}},
				wantType: &domain.BusinessException{},
			},
			{
				name:     "expiresAt == now 400",
				booking:  &BookingForUpdate{ID: 1, UserID: sql.NullInt64{Int64: 10, Valid: true}, Status: sql.NullString{String: "CONFIRMED", Valid: true}, ExpiresAt: sql.NullTime{Time: now, Valid: true}},
				wantType: &domain.BusinessException{},
			},
			{
				name:     "inactive combo 400",
				booking:  &BookingForUpdate{ID: 1, UserID: sql.NullInt64{Int64: 10, Valid: true}, Status: sql.NullString{String: "PENDING", Valid: true}, ExpiresAt: sql.NullTime{Time: now.Add(time.Minute), Valid: true}},
				combo:    &ConcessionForUpdate{ID: 2, Name: "Old", Price: 10000, IsActive: boolPtr(false), Stock: sql.NullInt64{Int64: 5, Valid: true}},
				wantType: &domain.BusinessException{},
			},
			{
				name:     "insufficient stock 400",
				booking:  &BookingForUpdate{ID: 1, UserID: sql.NullInt64{Int64: 10, Valid: true}, Status: sql.NullString{String: "PENDING", Valid: true}, ExpiresAt: sql.NullTime{Time: now.Add(time.Minute), Valid: true}},
				combo:    &ConcessionForUpdate{ID: 2, Name: "Pop", Price: 10000, IsActive: boolPtr(true), Stock: sql.NullInt64{Int64: 1, Valid: true}},
				wantType: &domain.BusinessException{},
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				db, mock, cleanup := newMockDB(t)
				defer cleanup()
				mock.ExpectBegin()
				mock.ExpectRollback()
				repo := &fakeRepo{
					findBookingForUpdateFn:    func(ctx context.Context, bookingID int64) (*BookingForUpdate, error) { return tc.booking, nil },
					findConcessionForUpdateFn: func(ctx context.Context, concessionID int64) (*ConcessionForUpdate, error) { return tc.combo, nil },
				}
				svc := NewService(db, repo, nil, WithClock(func() time.Time { return now }))
				err := svc.AddComboToBooking(context.Background(), 1, 10, 2, 2)
				if err == nil || reflect.TypeOf(err) != reflect.TypeOf(tc.wantType) {
					t.Fatalf("got %T (%v), want %T", err, err, tc.wantType)
				}
				if err := mock.ExpectationsWereMet(); err != nil {
					t.Fatalf("mock expectations: %v", err)
				}
			})
		}
	})
}

func TestCreateReviewRulesAndRace1062(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)

	t.Run("happy path returns IsSpoiler nil and user summary", func(t *testing.T) {
		db, mock, cleanup := newMockDB(t)
		defer cleanup()
		mock.ExpectBegin()
		mock.ExpectCommit()

		repo := &fakeRepo{
			findUserSummaryFn: func(ctx context.Context, userID int64) (*UserSummary, error) {
				return &UserSummary{ID: userID, FullName: "Minh", AvatarURL: strPtr("https://img/m.png")}, nil
			},
		}
		svc := NewService(db, repo, nil, WithClock(func() time.Time { return now }))
		resp, err := svc.CreateReview(context.Background(), 7, 3, 5, "Awesome")
		if err != nil {
			t.Fatalf("CreateReview: %v", err)
		}
		if resp.IsSpoiler != nil || resp.UserName == nil || *resp.UserName != "Minh" || resp.CreatedAt == nil {
			t.Fatalf("unexpected review response: %+v", resp)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("mock expectations: %v", err)
		}
	})

	t.Run("duplicate precheck 409, concurrent 1062 409, unpurchased 403", func(t *testing.T) {
		cases := []struct {
			name     string
			repo     *fakeRepo
			wantType any
		}{
			{"duplicate precheck", &fakeRepo{reviewExistsFn: func(context.Context, int64, int64) (bool, error) { return true, nil }}, &domain.ConflictException{}},
			{"unpurchased", &fakeRepo{hasPurchasedMovieFn: func(context.Context, int64, int64) (bool, error) { return false, nil }}, &domain.ForbiddenException{}},
			{"purchased_not_checked_in", &fakeRepo{hasCheckedInMovieFn: func(context.Context, int64, int64) (bool, error) { return false, nil }}, &domain.ForbiddenException{}},
			{"concurrent 1062", &fakeRepo{insertReviewFn: func(context.Context, int64, int64, int, string, time.Time) (int64, error) {
				return 0, &mysql.MySQLError{Number: 1062, Message: "Duplicate entry for key 'reviews.uq_user_movie'"}
			}}, &domain.ConflictException{}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				db, mock, cleanup := newMockDB(t)
				defer cleanup()
				mock.ExpectBegin()
				mock.ExpectRollback()
				svc := NewService(db, tc.repo, nil, WithClock(func() time.Time { return now }))
				_, err := svc.CreateReview(context.Background(), 7, 3, 5, "Great")
				if reflect.TypeOf(err) != reflect.TypeOf(tc.wantType) {
					t.Fatalf("got %T (%v), want %T", err, err, tc.wantType)
				}
				if err := mock.ExpectationsWereMet(); err != nil {
					t.Fatalf("mock expectations: %v", err)
				}
			})
		}
	})
}

func TestApplyAndSavePromotionSecurityAndRaces(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)

	t.Run("IDOR checked BEFORE promo lookup (no promo-code probing)", func(t *testing.T) {
		db, mock, cleanup := newMockDB(t)
		defer cleanup()
		mock.ExpectBegin()
		mock.ExpectRollback()

		repo := &fakeRepo{
			findBookingForUpdateFn: func(ctx context.Context, bookingID int64) (*BookingForUpdate, error) {
				return &BookingForUpdate{ID: bookingID, UserID: sql.NullInt64{Int64: 99, Valid: true}}, nil
			},
		}
		svc := NewService(db, repo, nil, WithClock(func() time.Time { return now }))
		_, err := svc.ApplyPromotion(context.Background(), 1, 10, "SECRET_CODE")
		var fErr *domain.ForbiddenException
		if !errors.As(err, &fErr) {
			t.Fatalf("expected 403 ForbiddenException, got %T (%v)", err, err)
		}
		for _, op := range repo.callOrder {
			if op == "find_promo" {
				t.Fatalf("find_promo must NOT run before IDOR check; callOrder=%v", repo.callOrder)
			}
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("mock expectations: %v", err)
		}
	})

	t.Run("initializes NULL promo counters and commits HALF_UP discount", func(t *testing.T) {
		db, mock, cleanup := newMockDB(t)
		defer cleanup()
		mock.ExpectBegin()
		mock.ExpectCommit()

		initCalled := false
		var savedDiscount, savedFinal int64
		repo := &fakeRepo{
			findBookingForUpdateFn: func(ctx context.Context, bookingID int64) (*BookingForUpdate, error) {
				return &BookingForUpdate{
					ID:          bookingID,
					UserID:      sql.NullInt64{Int64: 10, Valid: true},
					Status:      sql.NullString{String: "PENDING", Valid: true},
					ExpiresAt:   sql.NullTime{Time: now.Add(time.Hour), Valid: true},
					FinalAmount: nullDecimalInt64{Int64: 100010, Valid: true},
				}, nil
			},
			findPromotionByCodeFn: func(ctx context.Context, code string) (*PromotionForApply, error) {
				return &PromotionForApply{
					ID:            5,
					Code:          "HALFUP5",
					DiscountType:  domain.DiscountTypePercent,
					DiscountValue: 5,
					StartTime:     now.Add(-time.Hour),
					EndTime:       now.Add(time.Hour),
					IsActive:      boolPtr(true),
					// Version and UsedCount intentionally invalid (NULL)
				}, nil
			},
			initPromotionCountersFn: func(ctx context.Context, promoID int64) error {
				initCalled = true
				return nil
			},
			applyDiscountToBookingFn: func(ctx context.Context, bookingID, discount, newFinal int64) error {
				savedDiscount, savedFinal = discount, newFinal
				return nil
			},
		}

		svc := NewService(db, repo, nil, WithClock(func() time.Time { return now }))
		resp, err := svc.ApplyPromotion(context.Background(), 1, 10, " halfup5 ")
		if err != nil {
			t.Fatalf("ApplyPromotion: %v", err)
		}
		if !initCalled {
			t.Fatal("expected InitPromotionCountersIfNull to be called")
		}
		if savedDiscount != 5001 || savedFinal != 95009 || resp.DiscountAmount != 5001 || resp.FinalAmount != 95009 {
			t.Fatalf("unexpected discount result: saved=(%d,%d) resp=%+v", savedDiscount, savedFinal, resp)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("mock expectations: %v", err)
		}
	})

	t.Run("rowsAffected == 0 and uq_promotion_usage_booking 1062 rollback with 400", func(t *testing.T) {
		validBooking := &BookingForUpdate{
			ID: 1, UserID: sql.NullInt64{Int64: 10, Valid: true},
			Status:      sql.NullString{String: "PENDING", Valid: true},
			ExpiresAt:   sql.NullTime{Time: now.Add(time.Hour), Valid: true},
			FinalAmount: nullDecimalInt64{Int64: 100000, Valid: true},
		}
		validPromo := &PromotionForApply{
			ID: 5, Code: "SAVE10", DiscountType: domain.DiscountTypeFixedAmount, DiscountValue: 10000,
			Version: sql.NullInt64{Int64: 1, Valid: true}, UsedCount: sql.NullInt64{Int64: 0, Valid: true},
			StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour), IsActive: boolPtr(true),
		}
		for _, tc := range []struct {
			name    string
			incFn   func(context.Context, int64) (int64, error)
			insFn   func(context.Context, int64, int64, int64, time.Time) error
			wantMsg string
		}{
			{
				name:    "atomic limit race",
				incFn:   func(context.Context, int64) (int64, error) { return 0, nil },
				wantMsg: "Promotion usage limit reached",
			},
			{
				name: "duplicate usage race 1062",
				insFn: func(context.Context, int64, int64, int64, time.Time) error {
					return &mysql.MySQLError{Number: 1062, Message: "Duplicate entry '1' for key 'promotion_usages.uq_promotion_usage_booking'"}
				},
				wantMsg: "Promotion has already been applied to this booking",
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				db, mock, cleanup := newMockDB(t)
				defer cleanup()
				mock.ExpectBegin()
				mock.ExpectRollback()
				repo := &fakeRepo{
					findBookingForUpdateFn:   func(context.Context, int64) (*BookingForUpdate, error) { return validBooking, nil },
					findPromotionByCodeFn:    func(context.Context, string) (*PromotionForApply, error) { return validPromo, nil },
					incrementPromotionUsedFn: tc.incFn,
					insertPromotionUsageFn:   tc.insFn,
				}
				svc := NewService(db, repo, nil, WithClock(func() time.Time { return now }))
				_, err := svc.ApplyPromotion(context.Background(), 1, 10, "SAVE10")
				var biz *domain.BusinessException
				if !errors.As(err, &biz) || biz.Message != tc.wantMsg {
					t.Fatalf("got %T (%v), want BusinessException(%q)", err, err, tc.wantMsg)
				}
				if err := mock.ExpectationsWereMet(); err != nil {
					t.Fatalf("mock expectations: %v", err)
				}
			})
		}
	})

	t.Run("SaveUserPromotion normalizes, enforces 50-char limit, handles 1062 idempotently", func(t *testing.T) {
		var savedCode string
		repo := &fakeRepo{
			findPromotionByCodeFn: func(ctx context.Context, code string) (*PromotionForApply, error) {
				return &PromotionForApply{ID: 7, Code: code}, nil
			},
			insertUserPromotionFn: func(ctx context.Context, userID int64, normalizedCode string, savedAt time.Time) error {
				savedCode = normalizedCode
				return &mysql.MySQLError{Number: 1062, Message: "Duplicate entry for key 'user_promotions.uq_user_promo_code'"}
			},
		}
		svc := NewService(nil, repo, nil, WithClock(func() time.Time { return now }))
		if err := svc.SaveUserPromotion(context.Background(), 10, "  tet2026 "); err != nil {
			t.Fatalf("expected idempotent nil on 1062, got %v", err)
		}
		if savedCode != "TET2026" {
			t.Fatalf("savedCode = %q, want TET2026", savedCode)
		}
		tooLong := string(make([]byte, 51))
		if err := svc.SaveUserPromotion(context.Background(), 10, tooLong); err == nil {
			t.Fatal("expected error for >50 char promo code")
		}
	})
}

func TestNearbyCinemasRadiusFilterAndErrorStatusSanity(t *testing.T) {
	repo := &fakeRepo{
		listNearbyCinemasFn: func(ctx context.Context, lat, lng float64) ([]CinemaNearbyRow, error) {
			return []CinemaNearbyRow{
				{Cinema: CinemaResponse{ID: 1, Name: "Close"}, Distance: 1.5},
				{Cinema: CinemaResponse{ID: 2, Name: "Far"}, Distance: 12.0},
			}, nil
		},
		countRoomsByCinemaFn: func(ctx context.Context) (map[int64]int, error) {
			return map[int64]int{1: 4}, nil
		},
	}
	svc := NewService(nil, repo, nil)
	radius := 5.0
	res, err := svc.GetNearbyCinemas(context.Background(), 21.0, 105.8, &radius)
	if err != nil || len(res) != 1 || res[0].ID != 1 || res[0].RoomCount != 4 {
		t.Fatalf("GetNearbyCinemas = (%+v, %v)", res, err)
	}
	// Ensure httpx.PageResponse compile-time check matches expectation.
	_ = httpx.NewPageResponse([]MovieResponseDTO{}, 0, 10, 0)
	_ = http.StatusOK
}

func TestGetMoviesPaginationOverflowReturnsEmptyPage(t *testing.T) {
	called := false
	repo := &fakeRepo{
		listMovieIDsByStatusFn: func(_ context.Context, _ *domain.MovieStatus, _ string, _, _ int) ([]int64, int64, error) {
			called = true
			return nil, 0, errors.New("should not query DB on offset overflow")
		},
	}
	svc := NewService(nil, repo, nil)
	page, err := svc.GetMovies(context.Background(), nil, math.MaxInt, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if called {
		t.Fatal("expected DB query skipped on pagination offset overflow")
	}
	if len(page.Content) != 0 || page.TotalElements != 0 || page.PageSize != 10 {
		t.Fatalf("unexpected page response: %+v", page)
	}
	if _, err := svc.GetMoviesSortedByDuration(context.Background(), "desc", math.MaxInt, 10); err != nil {
		t.Fatalf("GetMoviesSortedByDuration overflow error: %v", err)
	}
	if _, err := svc.GetMoviesByType(context.Background(), domain.MovieTypeDocumentary, math.MaxInt, 10); err != nil {
		t.Fatalf("GetMoviesByType overflow error: %v", err)
	}
	if _, err := svc.SearchMovies(context.Background(), MovieSearchFilter{}, math.MaxInt, 10); err != nil {
		t.Fatalf("SearchMovies overflow error: %v", err)
	}
}
