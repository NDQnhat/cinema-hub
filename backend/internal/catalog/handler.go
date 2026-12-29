package catalog

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/security"

	"github.com/go-chi/chi/v5"
)

const maxFormBodyBytes = 64 << 10

// Handler exposes all 27 Wave 1 catalog, content, and client action endpoints on chi.Router.
type Handler struct {
	svc *Service
	log *slog.Logger
}

// NewHandler creates a catalog Handler.
func NewHandler(svc *Service, log *slog.Logger) *Handler {
	if log == nil {
		log = slog.Default()
	}
	return &Handler{svc: svc, log: log}
}

// RegisterRoutes mounts all 27 Wave 1 routes flat under /api/v1.
// Static routes are explicitly registered before dynamic {id} routes.
func (h *Handler) RegisterRoutes(r chi.Router) {
	// Movies + News (9 public routes)
	r.Get("/movies", h.GetMovies)
	r.Get("/movies/news", h.GetAllNews)
	r.Get("/movies/news/category/{category}", h.GetNewsByCategory)
	r.Get("/movies/news/{id}", h.GetNewsByID)
	r.Get("/movies/coming-soon", h.GetComingSoonMovies)
	r.Get("/movies/sort-by-duration", h.GetMoviesSortedByDuration)
	r.Get("/movies/by-type", h.GetMoviesByType)
	r.Get("/movies/search", h.SearchMovies)
	r.Get("/movies/{id}", h.GetMovieByID)

	// Genres (2 public routes)
	r.Get("/genres", h.GetAllGenres)
	r.Get("/genres/{id}", h.GetGenreByID)

	// Cinemas (4 public routes)
	r.Get("/cinemas/city/{city}", h.GetCinemasByCity)
	r.Get("/cinemas/nearby", h.GetNearbyCinemas)
	r.Get("/cinemas", h.GetAllCinemas)
	r.Get("/cinemas/{id}", h.GetCinemaByID)

	// Showtimes (4 public routes)
	r.Get("/showtimes/by-movie/dates", h.GetShowtimeDatesByMovie)
	r.Get("/showtimes/by-movie", h.GetShowtimesByMovieAndDate)
	r.Get("/showtimes/by-cinema", h.GetShowtimesByCinemaAndDate)
	r.Get("/showtimes/{id}", h.GetShowtimeByID)

	// Combos (1 public, 2 ROLE_USER)
	r.Get("/combos", h.GetCombos)
	r.With(security.RequireRole("USER")).Post("/combos/add-to-booking", h.AddComboToBooking)
	r.With(security.RequireRole("USER")).Put("/combos/booking/{bookingId}", h.ReplaceBookingCombos)

	// Reviews (1 ROLE_USER, 1 public)
	r.With(security.RequireRole("USER")).Post("/reviews", h.CreateReview)
	r.Get("/reviews/movie/{movieId}", h.GetReviewsByMovie)

	// Promotions (1 public, 3 ROLE_USER)
	r.Get("/promotions/public", h.GetPublicPromotions)
	r.With(security.RequireRole("USER")).Post("/promotions/apply", h.ApplyPromotion)
	r.With(security.RequireRole("USER")).Post("/promotions/save", h.SaveUserPromotion)
	r.With(security.RequireRole("USER")).Get("/promotions/saved", h.GetUserPromotions)
}

func (h *Handler) GetMovies(w http.ResponseWriter, r *http.Request) {
	page, size, err := parsePagination(r.URL.Query())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	status, err := parseMovieStatus(r.URL.Query().Get("status"))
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

func (h *Handler) GetComingSoonMovies(w http.ResponseWriter, r *http.Request) {
	page, size, err := parsePagination(r.URL.Query())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetComingSoonMovies(r.Context(), page, size)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetMoviesSortedByDuration(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, size, err := parsePagination(q)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	order := q.Get("order")
	if order == "" {
		order = "asc"
	}
	resp, err := h.svc.GetMoviesSortedByDuration(r.Context(), order, page, size)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetMoviesByType(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	rawType, err := requireParam(q, "type")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	movieType, err := domain.ParseMovieType(rawType)
	if err != nil {
		httpx.WriteError(w, r, h.log, methodParamErr("type: invalid movie type"))
		return
	}
	page, size, err := parsePagination(q)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetMoviesByType(r.Context(), movieType, page, size)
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

	var filter MovieSearchFilter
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

func (h *Handler) GetAllGenres(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.GetAllGenres(r.Context())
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

func (h *Handler) GetAllCinemas(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.GetAllCinemas(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetCinemaByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetCinemaByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetCinemasByCity(w http.ResponseWriter, r *http.Request) {
	city := chi.URLParam(r, "city")
	resp, err := h.svc.GetCinemasByCity(r.Context(), city)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetNearbyCinemas(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lat, err := parseRequiredFloat64(q, "lat")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if lat < -90 || lat > 90 {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException("lat must be between -90 and 90"))
		return
	}
	lng, err := parseRequiredFloat64(q, "lng")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if lng < -180 || lng > 180 {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException("lng must be between -180 and 180"))
		return
	}
	radius, err := parseOptionalFloat64(q, "radius")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if radius != nil && *radius < 0 {
		httpx.WriteError(w, r, h.log, domain.NewBusinessException("radius must be greater than or equal to 0"))
		return
	}
	resp, err := h.svc.GetNearbyCinemas(r.Context(), lat, lng, radius)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetShowtimeByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetShowtimeByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetShowtimesByMovieAndDate(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	movieID, err := parseRequiredInt64(q, "movieId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	date, err := parseRequiredDate(q, "date")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetShowtimesByMovieAndDate(r.Context(), movieID, date)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetShowtimeDatesByMovie(w http.ResponseWriter, r *http.Request) {
	movieID, err := parseRequiredInt64(r.URL.Query(), "movieId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetShowtimeDatesByMovie(r.Context(), movieID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetShowtimesByCinemaAndDate(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	cinemaID, err := parseRequiredInt64(q, "cinemaId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	date, err := parseRequiredDate(q, "date")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetShowtimesByCinemaAndDate(r.Context(), cinemaID, date)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetCombos(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.GetCombos(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) AddComboToBooking(w http.ResponseWriter, r *http.Request) {
	principal := requirePrincipal(w, r)
	if principal == nil {
		return
	}
	params, err := readQueryAndFormParams(w, r)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	bookingID, err := parseRequiredInt64(params, "bookingId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	concessionID, err := parseRequiredInt64(params, "concessionId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	quantity, err := parseRequiredInt(params, "quantity")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if quantity < 1 {
		httpx.WriteError(w, r, h.log, methodParamErr("quantity: must be greater than or equal to 1"))
		return
	}
	if err := h.svc.AddComboToBooking(r.Context(), bookingID, principal.ID, concessionID, quantity); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Thêm combo thành công"))
}

func (h *Handler) ReplaceBookingCombos(w http.ResponseWriter, r *http.Request) {
	principal := requirePrincipal(w, r)
	if principal == nil {
		return
	}
	bookingID, err := parsePathInt64(r, "bookingId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req ReplaceBookingCombosRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.ReplaceBookingCombos(r.Context(), bookingID, principal.ID, req.Items); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Cập nhật combo thành công"))
}

func (h *Handler) CreateReview(w http.ResponseWriter, r *http.Request) {
	principal := requirePrincipal(w, r)
	if principal == nil {
		return
	}
	var req ReviewRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := validateReviewRequest(&req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	// Never trust req.UserID; req.IsSpoiler is intentionally ignored to match ReviewController.java:36-37.
	resp, err := h.svc.CreateReview(r.Context(), principal.ID, *req.MovieID, *req.Rating, req.Comment)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Đánh giá thành công"))
}

func (h *Handler) GetReviewsByMovie(w http.ResponseWriter, r *http.Request) {
	movieID, err := parsePathInt64(r, "movieId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetReviewsByMovie(r.Context(), movieID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetPublicPromotions(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.GetPublicPromotions(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) ApplyPromotion(w http.ResponseWriter, r *http.Request) {
	principal := requirePrincipal(w, r)
	if principal == nil {
		return
	}
	params, err := readQueryAndFormParams(w, r)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	bookingID, err := parseRequiredInt64(params, "bookingId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	code, err := requireNonBlankParam(params, "code")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.ApplyPromotion(r.Context(), bookingID, principal.ID, code)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, promotionAppliedMessage))
}

func (h *Handler) SaveUserPromotion(w http.ResponseWriter, r *http.Request) {
	principal := requirePrincipal(w, r)
	if principal == nil {
		return
	}
	params, err := readQueryAndFormParams(w, r)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	promoTitle, err := requireNonBlankParam(params, "promoTitle")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.SaveUserPromotion(r.Context(), principal.ID, promoTitle); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Đã lưu ưu đãi thành công"))
}

func (h *Handler) GetUserPromotions(w http.ResponseWriter, r *http.Request) {
	principal := requirePrincipal(w, r)
	if principal == nil {
		return
	}
	resp, err := h.svc.GetUserPromotions(r.Context(), principal.ID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetAllNews(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.GetPublishedNews(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetNewsByCategory(w http.ResponseWriter, r *http.Request) {
	rawCat := chi.URLParam(r, "category")
	cat, err := domain.ParseNewsCategory(rawCat)
	if err != nil {
		httpx.WriteError(w, r, h.log, methodParamErr("category: invalid news category"))
		return
	}
	resp, err := h.svc.GetPublishedNewsByCategory(r.Context(), cat)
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
	resp, err := h.svc.GetPublishedNewsByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func requirePrincipal(w http.ResponseWriter, r *http.Request) *security.AuthPrincipal {
	p := security.PrincipalFromContext(r.Context())
	if p == nil || !p.Active {
		security.WriteAuthEntryPoint(w, r, "Authentication required")
		return nil
	}
	return p
}

func validateReviewRequest(req *ReviewRequest) error {
	var errs []string
	if err := httpx.ValidateStruct(req); err != nil {
		var ve *httpx.ValidationError
		if errors.As(err, &ve) {
			errs = append(errs, ve.Errors...)
		} else {
			return err
		}
	}
	if req.Comment != "" && strings.TrimSpace(req.Comment) == "" {
		errs = append(errs, "comment: không được để trống")
	}
	if len(errs) > 0 {
		return &httpx.ValidationError{Errors: errs}
	}
	return nil
}

// readQueryAndFormParams merges URL query params with application/x-www-form-urlencoded body params
// (capped at 64 KiB) in a single body read so multi-param POST endpoints work identically to Spring @RequestParam.
func readQueryAndFormParams(w http.ResponseWriter, r *http.Request) (url.Values, error) {
	merged := url.Values{}
	for k, vals := range r.URL.Query() {
		cp := make([]string, len(vals))
		copy(cp, vals)
		merged[k] = cp
	}
	ct := r.Header.Get("Content-Type")
	if ct == "" || r.Body == nil {
		return merged, nil
	}
	mediaType, _, err := mime.ParseMediaType(ct)
	if err != nil || !strings.EqualFold(mediaType, "application/x-www-form-urlencoded") {
		return merged, nil
	}
	limited := http.MaxBytesReader(w, r.Body, maxFormBodyBytes)
	rawBody, err := io.ReadAll(limited)
	if err != nil {
		return nil, &httpx.BadRequestBodyError{Cause: err}
	}
	formVals, err := url.ParseQuery(string(rawBody))
	if err != nil {
		return nil, &httpx.BadRequestBodyError{Cause: err}
	}
	for k, vals := range formVals {
		if !merged.Has(k) {
			merged[k] = vals
		}
	}
	return merged, nil
}

func methodParamErr(msg string) *httpx.MethodParamValidationError {
	return &httpx.MethodParamValidationError{Errors: []string{msg}}
}

func requireParam(values url.Values, key string) (string, error) {
	if !values.Has(key) {
		return "", &httpx.MissingParamError{Param: key}
	}
	raw := values.Get(key)
	if raw == "" {
		return "", &httpx.MissingParamError{Param: key}
	}
	return raw, nil
}

func requireNonBlankParam(values url.Values, key string) (string, error) {
	if !values.Has(key) {
		return "", &httpx.MissingParamError{Param: key}
	}
	raw := values.Get(key)
	if strings.TrimSpace(raw) == "" {
		return "", methodParamErr(fmt.Sprintf("%s: must not be blank", key))
	}
	return raw, nil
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

func parseRequiredInt64(values url.Values, key string) (int64, error) {
	raw, err := requireParam(values, key)
	if err != nil {
		return 0, err
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, methodParamErr(fmt.Sprintf("%s: invalid integer", key))
	}
	return v, nil
}

func parseRequiredInt(values url.Values, key string) (int, error) {
	raw, err := requireParam(values, key)
	if err != nil {
		return 0, err
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, methodParamErr(fmt.Sprintf("%s: invalid integer", key))
	}
	return v, nil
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

func parseRequiredFloat64(values url.Values, key string) (float64, error) {
	raw, err := requireParam(values, key)
	if err != nil {
		return 0, err
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, methodParamErr(fmt.Sprintf("%s: invalid number", key))
	}
	return v, nil
}

func parseOptionalFloat64(values url.Values, key string) (*float64, error) {
	raw := values.Get(key)
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return nil, methodParamErr(fmt.Sprintf("%s: invalid number", key))
	}
	return &v, nil
}

func parseRequiredDate(values url.Values, key string) (time.Time, error) {
	raw, err := requireParam(values, key)
	if err != nil {
		return time.Time{}, err
	}
	t, err := time.ParseInLocation(localDateLayout, raw, time.Local)
	if err != nil {
		return time.Time{}, methodParamErr(fmt.Sprintf("%s: invalid date (expected YYYY-MM-DD)", key))
	}
	return t, nil
}
