package adminops

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/security"

	"github.com/go-chi/chi/v5"
)

const defaultTopMoviesLimit = 5

// Handler exposes all 24 Wave 3B2 Admin Pricing, Combos, Promotions, Users & Dashboard endpoints
// under /api/v1/admin, strictly guarded by ROLE_ADMIN (mirroring BaseAdminController).
type Handler struct {
	svc *Service
	log *slog.Logger
}

// NewHandler creates a Wave 3B2 Handler.
func NewHandler(svc *Service, log *slog.Logger) *Handler {
	if log == nil {
		log = slog.Default()
	}
	return &Handler{svc: svc, log: log}
}

// RegisterRoutes mounts all 24 ADMIN-only routes flat via r.Group (avoiding duplicate Mount("/admin") collisions).
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(ar chi.Router) {
		ar.Use(security.RequireRole("ADMIN"))

		// Price tickets (5 endpoints)
		ar.Get("/admin/price-tickets", h.ListPriceConfigs)
		ar.Get("/admin/price-tickets/{id}", h.GetPriceConfigByID)
		ar.Post("/admin/price-tickets", h.CreatePriceConfig)
		ar.Put("/admin/price-tickets/{id}", h.UpdatePriceConfig)
		ar.Delete("/admin/price-tickets/{id}", h.DeletePriceConfig)

		// Combos / concessions (5 endpoints)
		ar.Get("/admin/combos", h.ListCombos)
		ar.Post("/admin/combos", h.CreateCombo)
		ar.Put("/admin/combos/{id}", h.UpdateCombo)
		ar.Patch("/admin/combos/{id}/stock", h.UpdateComboStock)
		ar.Delete("/admin/combos/{id}", h.DeleteCombo)

		// Promotions (5 endpoints)
		ar.Get("/admin/promotions", h.ListPromotions)
		ar.Get("/admin/promotions/{id}", h.GetPromotionByID)
		ar.Post("/admin/promotions", h.CreatePromotion)
		ar.Put("/admin/promotions/{id}", h.UpdatePromotion)
		ar.Delete("/admin/promotions/{id}", h.DeletePromotion)

		// Users (7 endpoints)
		ar.Get("/admin/users", h.ListUsers)
		ar.Get("/admin/users/{id}", h.GetUserByID)
		ar.Post("/admin/users", h.CreateUser)
		ar.Put("/admin/users/{id}", h.UpdateUser)
		ar.Delete("/admin/users/{id}", h.DeleteUser)
		ar.Put("/admin/users/{id}/ban", h.BanUser)
		ar.Put("/admin/users/{id}/unban", h.UnbanUser)

		// Dashboard (2 endpoints)
		ar.Get("/admin/dashboard/revenue-7days", h.GetRevenueLast7Days)
		ar.Get("/admin/dashboard/top-movies", h.GetTopMovies)
	})
}

// --- Price Tickets ---

func (h *Handler) ListPriceConfigs(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.ListPriceConfigs(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetPriceConfigByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt32(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetPriceConfigByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) CreatePriceConfig(w http.ResponseWriter, r *http.Request) {
	var req PriceConfigRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.CreatePriceConfig(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Created successfully"))
}

func (h *Handler) UpdatePriceConfig(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt32(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req PriceConfigRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.UpdatePriceConfig(r.Context(), id, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Updated successfully"))
}

func (h *Handler) DeletePriceConfig(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt32(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.DeletePriceConfig(r.Context(), id); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Deleted successfully"))
}

// --- Combos / Concessions ---

func (h *Handler) ListCombos(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.ListCombos(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Lấy danh sách combo thành công"))
}

func (h *Handler) CreateCombo(w http.ResponseWriter, r *http.Request) {
	var req ConcessionRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.CreateCombo(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Tạo combo thành công"))
}

func (h *Handler) UpdateCombo(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req ConcessionRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.UpdateCombo(r.Context(), id, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Cập nhật combo thành công"))
}

func (h *Handler) UpdateComboStock(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req ConcessionStockUpdateRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.UpdateComboStock(r.Context(), id, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Cập nhật tồn kho thành công"))
}

func (h *Handler) DeleteCombo(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	hardDeleted, err := h.svc.DeleteCombo(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	msg := "Combo đã có lịch sử đặt vé nên đã chuyển sang trạng thái ngừng bán"
	if hardDeleted {
		msg = "Xóa combo thành công"
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(DeleteComboResult{
		Deleted:     hardDeleted,
		Deactivated: !hardDeleted,
	}, msg))
}

// --- Promotions ---

func (h *Handler) ListPromotions(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.ListPromotions(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetPromotionByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetPromotionByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) CreatePromotion(w http.ResponseWriter, r *http.Request) {
	var req PromotionRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.CreatePromotion(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Created successfully"))
}

func (h *Handler) UpdatePromotion(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req PromotionRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.UpdatePromotion(r.Context(), id, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Updated successfully"))
}

func (h *Handler) DeletePromotion(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.DeletePromotion(r.Context(), id); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Deleted successfully"))
}

// --- Users ---

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.ListUsers(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetUserByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req UserRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.CreateUser(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Created successfully"))
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req UserRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.UpdateUser(r.Context(), actorIDFromRequest(r), id, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Updated successfully"))
}

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.DeleteUser(r.Context(), actorIDFromRequest(r), id); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Deleted successfully"))
}

func (h *Handler) BanUser(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.BanUser(r.Context(), actorIDFromRequest(r), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "User banned"))
}

func (h *Handler) UnbanUser(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.UnbanUser(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "User unbanned"))
}

// --- Dashboard ---

func (h *Handler) GetRevenueLast7Days(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.GetRevenueLast7Days(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetTopMovies(w http.ResponseWriter, r *http.Request) {
	limit, err := parseLimitQuery(r)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetTopMovies(r.Context(), limit)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

// --- Helpers ---

func actorIDFromRequest(r *http.Request) *int64 {
	p := security.PrincipalFromContext(r.Context())
	if p == nil {
		return nil
	}
	id := p.ID
	return &id
}

func parsePathInt32(r *http.Request, key string) (int32, error) {
	raw := chi.URLParam(r, key)
	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, &httpx.MethodParamValidationError{Errors: []string{fmt.Sprintf("%s: invalid integer", key)}}
	}
	return int32(v), nil
}

func parsePathInt64(r *http.Request, key string) (int64, error) {
	raw := chi.URLParam(r, key)
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, &httpx.MethodParamValidationError{Errors: []string{fmt.Sprintf("%s: invalid integer", key)}}
	}
	return v, nil
}

func parseLimitQuery(r *http.Request) (int, error) {
	values, exists := r.URL.Query()["limit"]
	if !exists || len(values) == 0 {
		return defaultTopMoviesLimit, nil
	}
	raw := values[0]
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, &httpx.MethodParamValidationError{Errors: []string{"limit: invalid integer"}}
	}
	return v, nil
}
