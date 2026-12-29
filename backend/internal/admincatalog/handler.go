package admincatalog

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"

	"cinema-hub-backend-go/internal/catalog"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/security"

	"github.com/go-chi/chi/v5"
)

const (
	defaultPageNumber = 0
	defaultPageSize   = 10
)

// Handler exposes all 32 Wave 3A Admin Catalog & Content endpoints under /api/v1/admin,
// strictly guarded by ROLE_ADMIN (mirroring BaseAdminController).
type Handler struct {
	svc *Service
	log *slog.Logger
}

// NewHandler creates a Wave 3A Handler.
func NewHandler(svc *Service, log *slog.Logger) *Handler {
	if log == nil {
		log = slog.Default()
	}
	return &Handler{svc: svc, log: log}
}

// RegisterRoutes mounts all 32 ADMIN-only routes flat under /api/v1/admin via r.Group
// (avoiding duplicate chi Mount("/admin") collisions across admin route registrars).
// Static movie routes are explicitly registered before /movies/{id}.
// GET /festivals/{id} is intentionally omitted to match AdminFestivalController.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(ar chi.Router) {
		ar.Use(security.RequireRole("ADMIN"))

		// Actors (5 endpoints)
		ar.Get("/admin/actors", h.ListActors)
		ar.Get("/admin/actors/{id}", h.GetActorByID)
		ar.Post("/admin/actors", h.CreateActor)
		ar.Put("/admin/actors/{id}", h.UpdateActor)
		ar.Delete("/admin/actors/{id}", h.DeleteActor)

		// Directors (5 endpoints)
		ar.Get("/admin/directors", h.ListDirectors)
		ar.Get("/admin/directors/{id}", h.GetDirectorByID)
		ar.Post("/admin/directors", h.CreateDirector)
		ar.Put("/admin/directors/{id}", h.UpdateDirector)
		ar.Delete("/admin/directors/{id}", h.DeleteDirector)

		// Genres (5 endpoints)
		ar.Get("/admin/genres", h.ListGenres)
		ar.Get("/admin/genres/{id}", h.GetGenreByID)
		ar.Post("/admin/genres", h.CreateGenre)
		ar.Put("/admin/genres/{id}", h.UpdateGenre)
		ar.Delete("/admin/genres/{id}", h.DeleteGenre)

		// Movies (8 endpoints — static routes before {id})
		ar.Get("/admin/movies", h.GetMovies)
		ar.Get("/admin/movies/now-playing", h.GetNowPlayingMovies)
		ar.Get("/admin/movies/upcoming", h.GetUpcomingMovies)
		ar.Get("/admin/movies/search", h.SearchMovies)
		ar.Get("/admin/movies/{id}", h.GetMovieByID)
		ar.Post("/admin/movies", h.CreateMovie)
		ar.Put("/admin/movies/{id}", h.UpdateMovie)
		ar.Delete("/admin/movies/{id}", h.DeleteMovie)

		// News (5 endpoints)
		ar.Get("/admin/news", h.ListAllNews)
		ar.Get("/admin/news/{id}", h.GetNewsByID)
		ar.Post("/admin/news", h.CreateNews)
		ar.Put("/admin/news/{id}", h.UpdateNews)
		ar.Delete("/admin/news/{id}", h.DeleteNews)

		// Festivals (4 endpoints)
		ar.Get("/admin/festivals", h.ListFestivals)
		ar.Post("/admin/festivals", h.CreateFestival)
		ar.Put("/admin/festivals/{id}", h.UpdateFestival)
		ar.Delete("/admin/festivals/{id}", h.DeleteFestival)
	})
}

// --- Actors ---

func (h *Handler) ListActors(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.ListActors(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetActorByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetActorByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) CreateActor(w http.ResponseWriter, r *http.Request) {
	var req PersonRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.CreateActor(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Created successfully"))
}

func (h *Handler) UpdateActor(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req PersonRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.UpdateActor(r.Context(), id, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Updated successfully"))
}

func (h *Handler) DeleteActor(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.DeleteActor(r.Context(), id); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Deleted successfully"))
}

// --- Directors ---

func (h *Handler) ListDirectors(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.ListDirectors(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetDirectorByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetDirectorByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) CreateDirector(w http.ResponseWriter, r *http.Request) {
	var req PersonRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.CreateDirector(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Created successfully"))
}

func (h *Handler) UpdateDirector(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req PersonRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.UpdateDirector(r.Context(), id, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Updated successfully"))
}

func (h *Handler) DeleteDirector(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.DeleteDirector(r.Context(), id); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Deleted successfully"))
}

// --- Genres ---

func (h *Handler) ListGenres(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.ListGenres(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetGenreByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt32(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetGenreByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) CreateGenre(w http.ResponseWriter, r *http.Request) {
	var req GenreRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.CreateGenre(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Created successfully"))
}

func (h *Handler) UpdateGenre(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt32(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req GenreRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.UpdateGenre(r.Context(), id, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Updated successfully"))
}

func (h *Handler) DeleteGenre(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt32(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.DeleteGenre(r.Context(), id); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Deleted successfully"))
}

// --- Movies ---

func (h *Handler) GetMovies(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, size, err := parsePagination(q)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	status, err := catalog.ParseMovieStatus(q.Get("status"))
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetMovies(r.Context(), status, page, size)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetNowPlayingMovies(w http.ResponseWriter, r *http.Request) {
	page, size, err := parsePagination(r.URL.Query())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	st := domain.MovieStatusNowShowing
	resp, err := h.svc.GetMovies(r.Context(), &st, page, size)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetUpcomingMovies(w http.ResponseWriter, r *http.Request) {
	page, size, err := parsePagination(r.URL.Query())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	st := domain.MovieStatusComingSoon
	resp, err := h.svc.GetMovies(r.Context(), &st, page, size)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) SearchMovies(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, size, err := parsePagination(q)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}

	var filter catalog.MovieSearchFilter
	if q.Has("keyword") {
		kw := q.Get("keyword")
		filter.Keyword = &kw
	}
	if genreID, err := parseOptionalInt32(q, "genreId"); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	} else {
		filter.GenreID = genreID
	}
	if rawType := q.Get("type"); rawType != "" {
		parsed, err := domain.ParseMovieType(rawType)
		if err != nil {
			httpx.WriteError(w, r, h.log, methodParamErr("type: invalid movie type"))
			return
		}
		filter.Type = &parsed
	}
	if q.Has("country") {
		country := q.Get("country")
		filter.Country = &country
	}
	if year, err := parseOptionalInt32(q, "year"); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	} else {
		filter.Year = year
	}

	resp, err := h.svc.SearchMovies(r.Context(), filter, page, size)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetMovieByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetMovieByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) CreateMovie(w http.ResponseWriter, r *http.Request) {
	var req MovieCreateRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.CreateMovie(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Created successfully"))
}

func (h *Handler) UpdateMovie(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req MovieUpdateRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.UpdateMovie(r.Context(), id, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Updated successfully"))
}

func (h *Handler) DeleteMovie(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.DeleteMovie(r.Context(), id); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Deleted successfully"))
}

// --- News ---

func (h *Handler) ListAllNews(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.ListAllNews(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetNewsByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetNewsByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) CreateNews(w http.ResponseWriter, r *http.Request) {
	principal := requirePrincipal(w, r)
	if principal == nil {
		return
	}
	var req NewsPostRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	authorID := principal.ID
	resp, err := h.svc.CreateNews(r.Context(), &authorID, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Created successfully"))
}

func (h *Handler) UpdateNews(w http.ResponseWriter, r *http.Request) {
	principal := requirePrincipal(w, r)
	if principal == nil {
		return
	}
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req NewsPostRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	authorID := principal.ID
	resp, err := h.svc.UpdateNews(r.Context(), id, &authorID, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Updated successfully"))
}

func (h *Handler) DeleteNews(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.DeleteNews(r.Context(), id); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Deleted successfully"))
}

// --- Festivals ---

func (h *Handler) ListFestivals(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.ListFestivals(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) CreateFestival(w http.ResponseWriter, r *http.Request) {
	principal := requirePrincipal(w, r)
	if principal == nil {
		return
	}
	var req NewsPostRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	authorID := principal.ID
	resp, err := h.svc.CreateFestival(r.Context(), &authorID, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Created successfully"))
}

func (h *Handler) UpdateFestival(w http.ResponseWriter, r *http.Request) {
	principal := requirePrincipal(w, r)
	if principal == nil {
		return
	}
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req NewsPostRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	authorID := principal.ID
	resp, err := h.svc.UpdateFestival(r.Context(), id, &authorID, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Updated successfully"))
}

func (h *Handler) DeleteFestival(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.DeleteFestival(r.Context(), id); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Deleted successfully"))
}

// --- Parameter helpers ---

func requirePrincipal(w http.ResponseWriter, r *http.Request) *security.AuthPrincipal {
	p := security.PrincipalFromContext(r.Context())
	if p == nil || !p.Active {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return nil
	}
	return p
}

func methodParamErr(msg string) *httpx.MethodParamValidationError {
	return &httpx.MethodParamValidationError{Errors: []string{msg}}
}

func parsePagination(q url.Values) (page, size int, err error) {
	page = defaultPageNumber
	size = defaultPageSize
	if raw := q.Get("page"); raw != "" {
		parsed, parseErr := strconv.Atoi(raw)
		if parseErr != nil {
			return 0, 0, methodParamErr("page: invalid integer")
		}
		page = parsed
	}
	if raw := q.Get("size"); raw != "" {
		parsed, parseErr := strconv.Atoi(raw)
		if parseErr != nil {
			return 0, 0, methodParamErr("size: invalid integer")
		}
		size = parsed
	}
	return page, size, nil
}

func parsePathInt64(r *http.Request, key string) (int64, error) {
	raw := chi.URLParam(r, key)
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, methodParamErr(fmt.Sprintf("%s: invalid integer", key))
	}
	return v, nil
}

func parsePathInt32(r *http.Request, key string) (int32, error) {
	raw := chi.URLParam(r, key)
	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, methodParamErr(fmt.Sprintf("%s: invalid integer", key))
	}
	return int32(v), nil
}

func parseOptionalInt32(values url.Values, key string) (*int32, error) {
	raw := values.Get(key)
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return nil, methodParamErr(fmt.Sprintf("%s: invalid integer", key))
	}
	out := int32(v)
	return &out, nil
}
