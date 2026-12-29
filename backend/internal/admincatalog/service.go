package admincatalog

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/catalog"
	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
)

const maxUniqueSlugAttempts = 1000

// ServiceOption customizes optional Service behavior (e.g., deterministic clock for tests).
type ServiceOption func(*Service)

// WithClock overrides the clock used for dynamic movie status, slug timestamps, and audit timestamps.
func WithClock(now func() time.Time) ServiceOption {
	return func(s *Service) {
		if now != nil {
			s.now = now
		}
	}
}

// Service implements all 32 Wave 3A Admin Catalog & Content use cases.
type Service struct {
	db            *sql.DB
	repo          Repository
	movieReader   MovieReader
	catalogLookup CatalogLookup
	cache         *cache.Manager
	now           func() time.Time
}

// NewService creates a Wave 3A Service reusing catalog reads/hydration and CacheMovies invalidation.
func NewService(
	db *sql.DB,
	repo Repository,
	movieReader MovieReader,
	catalogLookup CatalogLookup,
	cacheMgr *cache.Manager,
	opts ...ServiceOption,
) *Service {
	s := &Service{
		db:            db,
		repo:          repo,
		movieReader:   movieReader,
		catalogLookup: catalogLookup,
		cache:         cacheMgr,
		now:           time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func (s *Service) clearMoviesCache() {
	if s.cache != nil {
		s.cache.Clear(cache.CacheMovies)
	}
}

// --- Actors (5 endpoints) ---

func (s *Service) ListActors(ctx context.Context) ([]PersonResponse, error) {
	actors, err := s.repo.ListActors(ctx)
	if err != nil {
		return nil, err
	}
	counts, err := s.repo.CountMoviesByActor(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]PersonResponse, 0, len(actors))
	for _, a := range actors {
		out = append(out, mapActorResponse(a, counts[a.ID]))
	}
	return out, nil
}

func (s *Service) GetActorByID(ctx context.Context, id int64) (PersonResponse, error) {
	actor, err := s.repo.GetActorByID(ctx, id)
	if err != nil {
		return PersonResponse{}, err
	}
	if actor == nil {
		return PersonResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("Actor not found: %d", id))
	}
	count, err := s.repo.CountActorMovies(ctx, actor.ID)
	if err != nil {
		return PersonResponse{}, err
	}
	return mapActorResponse(*actor, count), nil
}

func (s *Service) CreateActor(ctx context.Context, req PersonRequest) (PersonResponse, error) {
	fullName := strings.TrimSpace(req.FullName)
	avatarURL := blankToNull(req.AvatarURL)
	bio := blankToNull(req.Bio)

	var resp PersonResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		id, err := s.repo.CreateActor(txCtx, fullName, avatarURL, bio)
		if err != nil {
			return err
		}
		resp = mapActorResponse(ActorRecord{
			ID:        id,
			FullName:  fullName,
			AvatarURL: avatarURL,
			Bio:       bio,
		}, 0)
		return nil
	})
	if err != nil {
		return PersonResponse{}, err
	}
	return resp, nil
}

func (s *Service) UpdateActor(ctx context.Context, id int64, req PersonRequest) (PersonResponse, error) {
	fullName := strings.TrimSpace(req.FullName)
	avatarURL := blankToNull(req.AvatarURL)
	bio := blankToNull(req.Bio)

	var resp PersonResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		existing, err := s.repo.GetActorByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Actor not found: %d", id))
		}
		if err := s.repo.UpdateActor(txCtx, id, fullName, avatarURL, bio); err != nil {
			return err
		}
		count, err := s.repo.CountActorMovies(txCtx, id)
		if err != nil {
			return err
		}
		resp = mapActorResponse(ActorRecord{
			ID:        id,
			FullName:  fullName,
			AvatarURL: avatarURL,
			Bio:       bio,
		}, count)
		tx.AfterCommit(s.clearMoviesCache)
		return nil
	})
	if err != nil {
		return PersonResponse{}, err
	}
	return resp, nil
}

func (s *Service) DeleteActor(ctx context.Context, id int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetActorByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Actor not found: %d", id))
		}
		count, err := s.repo.CountActorMovies(txCtx, id)
		if err != nil {
			return err
		}
		if count > 0 {
			return domain.NewBusinessException("Cannot delete actor because related movies still exist")
		}
		return s.repo.DeleteActor(txCtx, id)
	})
}

func mapActorResponse(a ActorRecord, movieCount int64) PersonResponse {
	return PersonResponse{
		ID:         a.ID,
		Name:       a.FullName,
		FullName:   a.FullName,
		AvatarURL:  a.AvatarURL,
		Bio:        a.Bio,
		MovieCount: movieCount,
	}
}

// --- Directors (5 endpoints) ---

func (s *Service) ListDirectors(ctx context.Context) ([]PersonResponse, error) {
	directors, err := s.repo.ListDirectors(ctx)
	if err != nil {
		return nil, err
	}
	counts, err := s.repo.CountMoviesByDirector(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]PersonResponse, 0, len(directors))
	for _, d := range directors {
		out = append(out, mapDirectorResponse(d, counts[d.ID]))
	}
	return out, nil
}

func (s *Service) GetDirectorByID(ctx context.Context, id int64) (PersonResponse, error) {
	director, err := s.repo.GetDirectorByID(ctx, id)
	if err != nil {
		return PersonResponse{}, err
	}
	if director == nil {
		return PersonResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("Director not found: %d", id))
	}
	count, err := s.repo.CountDirectorMovies(ctx, director.ID)
	if err != nil {
		return PersonResponse{}, err
	}
	return mapDirectorResponse(*director, count), nil
}

// CreateDirector ignores req.Bio to match AdminDirectorController.
func (s *Service) CreateDirector(ctx context.Context, req PersonRequest) (PersonResponse, error) {
	fullName := strings.TrimSpace(req.FullName)
	avatarURL := blankToNull(req.AvatarURL)

	var resp PersonResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		id, err := s.repo.CreateDirector(txCtx, fullName, avatarURL)
		if err != nil {
			return err
		}
		resp = mapDirectorResponse(DirectorRecord{
			ID:        id,
			FullName:  fullName,
			AvatarURL: avatarURL,
		}, 0)
		return nil
	})
	if err != nil {
		return PersonResponse{}, err
	}
	return resp, nil
}

// UpdateDirector ignores req.Bio to match AdminDirectorController.
func (s *Service) UpdateDirector(ctx context.Context, id int64, req PersonRequest) (PersonResponse, error) {
	fullName := strings.TrimSpace(req.FullName)
	avatarURL := blankToNull(req.AvatarURL)

	var resp PersonResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		existing, err := s.repo.GetDirectorByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Director not found: %d", id))
		}
		if err := s.repo.UpdateDirector(txCtx, id, fullName, avatarURL); err != nil {
			return err
		}
		count, err := s.repo.CountDirectorMovies(txCtx, id)
		if err != nil {
			return err
		}
		resp = mapDirectorResponse(DirectorRecord{
			ID:        id,
			FullName:  fullName,
			AvatarURL: avatarURL,
		}, count)
		tx.AfterCommit(s.clearMoviesCache)
		return nil
	})
	if err != nil {
		return PersonResponse{}, err
	}
	return resp, nil
}

func (s *Service) DeleteDirector(ctx context.Context, id int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetDirectorByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Director not found: %d", id))
		}
		count, err := s.repo.CountDirectorMovies(txCtx, id)
		if err != nil {
			return err
		}
		if count > 0 {
			return domain.NewBusinessException("Cannot delete director because related movies still exist")
		}
		return s.repo.DeleteDirector(txCtx, id)
	})
}

func mapDirectorResponse(d DirectorRecord, movieCount int64) PersonResponse {
	return PersonResponse{
		ID:         d.ID,
		Name:       d.FullName,
		FullName:   d.FullName,
		AvatarURL:  d.AvatarURL,
		Bio:        nil,
		MovieCount: movieCount,
	}
}

// --- Genres (5 endpoints) ---

func (s *Service) ListGenres(ctx context.Context) ([]catalog.GenreResponse, error) {
	items, err := s.catalogLookup.ListGenres(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []catalog.GenreResponse{}, nil
	}
	return items, nil
}

func (s *Service) GetGenreByID(ctx context.Context, id int32) (catalog.GenreResponse, error) {
	g, err := s.catalogLookup.GetGenreByID(ctx, id)
	if err != nil {
		return catalog.GenreResponse{}, err
	}
	if g == nil {
		return catalog.GenreResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("Genre not found: %d", id))
	}
	return *g, nil
}

// CreateGenre intentionally does NOT trim req.Name to match GenreServiceImpl.
func (s *Service) CreateGenre(ctx context.Context, req GenreRequest) (catalog.GenreResponse, error) {
	slug := resolveGenreSlug(req.Name, req.Slug, s.now())

	var resp catalog.GenreResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		id, err := s.repo.CreateGenre(txCtx, req.Name, slug)
		if err != nil {
			return err
		}
		resp = catalog.GenreResponse{ID: id, Name: req.Name, Slug: slug}
		return nil
	})
	if err != nil {
		return catalog.GenreResponse{}, err
	}
	return resp, nil
}

// UpdateGenre preserves GenreServiceImpl's untrimmed name and slug regeneration behavior.
func (s *Service) UpdateGenre(ctx context.Context, id int32, req GenreRequest) (catalog.GenreResponse, error) {
	slug := resolveGenreSlug(req.Name, req.Slug, s.now())

	var resp catalog.GenreResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		existing, err := s.repo.GetGenreByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Genre not found: %d", id))
		}
		if err := s.repo.UpdateGenre(txCtx, id, req.Name, slug); err != nil {
			return err
		}
		resp = catalog.GenreResponse{ID: id, Name: req.Name, Slug: slug}
		tx.AfterCommit(s.clearMoviesCache)
		return nil
	})
	if err != nil {
		return catalog.GenreResponse{}, err
	}
	return resp, nil
}

func (s *Service) DeleteGenre(ctx context.Context, id int32) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		existing, err := s.repo.GetGenreByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Genre not found: %d", id))
		}
		if err := s.repo.DeleteGenreMovieMappings(txCtx, id); err != nil {
			return err
		}
		if err := s.repo.DeleteGenre(txCtx, id); err != nil {
			return err
		}
		tx.AfterCommit(s.clearMoviesCache)
		return nil
	})
}

// --- Movies (8 endpoints) ---

func (s *Service) GetMovies(ctx context.Context, status *domain.MovieStatus, page, size int) (httpx.PageResponse[catalog.MovieResponseDTO], error) {
	return s.movieReader.GetMovies(ctx, status, page, size)
}

func (s *Service) GetMovieByID(ctx context.Context, id int64) (catalog.MovieResponseDTO, error) {
	return s.movieReader.GetMovieByID(ctx, id)
}

func (s *Service) SearchMovies(ctx context.Context, filter catalog.MovieSearchFilter, page, size int) (httpx.PageResponse[catalog.MovieResponseDTO], error) {
	return s.movieReader.SearchMovies(ctx, filter, page, size)
}

func (s *Service) CreateMovie(ctx context.Context, req MovieCreateRequest) (catalog.MovieResponseDTO, error) {
	now := s.now()
	today := now.Format(localDateDBLayout)

	var resp catalog.MovieResponseDTO
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		if err := validateScreeningDates(req.ReleaseDate, req.EndDate); err != nil {
			return err
		}
		if req.DirectorID != nil {
			exists, err := s.repo.DirectorExists(txCtx, *req.DirectorID)
			if err != nil {
				return err
			}
			if !exists {
				return domain.NewResourceNotFoundException("Director not found")
			}
		}

		duration := 90
		if req.DurationMinutes != nil {
			duration = *req.DurationMinutes
		}
		ageLimit := 0
		if req.AgeLimit != nil {
			ageLimit = *req.AgeLimit
		}
		desc := req.Description
		poster := req.PosterURL
		trailer := req.TrailerURL
		country := req.Country
		var movieType *string
		if req.Type != nil {
			v := string(*req.Type)
			movieType = &v
		}

		rec := MovieWriteRecord{
			Title:           req.Title,
			Slug:            buildMovieSlug(req.Title, now),
			Description:     &desc,
			DurationMinutes: duration,
			ReleaseDate:     req.ReleaseDate,
			EndDate:         req.EndDate,
			AgeLimit:        ageLimit,
			PosterURL:       &poster,
			TrailerURL:      &trailer,
			Status:          catalog.ResolveMovieStatus(req.ReleaseDate, req.EndDate, today),
			Type:            movieType,
			Country:         &country,
			DirectorID:      req.DirectorID,
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		movieID, err := s.repo.CreateMovie(txCtx, rec)
		if err != nil {
			return err
		}

		if len(req.GenreIDs) > 0 {
			existingGenres, err := s.repo.FilterExistingGenreIDs(txCtx, dedupeInt32(req.GenreIDs))
			if err != nil {
				return err
			}
			if err := s.repo.InsertMovieGenres(txCtx, movieID, existingGenres); err != nil {
				return err
			}
		}
		if len(req.ActorIDs) > 0 {
			existingActors, err := s.repo.FilterExistingActorIDs(txCtx, dedupeInt64(req.ActorIDs))
			if err != nil {
				return err
			}
			if err := s.repo.InsertMovieActors(txCtx, movieID, existingActors); err != nil {
				return err
			}
		}

		hydrated, err := s.catalogLookup.HydrateMoviesByIDs(txCtx, []int64{movieID}, today)
		if err != nil {
			return err
		}
		if len(hydrated) == 0 {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Movie not found with id: %d", movieID))
		}
		resp = hydrated[0]
		tx.AfterCommit(s.clearMoviesCache)
		return nil
	})
	if err != nil {
		return catalog.MovieResponseDTO{}, err
	}
	return resp, nil
}

func (s *Service) UpdateMovie(ctx context.Context, id int64, req MovieUpdateRequest) (catalog.MovieResponseDTO, error) {
	now := s.now()
	today := now.Format(localDateDBLayout)

	var resp catalog.MovieResponseDTO
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		existing, err := s.repo.GetMovieForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Movie not found with id: %d", id))
		}

		if req.Title != nil {
			existing.Title = *req.Title
		}
		if req.Description != nil {
			v := *req.Description
			existing.Description = &v
		}
		origDuration := existing.DurationMinutes
		if req.DurationMinutes != nil {
			existing.DurationMinutes = *req.DurationMinutes
		}
		if req.ReleaseDate != nil {
			v := *req.ReleaseDate
			existing.ReleaseDate = &v
		}
		if req.EndDate != nil {
			v := *req.EndDate
			existing.EndDate = &v
		}
		if err := validateScreeningDates(existing.ReleaseDate, existing.EndDate); err != nil {
			return err
		}
		if existing.DurationMinutes != origDuration {
			hasFuture, err := s.repo.HasFutureNonCancelledShowtime(txCtx, id, now)
			if err != nil {
				return err
			}
			if hasFuture {
				return domain.NewBusinessException("Cannot change duration_minutes while non-cancelled future showtimes exist")
			}
		}
		if req.ReleaseDate != nil || req.EndDate != nil {
			minDate, maxDate, err := s.repo.GetNonCancelledShowtimeDateBounds(txCtx, id)
			if err != nil {
				return err
			}
			if minDate != nil && existing.ReleaseDate != nil && *existing.ReleaseDate > *minDate {
				return domain.NewBusinessException("releaseDate cannot be later than existing scheduled showtimes")
			}
			if maxDate != nil && existing.EndDate != nil && *existing.EndDate < *maxDate {
				return domain.NewBusinessException("endDate cannot be earlier than existing scheduled showtimes")
			}
		}
		if req.AgeLimit != nil {
			existing.AgeLimit = *req.AgeLimit
		}
		if req.PosterURL != nil {
			v := *req.PosterURL
			existing.PosterURL = &v
		}
		if req.TrailerURL != nil {
			v := *req.TrailerURL
			existing.TrailerURL = &v
		}
		// Client-supplied status is intentionally ignored; always recompute from screening dates.
		existing.Status = catalog.ResolveMovieStatus(existing.ReleaseDate, existing.EndDate, today)
		if req.Type != nil {
			v := string(*req.Type)
			existing.Type = &v
		}
		if req.Country != nil {
			v := *req.Country
			existing.Country = &v
		}
		if req.DirectorID != nil {
			exists, err := s.repo.DirectorExists(txCtx, *req.DirectorID)
			if err != nil {
				return err
			}
			if !exists {
				return domain.NewResourceNotFoundException("Director not found")
			}
			v := *req.DirectorID
			existing.DirectorID = &v
		}
		existing.UpdatedAt = now

		if err := s.repo.UpdateMovie(txCtx, *existing); err != nil {
			return err
		}
		if req.GenreIDs != nil {
			if err := s.repo.DeleteMovieGenres(txCtx, id); err != nil {
				return err
			}
			if len(*req.GenreIDs) > 0 {
				existingGenres, err := s.repo.FilterExistingGenreIDs(txCtx, dedupeInt32(*req.GenreIDs))
				if err != nil {
					return err
				}
				if err := s.repo.InsertMovieGenres(txCtx, id, existingGenres); err != nil {
					return err
				}
			}
		}
		if req.ActorIDs != nil {
			if err := s.repo.DeleteMovieActors(txCtx, id); err != nil {
				return err
			}
			if len(*req.ActorIDs) > 0 {
				existingActors, err := s.repo.FilterExistingActorIDs(txCtx, dedupeInt64(*req.ActorIDs))
				if err != nil {
					return err
				}
				if err := s.repo.InsertMovieActors(txCtx, id, existingActors); err != nil {
					return err
				}
			}
		}

		hydrated, err := s.catalogLookup.HydrateMoviesByIDs(txCtx, []int64{id}, today)
		if err != nil {
			return err
		}
		if len(hydrated) == 0 {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Movie not found with id: %d", id))
		}
		resp = hydrated[0]
		tx.AfterCommit(s.clearMoviesCache)
		return nil
	})
	if err != nil {
		return catalog.MovieResponseDTO{}, err
	}
	return resp, nil
}

func (s *Service) DeleteMovie(ctx context.Context, id int64) error {
	now := s.now()
	return database.WithTx(ctx, s.db, func(txCtx context.Context, tx *database.Tx) error {
		existing, err := s.repo.GetMovieForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Movie not found with id: %d", id))
		}

		active, err := s.repo.HasActiveShowtime(txCtx, id, now)
		if err != nil {
			return err
		}
		if active {
			return domain.NewBusinessException("Cannot delete movie with active showtimes. Cancel them first.")
		}

		showtimeIDs, err := s.repo.LockShowtimeIDsByMovie(txCtx, id)
		if err != nil {
			return err
		}
		if len(showtimeIDs) > 0 {
			booked, err := s.repo.HasBookingsForShowtimes(txCtx, showtimeIDs)
			if err != nil {
				return err
			}
			if booked {
				return domain.NewBusinessException("Cannot delete movie with showtimes that already have bookings.")
			}
			if err := s.repo.DeleteSeatHoldsByShowtimes(txCtx, showtimeIDs); err != nil {
				return err
			}
			if err := s.repo.DeleteShowtimeSeatsByShowtimes(txCtx, showtimeIDs); err != nil {
				return err
			}
			if err := s.repo.DeleteShowtimesByMovie(txCtx, id); err != nil {
				return err
			}
		}

		if err := s.repo.DeleteReviewsByMovie(txCtx, id); err != nil {
			return err
		}
		if err := s.repo.DeleteMovieGenres(txCtx, id); err != nil {
			return err
		}
		if err := s.repo.DeleteMovieActors(txCtx, id); err != nil {
			return err
		}
		if err := s.repo.DeleteMovie(txCtx, id); err != nil {
			return err
		}

		tx.AfterCommit(s.clearMoviesCache)
		return nil
	})
}

func validateScreeningDates(releaseDate, endDate *string) error {
	if releaseDate == nil || endDate == nil {
		return domain.NewBusinessException("releaseDate and endDate are required")
	}
	if *endDate < *releaseDate {
		return domain.NewBusinessException("endDate must be on or after releaseDate")
	}
	return nil
}

func dedupeInt32(ids []int32) []int32 {
	seen := make(map[int32]struct{}, len(ids))
	out := make([]int32, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func dedupeInt64(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// --- News & Festivals (9 endpoints) ---

func (s *Service) ListAllNews(ctx context.Context) ([]catalog.NewsPostResponse, error) {
	items, err := s.repo.ListAllNews(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []catalog.NewsPostResponse{}, nil
	}
	return items, nil
}

func (s *Service) ListFestivals(ctx context.Context) ([]catalog.NewsPostResponse, error) {
	items, err := s.repo.ListNewsByCategory(ctx, domain.NewsCategoryEvent)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []catalog.NewsPostResponse{}, nil
	}
	return items, nil
}

func (s *Service) GetNewsByID(ctx context.Context, id int64) (catalog.NewsPostResponse, error) {
	post, err := s.repo.GetNewsByID(ctx, id)
	if err != nil {
		return catalog.NewsPostResponse{}, err
	}
	if post == nil {
		return catalog.NewsPostResponse{}, domain.NewResourceNotFoundException(fmt.Sprintf("News post not found: %d", id))
	}
	return *post, nil
}

func (s *Service) CreateNews(ctx context.Context, authorID *int64, req NewsPostRequest) (catalog.NewsPostResponse, error) {
	if req.ViewCount != nil && *req.ViewCount < 0 {
		return catalog.NewsPostResponse{}, domain.NewBusinessException("viewCount must be greater than or equal to 0")
	}
	now := s.now()
	var resp catalog.NewsPostResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		rec := NewsWriteRecord{CreatedAt: now, UpdatedAt: &now}
		if err := s.applyNewsRequest(txCtx, &rec, req, authorID, nil, true, now); err != nil {
			return err
		}
		if rec.IsPublished == nil {
			v := true
			rec.IsPublished = &v
		}
		if rec.ViewCount == nil {
			v := 0
			rec.ViewCount = &v
		}
		id, err := s.repo.CreateNews(txCtx, rec)
		if err != nil {
			return err
		}
		resp = mapNewsWriteResponse(id, rec)
		return nil
	})
	if err != nil {
		return catalog.NewsPostResponse{}, err
	}
	return resp, nil
}

func (s *Service) UpdateNews(ctx context.Context, id int64, authorID *int64, req NewsPostRequest) (catalog.NewsPostResponse, error) {
	return s.updateNewsInternal(ctx, id, authorID, req, nil)
}

func (s *Service) updateNewsInternal(ctx context.Context, id int64, authorID *int64, req NewsPostRequest, requiredCategory *domain.NewsCategory) (catalog.NewsPostResponse, error) {
	if req.ViewCount != nil && *req.ViewCount < 0 {
		return catalog.NewsPostResponse{}, domain.NewBusinessException("viewCount must be greater than or equal to 0")
	}
	now := s.now()
	var resp catalog.NewsPostResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetNewsByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("News post not found: %d", id))
		}
		if requiredCategory != nil {
			if existing.Category == nil || !strings.EqualFold(*existing.Category, string(*requiredCategory)) {
				return domain.NewResourceNotFoundException(fmt.Sprintf("Festival not found: %d", id))
			}
		}
		title := existing.Title
		slug := existing.Slug
		content := existing.Content
		var existingEventDate *time.Time
		if existing.EventDate != nil && strings.TrimSpace(*existing.EventDate) != "" {
			if parsed, pErr := parseOptionalEventDate(*existing.EventDate, now.Location()); pErr == nil {
				existingEventDate = parsed
			}
		}
		rec := NewsWriteRecord{
			ID:           existing.ID,
			Title:        &title,
			Slug:         &slug,
			ThumbnailURL: existing.ThumbnailURL,
			Summary:      existing.Summary,
			Content:      &content,
			Category:     existing.Category,
			AuthorID:     existing.AuthorID,
			ViewCount:    existing.ViewCount,
			IsPublished:  existing.IsPublished,
			EventDate:    existingEventDate,
			Location:     existing.Location,
			Images:       existing.Images,
			UpdatedAt:    &now,
		}
		hasExistingSlug := existing.Slug != ""
		if err := s.applyNewsRequest(txCtx, &rec, req, authorID, &id, !hasExistingSlug, now); err != nil {
			return err
		}
		if err := s.repo.UpdateNews(txCtx, rec); err != nil {
			return err
		}
		resp = mapNewsWriteResponse(id, rec)
		resp.CreatedAt = existing.CreatedAt
		return nil
	})
	if err != nil {
		return catalog.NewsPostResponse{}, err
	}
	return resp, nil
}

// CreateFestival enforces category=EVENT regardless of client payload.
func (s *Service) CreateFestival(ctx context.Context, authorID *int64, req NewsPostRequest) (catalog.NewsPostResponse, error) {
	event := domain.NewsCategoryEvent
	req.Category = &event
	return s.CreateNews(ctx, authorID, req)
}

// UpdateFestival enforces category=EVENT and ensures the target record is actually an EVENT.
func (s *Service) UpdateFestival(ctx context.Context, id int64, authorID *int64, req NewsPostRequest) (catalog.NewsPostResponse, error) {
	event := domain.NewsCategoryEvent
	req.Category = &event
	return s.updateNewsInternal(ctx, id, authorID, req, &event)
}

// DeleteFestival deletes a festival post only when its category is EVENT.
func (s *Service) DeleteFestival(ctx context.Context, id int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetNewsByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil || existing.Category == nil || !strings.EqualFold(*existing.Category, string(domain.NewsCategoryEvent)) {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Festival not found: %d", id))
		}
		return s.repo.DeleteNews(txCtx, id)
	})
}

// DeleteNews deletes a news or festival post by ID without restricting category.
func (s *Service) DeleteNews(ctx context.Context, id int64) error {
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		existing, err := s.repo.GetNewsByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if existing == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("News post not found: %d", id))
		}
		return s.repo.DeleteNews(txCtx, id)
	})
}

func (s *Service) applyNewsRequest(
	ctx context.Context,
	rec *NewsWriteRecord,
	req NewsPostRequest,
	authorOverride *int64,
	existingID *int64,
	fallbackToTitle bool,
	now time.Time,
) error {
	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		rec.Title = &trimmed
	}

	var rawSlug *string
	if req.Slug != nil && strings.TrimSpace(*req.Slug) != "" {
		rawSlug = req.Slug
	} else if fallbackToTitle {
		rawSlug = req.Title
	}
	if rawSlug != nil {
		baseSlug := slugifyVietnamese(rawSlug, now)
		unique, err := s.ensureUniqueSlug(ctx, baseSlug, existingID)
		if err != nil {
			return err
		}
		rec.Slug = &unique
	}

	if req.ThumbnailURL != nil {
		v := *req.ThumbnailURL
		rec.ThumbnailURL = &v
	}
	if req.Summary != nil {
		v := *req.Summary
		rec.Summary = &v
	}
	if req.Content != nil {
		v := *req.Content
		rec.Content = &v
	}
	if req.Category != nil {
		v := string(*req.Category)
		rec.Category = &v
	}

	effectiveAuthorID := req.AuthorID
	if authorOverride != nil {
		effectiveAuthorID = authorOverride
	}
	if effectiveAuthorID != nil {
		exists, err := s.catalogLookup.UserExists(ctx, *effectiveAuthorID)
		if err != nil {
			return err
		}
		if !exists {
			return domain.NewResourceNotFoundException(fmt.Sprintf("Author not found: %d", *effectiveAuthorID))
		}
		v := *effectiveAuthorID
		rec.AuthorID = &v
	}
	if req.ViewCount != nil {
		v := *req.ViewCount
		rec.ViewCount = &v
	}
	if req.IsPublished != nil {
		v := *req.IsPublished
		rec.IsPublished = &v
	}
	if req.EventDate != nil {
		parsed, err := parseOptionalEventDate(*req.EventDate, now.Location())
		if err != nil {
			return err
		}
		rec.EventDate = parsed
	}
	if req.Location != nil {
		trimmed := strings.TrimSpace(*req.Location)
		if len([]rune(trimmed)) > 255 {
			return domain.NewBusinessException("location must not exceed 255 characters")
		}
		if trimmed == "" {
			rec.Location = nil
		} else {
			rec.Location = &trimmed
		}
	}
	if req.Images != nil {
		trimmed := strings.TrimSpace(*req.Images)
		if trimmed == "" {
			rec.Images = nil
		} else {
			rec.Images = &trimmed
		}
	}
	return nil
}

func parseOptionalEventDate(raw string, loc *time.Location) (*time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	} {
		var (
			t   time.Time
			err error
		)
		if layout == time.RFC3339Nano || layout == time.RFC3339 {
			t, err = time.Parse(layout, trimmed)
			if err == nil && loc != nil {
				t = t.In(loc)
			}
		} else {
			t, err = time.ParseInLocation(layout, trimmed, loc)
		}
		if err == nil {
			return &t, nil
		}
	}
	return nil, domain.NewBusinessException("Invalid event_date format (expected YYYY-MM-DD or ISO-8601)")
}

func (s *Service) ensureUniqueSlug(ctx context.Context, baseSlug string, existingID *int64) (string, error) {
	candidate := baseSlug
	for suffix := 2; suffix < maxUniqueSlugAttempts+2; suffix++ {
		var (
			exists bool
			err    error
		)
		if existingID == nil {
			exists, err = s.repo.ExistsNewsBySlug(ctx, candidate)
		} else {
			exists, err = s.repo.ExistsNewsBySlugAndIDNot(ctx, candidate, *existingID)
		}
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s-%d", baseSlug, suffix)
	}
	return "", domain.NewConflictException("Unable to generate unique slug")
}

func mapNewsWriteResponse(id int64, rec NewsWriteRecord) catalog.NewsPostResponse {
	var title, slug, content string
	if rec.Title != nil {
		title = *rec.Title
	}
	if rec.Slug != nil {
		slug = *rec.Slug
	}
	if rec.Content != nil {
		content = *rec.Content
	}
	var createdAt *string
	if !rec.CreatedAt.IsZero() {
		ts := httpx.FormatTimestamp(rec.CreatedAt)
		createdAt = &ts
	}
	var updatedAt *string
	if rec.UpdatedAt != nil && !rec.UpdatedAt.IsZero() {
		ts := httpx.FormatTimestamp(*rec.UpdatedAt)
		updatedAt = &ts
	}
	var eventDate *string
	if rec.EventDate != nil && !rec.EventDate.IsZero() {
		ts := httpx.FormatTimestamp(*rec.EventDate)
		eventDate = &ts
	}
	return catalog.NewsPostResponse{
		ID:           id,
		Title:        title,
		Slug:         slug,
		ThumbnailURL: rec.ThumbnailURL,
		Summary:      rec.Summary,
		Content:      content,
		Category:     rec.Category,
		AuthorID:     rec.AuthorID,
		ViewCount:    rec.ViewCount,
		IsPublished:  rec.IsPublished,
		EventDate:    eventDate,
		Location:     rec.Location,
		Images:       rec.Images,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
	}
}
