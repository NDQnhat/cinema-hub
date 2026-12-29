package catalog

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

// ServiceOption configures optional Service behavior (primarily deterministic clocks in tests).
type ServiceOption func(*Service)

// WithClock overrides the clock used for dynamic statuses, expiry windows, and timestamps.
func WithClock(now func() time.Time) ServiceOption {
	return func(s *Service) {
		if now != nil {
			s.now = now
		}
	}
}

// Service implements Wave 1 catalog, content, and client action business logic.
type Service struct {
	db    *sql.DB
	repo  Repository
	cache *cache.Manager
	now   func() time.Time
}

// NewService constructs a Service instance. cacheMgr may be nil to disable caching.
func NewService(db *sql.DB, repo Repository, cacheMgr *cache.Manager, opts ...ServiceOption) *Service {
	s := &Service{
		db:    db,
		repo:  repo,
		cache: cacheMgr,
		now:   time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func (s *Service) todayStr() string {
	return formatLocalDate(s.now())
}

// GetMovies returns a paginated movie list optionally filtered by dynamic status, cached in CacheMovies.
func (s *Service) GetMovies(ctx context.Context, status *domain.MovieStatus, page, size int) (httpx.PageResponse[MovieResponseDTO], error) {
	safePage, safeSize := safePageRequest(page, size)
	statusKey := "ALL"
	if status != nil {
		statusKey = string(*status)
	}
	today := s.todayStr()
	cacheKey := cache.MovieListKey(statusKey, safePage, safeSize, "UNSORTED_"+today)
	if s.cache != nil {
		if cached, ok := s.cache.Get(cache.CacheMovies, cacheKey); ok {
			if pageResp, ok := cached.(httpx.PageResponse[MovieResponseDTO]); ok {
				return cloneMoviePage(pageResp), nil
			}
		}
	}

	if safePage > math.MaxInt/safeSize {
		return httpx.NewPageResponse([]MovieResponseDTO{}, safePage, safeSize, 0), nil
	}
	offset := safePage * safeSize
	ids, total, err := s.repo.ListMovieIDsByStatus(ctx, status, today, safeSize, offset)
	if err != nil {
		return httpx.PageResponse[MovieResponseDTO]{}, err
	}
	resp, err := s.buildMoviePage(ctx, ids, safePage, safeSize, total, today)
	if err != nil {
		return httpx.PageResponse[MovieResponseDTO]{}, err
	}

	if s.cache != nil {
		s.cache.Set(cache.CacheMovies, cacheKey, cloneMoviePage(resp))
	}
	return resp, nil
}

// GetComingSoonMovies delegates to GetMovies(COMING_SOON, ...).
func (s *Service) GetComingSoonMovies(ctx context.Context, page, size int) (httpx.PageResponse[MovieResponseDTO], error) {
	st := domain.MovieStatusComingSoon
	return s.GetMovies(ctx, &st, page, size)
}

// GetMovieByID returns a hydrated MovieResponseDTO or 404 ResourceNotFoundException.
func (s *Service) GetMovieByID(ctx context.Context, id int64) (MovieResponseDTO, error) {
	items, err := s.repo.HydrateMoviesByIDs(ctx, []int64{id}, s.todayStr())
	if err != nil {
		return MovieResponseDTO{}, err
	}
	if len(items) == 0 {
		return MovieResponseDTO{}, domain.NewResourceNotFoundException(fmt.Sprintf("Movie not found with id: %d", id))
	}
	return items[0], nil
}

// GetMoviesSortedByDuration sorts by duration_minutes DESC iff order equals "desc" (case-insensitive), else ASC.
func (s *Service) GetMoviesSortedByDuration(ctx context.Context, order string, page, size int) (httpx.PageResponse[MovieResponseDTO], error) {
	safePage, safeSize := safePageRequest(page, size)
	if safePage > math.MaxInt/safeSize {
		return httpx.NewPageResponse([]MovieResponseDTO{}, safePage, safeSize, 0), nil
	}
	desc := strings.EqualFold(order, "desc")
	ids, total, err := s.repo.ListMovieIDsSortedByDuration(ctx, desc, safeSize, safePage*safeSize)
	if err != nil {
		return httpx.PageResponse[MovieResponseDTO]{}, err
	}
	return s.buildMoviePage(ctx, ids, safePage, safeSize, total, s.todayStr())
}

// GetMoviesByType filters movies strictly by MovieType.
func (s *Service) GetMoviesByType(ctx context.Context, movieType domain.MovieType, page, size int) (httpx.PageResponse[MovieResponseDTO], error) {
	safePage, safeSize := safePageRequest(page, size)
	if safePage > math.MaxInt/safeSize {
		return httpx.NewPageResponse([]MovieResponseDTO{}, safePage, safeSize, 0), nil
	}
	ids, total, err := s.repo.ListMovieIDsByType(ctx, movieType, safeSize, safePage*safeSize)
	if err != nil {
		return httpx.PageResponse[MovieResponseDTO]{}, err
	}
	return s.buildMoviePage(ctx, ids, safePage, safeSize, total, s.todayStr())
}

// SearchMovies executes the dynamic MovieSpecification filter.
func (s *Service) SearchMovies(ctx context.Context, filter MovieSearchFilter, page, size int) (httpx.PageResponse[MovieResponseDTO], error) {
	safePage, safeSize := safePageRequest(page, size)
	if safePage > math.MaxInt/safeSize {
		return httpx.NewPageResponse([]MovieResponseDTO{}, safePage, safeSize, 0), nil
	}
	ids, total, err := s.repo.SearchMovieIDs(ctx, filter, safeSize, safePage*safeSize)
	if err != nil {
		return httpx.PageResponse[MovieResponseDTO]{}, err
	}
	return s.buildMoviePage(ctx, ids, safePage, safeSize, total, s.todayStr())
}

func (s *Service) buildMoviePage(
	ctx context.Context,
	ids []int64,
	page, size int,
	total int64,
	today string,
) (httpx.PageResponse[MovieResponseDTO], error) {
	if total == 0 || len(ids) == 0 {
		return httpx.NewPageResponse([]MovieResponseDTO{}, page, size, total), nil
	}
	items, err := s.repo.HydrateMoviesByIDs(ctx, ids, today)
	if err != nil {
		return httpx.PageResponse[MovieResponseDTO]{}, err
	}
	return httpx.NewPageResponse(items, page, size, total), nil
}

// GetAllGenres returns all movie genres.
func (s *Service) GetAllGenres(ctx context.Context) ([]GenreResponse, error) {
	items, err := s.repo.ListGenres(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []GenreResponse{}, nil
	}
	return items, nil
}

// GetGenreByID returns one genre or 404 ResourceNotFoundException.
func (s *Service) GetGenreByID(ctx context.Context, id int32) (GenreResponse, error) {
	g, err := s.repo.GetGenreByID(ctx, id)
	if err != nil {
		return GenreResponse{}, err
	}
	if g == nil {
		return GenreResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("Genre not found: %d", id))
	}
	return *g, nil
}

// GetAllCinemas returns all non-deleted cinemas with room counts (including inactive non-deleted rows).
func (s *Service) GetAllCinemas(ctx context.Context) ([]CinemaResponse, error) {
	cinemas, err := s.repo.ListCinemas(ctx)
	if err != nil {
		return nil, err
	}
	return s.attachRoomCounts(ctx, cinemas)
}

// GetCinemaByID returns one non-deleted cinema with room count or 404.
func (s *Service) GetCinemaByID(ctx context.Context, id int64) (CinemaResponse, error) {
	cinema, err := s.repo.GetCinemaByID(ctx, id)
	if err != nil {
		return CinemaResponse{}, err
	}
	if cinema == nil {
		return CinemaResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("Cinema not found: %d", id))
	}
	count, err := s.repo.CountRoomsForCinema(ctx, cinema.ID)
	if err != nil {
		return CinemaResponse{}, err
	}
	cinema.RoomCount = count
	return *cinema, nil
}

// GetCinemasByCity returns active non-deleted cinemas in city (case-insensitive).
func (s *Service) GetCinemasByCity(ctx context.Context, city string) ([]CinemaResponse, error) {
	cinemas, err := s.repo.ListCinemasByCity(ctx, city)
	if err != nil {
		return nil, err
	}
	return s.attachRoomCounts(ctx, cinemas)
}

// GetNearbyCinemas returns active non-deleted cinemas ordered by Haversine distance, optionally capped at radiusKm.
func (s *Service) GetNearbyCinemas(ctx context.Context, lat, lng float64, radiusKm *float64) ([]CinemaResponse, error) {
	rows, err := s.repo.ListNearbyCinemas(ctx, lat, lng)
	if err != nil {
		return nil, err
	}
	filtered := make([]CinemaResponse, 0, len(rows))
	for _, row := range rows {
		if radiusKm == nil || row.Distance <= *radiusKm {
			filtered = append(filtered, row.Cinema)
		}
	}
	return s.attachRoomCounts(ctx, filtered)
}

func (s *Service) attachRoomCounts(ctx context.Context, cinemas []CinemaResponse) ([]CinemaResponse, error) {
	if len(cinemas) == 0 {
		return []CinemaResponse{}, nil
	}
	counts, err := s.repo.CountRoomsByCinema(ctx)
	if err != nil {
		return nil, err
	}
	for i := range cinemas {
		cinemas[i].RoomCount = counts[cinemas[i].ID]
	}
	return cinemas, nil
}

// GetShowtimeByID returns a showtime with dynamically resolved status or 404.
func (s *Service) GetShowtimeByID(ctx context.Context, id int64) (ShowtimeResponse, error) {
	rec, err := s.repo.GetShowtimeByID(ctx, id)
	if err != nil {
		return ShowtimeResponse{}, err
	}
	if rec == nil {
		return ShowtimeResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("Showtime not found: %d", id))
	}
	return mapShowtimeResponse(*rec, s.now()), nil
}

// GetShowtimesByMovieAndDate returns SCHEDULED showtimes for movieID on date.
// Past dates return [] without issuing a DB query.
func (s *Service) GetShowtimesByMovieAndDate(ctx context.Context, movieID int64, date time.Time) ([]ShowtimeResponse, error) {
	now := s.now()
	start, end, isPast := resolveShowtimeWindow(date, now)
	if isPast {
		return []ShowtimeResponse{}, nil
	}
	recs, err := s.repo.ListShowtimesByMovieAndWindow(ctx, movieID, start, end)
	if err != nil {
		return nil, err
	}
	return filterScheduledShowtimes(recs, now), nil
}

// GetShowtimesByCinemaAndDate returns SCHEDULED showtimes for cinemaID on date.
// Past dates return [] without issuing a DB query.
func (s *Service) GetShowtimesByCinemaAndDate(ctx context.Context, cinemaID int64, date time.Time) ([]ShowtimeResponse, error) {
	now := s.now()
	start, end, isPast := resolveShowtimeWindow(date, now)
	if isPast {
		return []ShowtimeResponse{}, nil
	}
	recs, err := s.repo.ListShowtimesByCinemaAndWindow(ctx, cinemaID, start, end)
	if err != nil {
		return nil, err
	}
	return filterScheduledShowtimes(recs, now), nil
}

// GetShowtimeDatesByMovie returns distinct sorted YYYY-MM-DD strings with non-cancelled upcoming showtimes.
func (s *Service) GetShowtimeDatesByMovie(ctx context.Context, movieID int64) ([]string, error) {
	times, err := s.repo.ListShowtimeStartTimesByMovie(ctx, movieID, s.now())
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(times))
	dates := make([]string, 0, len(times))
	for _, st := range times {
		d := formatLocalDate(st)
		if _, exists := seen[d]; !exists {
			seen[d] = struct{}{}
			dates = append(dates, d)
		}
	}
	sort.Strings(dates)
	return dates, nil
}

func resolveShowtimeWindow(date, now time.Time) (start, end time.Time, isPast bool) {
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	reqDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, loc)
	if reqDay.Before(today) {
		return time.Time{}, time.Time{}, true
	}
	start = reqDay
	if reqDay.Equal(today) {
		start = now
	}
	end = reqDay.AddDate(0, 0, 1)
	return start, end, false
}

func filterScheduledShowtimes(recs []ShowtimeRecord, now time.Time) []ShowtimeResponse {
	out := make([]ShowtimeResponse, 0, len(recs))
	for _, rec := range recs {
		status := resolveShowtimeStatus(rec.StoredStatus, rec.StartTime, rec.EndTime, now)
		if status == domain.ShowtimeStatusScheduled {
			resp := mapShowtimeResponse(rec, now)
			resp.Status = string(status)
			out = append(out, resp)
		}
	}
	return out
}

func mapShowtimeResponse(rec ShowtimeRecord, now time.Time) ShowtimeResponse {
	status := resolveShowtimeStatus(rec.StoredStatus, rec.StartTime, rec.EndTime, now)
	return ShowtimeResponse{
		ID:            rec.ID,
		MovieID:       rec.MovieID,
		RoomID:        rec.RoomID,
		ScreenID:      rec.RoomID,
		RoomName:      rec.RoomName,
		CinemaID:      rec.CinemaID,
		CinemaName:    rec.CinemaName,
		CinemaAddress: rec.CinemaAddress,
		StartTime:     httpx.FormatTimestamp(rec.StartTime),
		EndTime:       httpx.FormatTimestamp(rec.EndTime),
		BasePrice:     rec.BasePrice,
		Status:        string(status),
		CreatedAt:     rec.CreatedAt,
		MovieTitle:    rec.MovieTitle,
	}
}

// GetCombos returns active concessions preserving stock=0.
func (s *Service) GetCombos(ctx context.Context) ([]ConcessionResponse, error) {
	items, err := s.repo.ListActiveConcessions(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []ConcessionResponse{}, nil
	}
	return items, nil
}

// AddComboToBooking atomically adds a concession combo to an owned PENDING/CONFIRMED booking.
// Lock order is strictly booking -> concession.
func (s *Service) AddComboToBooking(ctx context.Context, bookingID, authUserID, concessionID int64, quantity int) error {
	if quantity <= 0 {
		return domain.NewBusinessException("Combo quantity must be greater than 0")
	}
	if quantity > maxComboQuantity {
		return domain.NewBusinessException("Combo quantity exceeds maximum allowed per request")
	}

	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		booking, err := s.repo.FindBookingForUpdate(txCtx, bookingID)
		if err != nil {
			return err
		}
		if booking == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Booking not found: %d", bookingID))
		}
		if !booking.UserID.Valid || booking.UserID.Int64 != authUserID {
			return domain.NewForbiddenException(msgBookingNotOwned)
		}
		if !booking.Status.Valid || !isBookingModifiableStatus(domain.BookingStatus(booking.Status.String)) {
			return domain.NewBusinessException("Combos can only be added to pending or confirmed bookings")
		}
		now := s.now()
		if booking.ExpiresAt.Valid && !booking.ExpiresAt.Time.After(now) {
			return domain.NewBusinessException("Cannot add combo to an expired booking")
		}
		if (booking.DiscountAmount.Valid && booking.DiscountAmount.Int64 > 0) || booking.PointsUsed > 0 {
			return domain.NewBusinessException("Không thể thay đổi combo sau khi đã áp dụng mã giảm giá hoặc đổi điểm thưởng")
		}
		promoUsed, err := s.repo.PromotionUsageExistsForBooking(txCtx, booking.ID)
		if err != nil {
			return err
		}
		if promoUsed {
			return domain.NewBusinessException("Không thể thay đổi combo sau khi đã áp dụng mã giảm giá hoặc đổi điểm thưởng")
		}

		concession, err := s.repo.FindConcessionForUpdate(txCtx, concessionID)
		if err != nil {
			return err
		}
		if concession == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Combo not found: %d", concessionID))
		}
		if concession.IsActive == nil || !*concession.IsActive {
			return domain.NewBusinessException("Combo is no longer available: " + concession.Name)
		}
		if !concession.Stock.Valid || concession.Stock.Int64 < int64(quantity) {
			return domain.NewBusinessException("Combo hết hàng: " + concession.Name)
		}

		if concession.Price > 0 && int64(quantity) > math.MaxInt64/concession.Price {
			return domain.NewBusinessException("Combo total amount overflow")
		}
		addedAmount := concession.Price * int64(quantity)

		if err := s.repo.DecrementConcessionStock(txCtx, concession.ID, quantity); err != nil {
			return err
		}
		if err := s.repo.InsertBookingConcession(txCtx, booking.ID, concession.ID, quantity, concession.Price); err != nil {
			return err
		}
		prevFood := int64(0)
		if booking.SubtotalFood.Valid {
			prevFood = booking.SubtotalFood.Int64
		}
		ticketSubtotal := int64(0)
		if booking.SubtotalTicket.Valid {
			ticketSubtotal = booking.SubtotalTicket.Int64
		}
		promoDiscount := int64(0)
		if booking.DiscountAmount.Valid {
			promoDiscount = booking.DiscountAmount.Int64
		}
		pointsDiscount := int64(0)
		if booking.PointsDiscount.Valid {
			pointsDiscount = booking.PointsDiscount.Int64
		}
		if addedAmount > math.MaxInt64-prevFood {
			return domain.NewBusinessException("Combo total amount overflow")
		}
		nextFood := prevFood + addedAmount
		if nextFood > math.MaxInt64-ticketSubtotal {
			return domain.NewBusinessException("Booking total amount overflow")
		}
		nextFinal := max(int64(0), ticketSubtotal+nextFood-promoDiscount-pointsDiscount)
		if err := s.repo.SetBookingFoodAndFinal(txCtx, booking.ID, nextFood, nextFinal); err != nil {
			return err
		}
		prevFinal := int64(0)
		if booking.FinalAmount.Valid {
			prevFinal = booking.FinalAmount.Int64
		}
		if nextFinal != prevFinal {
			return s.repo.FailPendingPaymentsByBookingID(txCtx, booking.ID, now)
		}
		return nil
	})
}

// ReplaceBookingCombos atomically replaces all combo items on an owned PENDING/CONFIRMED booking.
// Restores previous stock, reserves the requested set in deterministic concession ID order,
// recomputes subtotal_food and final_amount, and invalidates stale PENDING payments if total changes.
func (s *Service) ReplaceBookingCombos(ctx context.Context, bookingID, authUserID int64, items []ReplaceBookingComboItem) error {
	desired := make(map[int64]int, len(items))
	for _, it := range items {
		if it.ConcessionID <= 0 {
			return domain.NewBusinessException("Invalid combo id")
		}
		if it.Quantity < 0 {
			return domain.NewBusinessException("Combo quantity must be greater than or equal to 0")
		}
		if it.Quantity == 0 {
			continue
		}
		desired[it.ConcessionID] += it.Quantity
		if desired[it.ConcessionID] > maxComboQuantity {
			return domain.NewBusinessException("Combo quantity exceeds maximum allowed per request")
		}
	}

	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		booking, err := s.repo.FindBookingForUpdate(txCtx, bookingID)
		if err != nil {
			return err
		}
		if booking == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Booking not found: %d", bookingID))
		}
		if !booking.UserID.Valid || booking.UserID.Int64 != authUserID {
			return domain.NewForbiddenException(msgBookingNotOwned)
		}
		if !booking.Status.Valid || !isBookingModifiableStatus(domain.BookingStatus(booking.Status.String)) {
			return domain.NewBusinessException("Combos can only be updated on pending or confirmed bookings")
		}
		now := s.now()
		if booking.ExpiresAt.Valid && !booking.ExpiresAt.Time.After(now) {
			return domain.NewBusinessException("Cannot update combos on an expired booking")
		}
		if (booking.DiscountAmount.Valid && booking.DiscountAmount.Int64 > 0) || booking.PointsUsed > 0 {
			return domain.NewBusinessException("Không thể thay đổi combo sau khi đã áp dụng mã giảm giá hoặc đổi điểm thưởng")
		}
		promoUsed, err := s.repo.PromotionUsageExistsForBooking(txCtx, booking.ID)
		if err != nil {
			return err
		}
		if promoUsed {
			return domain.NewBusinessException("Không thể thay đổi combo sau khi đã áp dụng mã giảm giá hoặc đổi điểm thưởng")
		}

		existingRows, err := s.repo.ListBookingConcessions(txCtx, booking.ID)
		if err != nil {
			return err
		}
		oldTotals := make(map[int64]int, len(existingRows))
		allIDSet := make(map[int64]struct{}, len(existingRows)+len(desired))
		for _, r := range existingRows {
			if r.ConcessionID > 0 && r.Quantity > 0 {
				oldTotals[r.ConcessionID] += r.Quantity
				allIDSet[r.ConcessionID] = struct{}{}
			}
		}
		for id := range desired {
			allIDSet[id] = struct{}{}
		}

		allIDs := make([]int64, 0, len(allIDSet))
		for id := range allIDSet {
			allIDs = append(allIDs, id)
		}
		sort.Slice(allIDs, func(i, j int) bool { return allIDs[i] < allIDs[j] })

		locked := make(map[int64]*ConcessionForUpdate, len(allIDs))
		for _, id := range allIDs {
			c, err := s.repo.FindConcessionForUpdate(txCtx, id)
			if err != nil {
				return err
			}
			if c == nil {
				if _, wantNew := desired[id]; wantNew {
					return domain.NewResourceNotFoundException(fmt.Sprintf("Combo not found: %d", id))
				}
				continue
			}
			locked[id] = c
		}

		// Restore old reserved stock first so replacing qty 2 -> 3 only checks net +1 available.
		for _, id := range allIDs {
			restoreQty := oldTotals[id]
			if restoreQty > 0 {
				if c := locked[id]; c != nil {
					if err := s.repo.IncrementConcessionStock(txCtx, id, restoreQty); err != nil {
						return err
					}
					c.Stock.Int64 += int64(restoreQty)
					c.Stock.Valid = true
				}
			}
		}
		if err := s.repo.DeleteBookingConcessions(txCtx, booking.ID); err != nil {
			return err
		}

		var nextFood int64
		for _, id := range allIDs {
			qty := desired[id]
			if qty <= 0 {
				continue
			}
			c := locked[id]
			if c == nil {
				return domain.NewResourceNotFoundException(fmt.Sprintf("Combo not found: %d", id))
			}
			if c.IsActive == nil || !*c.IsActive {
				return domain.NewBusinessException("Combo is no longer available: " + c.Name)
			}
			if !c.Stock.Valid || c.Stock.Int64 < int64(qty) {
				return domain.NewBusinessException("Combo hết hàng: " + c.Name)
			}
			if c.Price > 0 && int64(qty) > math.MaxInt64/c.Price {
				return domain.NewBusinessException("Combo total amount overflow")
			}
			lineTotal := c.Price * int64(qty)
			if lineTotal > math.MaxInt64-nextFood {
				return domain.NewBusinessException("Combo total amount overflow")
			}
			nextFood += lineTotal
			if err := s.repo.DecrementConcessionStock(txCtx, id, qty); err != nil {
				return err
			}
			if err := s.repo.InsertBookingConcession(txCtx, booking.ID, id, qty, c.Price); err != nil {
				return err
			}
		}

		ticketSubtotal := int64(0)
		if booking.SubtotalTicket.Valid {
			ticketSubtotal = booking.SubtotalTicket.Int64
		}
		promoDiscount := int64(0)
		if booking.DiscountAmount.Valid {
			promoDiscount = booking.DiscountAmount.Int64
		}
		pointsDiscount := int64(0)
		if booking.PointsDiscount.Valid {
			pointsDiscount = booking.PointsDiscount.Int64
		}
		nextFinal := max(int64(0), ticketSubtotal+nextFood-promoDiscount-pointsDiscount)
		if err := s.repo.SetBookingFoodAndFinal(txCtx, booking.ID, nextFood, nextFinal); err != nil {
			return err
		}
		prevFinal := int64(0)
		if booking.FinalAmount.Valid {
			prevFinal = booking.FinalAmount.Int64
		}
		if nextFinal != prevFinal {
			return s.repo.FailPendingPaymentsByBookingID(txCtx, booking.ID, now)
		}
		return nil
	})
}

// GetReviewsByMovie returns reviews for movieID ordered newest first, returning 404 if movie doesn't exist.
func (s *Service) GetReviewsByMovie(ctx context.Context, movieID int64) ([]ReviewResponse, error) {
	exists, err := s.repo.MovieExists(ctx, movieID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, domain.NewResourceNotFoundException(fmt.Sprintf("Movie not found: %d", movieID))
	}
	items, err := s.repo.ListReviewsByMovie(ctx, movieID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []ReviewResponse{}, nil
	}
	return items, nil
}

// CreateReview persists a review for an authenticated user who purchased and checked in to movieID.
func (s *Service) CreateReview(ctx context.Context, authUserID, movieID int64, rating int, comment string) (ReviewResponse, error) {
	if utf8.RuneCountInString(comment) > 2000 {
		return ReviewResponse{}, domain.NewBusinessException("Nội dung đánh giá tối đa 2000 ký tự")
	}
	var resp ReviewResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		movieExists, err := s.repo.MovieExists(txCtx, movieID)
		if err != nil {
			return err
		}
		if !movieExists {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Movie not found: %d", movieID))
		}

		dup, err := s.repo.ReviewExists(txCtx, authUserID, movieID)
		if err != nil {
			return err
		}
		if dup {
			return domain.NewConflictException("Bạn đã đánh giá phim này rồi")
		}

		purchased, err := s.repo.HasPurchasedMovie(txCtx, authUserID, movieID)
		if err != nil {
			return err
		}
		if !purchased {
			return domain.NewForbiddenException("Bạn phải mua vé mới được đánh giá phim")
		}

		checkedIn, err := s.repo.HasCheckedInMovie(txCtx, authUserID, movieID)
		if err != nil {
			return err
		}
		if !checkedIn {
			return domain.NewForbiddenException("Bạn phải xem phim mới được đánh giá")
		}

		user, err := s.repo.FindUserSummary(txCtx, authUserID)
		if err != nil {
			return err
		}
		if user == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("User not found: %d", authUserID))
		}

		createdAt := s.now()
		id, err := s.repo.InsertReview(txCtx, authUserID, movieID, rating, comment, createdAt)
		if err != nil {
			if isMySQLDupEntry(err, "uq_user_movie") {
				return domain.NewConflictException("Bạn đã đánh giá phim này rồi")
			}
			return err
		}

		ts := httpx.FormatTimestamp(createdAt)
		uid := user.ID
		cmt := comment
		uname := user.FullName
		resp = ReviewResponse{
			ID:         id,
			UserID:     &uid,
			MovieID:    movieID,
			Rating:     rating,
			Comment:    &cmt,
			IsSpoiler:  nil,
			CreatedAt:  &ts,
			UserName:   &uname,
			UserAvatar: user.AvatarURL,
		}
		return nil
	})
	if err != nil {
		return ReviewResponse{}, err
	}
	return resp, nil
}

// GetPublicPromotions returns active, in-window, under-limit promotions.
func (s *Service) GetPublicPromotions(ctx context.Context) ([]PromotionResponse, error) {
	items, err := s.repo.ListPublicPromotions(ctx, s.now())
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []PromotionResponse{}, nil
	}
	return items, nil
}

// ApplyPromotion validates booking ownership (before promo lookup), applies exact HALF_UP discounts,
// guards usage limits atomically, and records promotion_usages inside one transaction.
func (s *Service) ApplyPromotion(ctx context.Context, bookingID, authUserID int64, code string) (PromotionApplyResponse, error) {
	trimmedCode := strings.TrimSpace(code)
	if trimmedCode == "" {
		return PromotionApplyResponse{}, domain.NewBusinessException("Promotion code is required")
	}

	var result PromotionApplyResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		booking, err := s.repo.FindBookingForUpdate(txCtx, bookingID)
		if err != nil {
			return err
		}
		if booking == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Booking not found: %d", bookingID))
		}
		// Security improvement vs Java: enforce ownership before promotion lookup
		// so attackers cannot probe promo code validity on another user's booking.
		if !booking.UserID.Valid || booking.UserID.Int64 != authUserID {
			return domain.NewForbiddenException(msgBookingNotOwned)
		}

		promo, err := s.repo.FindPromotionByCode(txCtx, trimmedCode)
		if err != nil {
			return err
		}
		if promo == nil {
			return domain.NewResourceNotFoundException("Promotion not found")
		}
		if !promo.Version.Valid || !promo.UsedCount.Valid {
			if err := s.repo.InitPromotionCountersIfNull(txCtx, promo.ID); err != nil {
				return err
			}
		}

		if !booking.Status.Valid || !isBookingModifiableStatus(domain.BookingStatus(booking.Status.String)) {
			return domain.NewBusinessException("Promotion can only be applied before payment")
		}
		now := s.now()
		if booking.ExpiresAt.Valid && !booking.ExpiresAt.Time.After(now) {
			return domain.NewBusinessException("Cannot apply promotion to an expired booking")
		}
		if booking.DiscountAmount.Valid && booking.DiscountAmount.Int64 > 0 {
			return domain.NewBusinessException(msgPromotionAlreadyUsed)
		}
		if booking.PointsUsed > 0 {
			return domain.NewBusinessException("Vui lòng áp dụng mã giảm giá trước khi đổi điểm thưởng")
		}

		usedForBooking, err := s.repo.PromotionUsageExistsForBooking(txCtx, bookingID)
		if err != nil {
			return err
		}
		if usedForBooking {
			return domain.NewBusinessException(msgPromotionAlreadyUsed)
		}

		if promo.IsActive == nil || !*promo.IsActive || now.Before(promo.StartTime) || now.After(promo.EndTime) {
			return domain.NewBusinessException(msgPromotionNotValid)
		}

		usedCount := int64(0)
		if promo.UsedCount.Valid {
			usedCount = promo.UsedCount.Int64
		}
		if promo.UsageLimit != nil && usedCount >= int64(*promo.UsageLimit) {
			return domain.NewBusinessException(msgPromotionLimitReached)
		}

		finalAmount := int64(0)
		if booking.FinalAmount.Valid {
			finalAmount = booking.FinalAmount.Int64
		}
		if promo.MinOrderValue != nil && finalAmount < *promo.MinOrderValue {
			return domain.NewBusinessException("Order value does not meet the minimum requirement")
		}

		discount, err := calculatePromotionDiscount(promo.DiscountType, promo.DiscountValue, finalAmount, promo.MaxDiscount)
		if err != nil {
			return err
		}
		if discount <= 0 {
			return domain.NewBusinessException("Đơn hàng không đủ điều kiện nhận giảm giá từ mã này")
		}
		newFinal := finalAmount - discount
		if newFinal < 0 {
			newFinal = 0
		}

		if err := s.repo.ApplyDiscountToBooking(txCtx, booking.ID, discount, newFinal); err != nil {
			return err
		}
		if newFinal != finalAmount {
			if err := s.repo.FailPendingPaymentsByBookingID(txCtx, booking.ID, now); err != nil {
				return err
			}
		}
		affected, err := s.repo.IncrementPromotionUsedCount(txCtx, promo.ID)
		if err != nil {
			return err
		}
		if affected == 0 {
			return domain.NewBusinessException(msgPromotionLimitReached)
		}
		if err := s.repo.InsertPromotionUsage(txCtx, promo.ID, booking.UserID.Int64, booking.ID, now); err != nil {
			if isMySQLDupEntry(err, "uq_promotion_usage_booking") {
				return domain.NewBusinessException(msgPromotionAlreadyUsed)
			}
			return err
		}

		result = PromotionApplyResponse{
			DiscountAmount: discount,
			FinalAmount:    newFinal,
			Message:        promotionAppliedMessage,
		}
		return nil
	})
	if err != nil {
		return PromotionApplyResponse{}, err
	}
	return result, nil
}

// SaveUserPromotion normalizes and idempotently stores a promo code in the user's wallet.
func (s *Service) SaveUserPromotion(ctx context.Context, userID int64, promoTitle string) error {
	normalized := strings.ToUpper(strings.TrimSpace(promoTitle))
	if normalized == "" {
		return domain.NewBusinessException("Promotion code is required")
	}
	if utf8.RuneCountInString(normalized) > maxSavedPromoCodeRunes {
		return domain.NewBusinessException("Promotion code must not exceed 50 characters")
	}

	exists, err := s.repo.UserExists(ctx, userID)
	if err != nil {
		return err
	}
	if !exists {
		return domain.NewResourceNotFoundException(fmt.Sprintf("User not found: %d", userID))
	}

	promo, err := s.repo.FindPromotionByCode(ctx, normalized)
	if err != nil {
		return err
	}
	if promo == nil {
		return domain.NewResourceNotFoundException("Promotion not found")
	}

	alreadySaved, err := s.repo.UserPromotionExists(ctx, userID, normalized)
	if err != nil {
		return err
	}
	if alreadySaved {
		return nil
	}

	if err := s.repo.InsertUserPromotion(ctx, userID, normalized, s.now()); err != nil {
		if isMySQLDupEntry(err, "uq_user_promo_code") {
			return nil
		}
		return err
	}
	return nil
}

// GetUserPromotions returns saved promo codes for userID ordered by saved_at DESC.
func (s *Service) GetUserPromotions(ctx context.Context, userID int64) ([]string, error) {
	codes, err := s.repo.ListSavedPromoCodes(ctx, userID)
	if err != nil {
		return nil, err
	}
	if codes == nil {
		return []string{}, nil
	}
	return codes, nil
}

// GetPublishedNews returns all published news posts ordered newest first.
func (s *Service) GetPublishedNews(ctx context.Context) ([]NewsPostResponse, error) {
	items, err := s.repo.ListPublishedNews(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []NewsPostResponse{}, nil
	}
	return items, nil
}

// GetPublishedNewsByCategory returns published news posts matching category ordered newest first.
func (s *Service) GetPublishedNewsByCategory(ctx context.Context, category domain.NewsCategory) ([]NewsPostResponse, error) {
	items, err := s.repo.ListPublishedNewsByCategory(ctx, category)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []NewsPostResponse{}, nil
	}
	return items, nil
}

// GetPublishedNewsByID returns one published news post without mutating view_count.
func (s *Service) GetPublishedNewsByID(ctx context.Context, id int64) (NewsPostResponse, error) {
	post, err := s.repo.GetPublishedNewsByID(ctx, id)
	if err != nil {
		return NewsPostResponse{}, err
	}
	if post == nil {
		return NewsPostResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("News post not found: %d", id))
	}
	return *post, nil
}
