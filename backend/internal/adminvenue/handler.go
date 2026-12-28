package adminvenue

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/security"

	"github.com/go-chi/chi/v5"
)

// Handler exposes all 25 Wave 3B1 Admin Venue & Scheduling endpoints under /api/v1/admin,
// strictly guarded by ROLE_ADMIN (mirroring BaseAdminController).
type Handler struct {
	svc *Service
	log *slog.Logger
}

// NewHandler creates a Wave 3B1 Handler.
func NewHandler(svc *Service, log *slog.Logger) *Handler {
	if log == nil {
		log = slog.Default()
	}
	return &Handler{svc: svc, log: log}
}

// RegisterRoutes mounts all 25 ADMIN-only venue & scheduling routes flat under /api/v1/admin via r.Group
// (avoiding duplicate chi Mount("/admin") collisions across admin route registrars).
// Static sub-paths (/admin/cinemas/city/{city}, /admin/screen-seats/room/{roomId}) are registered before {id} siblings.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(ar chi.Router) {
		ar.Use(security.RequireRole("ADMIN"))

		// Cinemas (7 endpoints)
		ar.Get("/admin/cinemas", h.ListCinemas)
		ar.Get("/admin/cinemas/city/{city}", h.ListCinemasByCity)
		ar.Get("/admin/cinemas/{id}", h.GetCinemaByID)
		ar.Post("/admin/cinemas", h.CreateCinema)
		ar.Put("/admin/cinemas/{id}", h.UpdateCinema)
		ar.Get("/admin/cinemas/{id}/delete-preview", h.PreviewDeleteCinema)
		ar.Delete("/admin/cinemas/{id}", h.DeleteCinema)

		// Screens / Rooms (6 endpoints)
		ar.Get("/admin/screens", h.ListRooms)
		ar.Get("/admin/screens/{id}", h.GetRoomByID)
		ar.Post("/admin/screens", h.CreateRoom)
		ar.Put("/admin/screens/{id}", h.UpdateRoom)
		ar.Get("/admin/screens/{id}/delete-preview", h.PreviewDeleteRoom)
		ar.Delete("/admin/screens/{id}", h.DeleteRoom)

		// Screen Seats (6 endpoints)
		ar.Get("/admin/screen-seats", h.ListSeats)
		ar.Get("/admin/screen-seats/room/{roomId}", h.ListSeatsByRoom)
		ar.Get("/admin/screen-seats/{id}", h.GetSeatByID)
		ar.Post("/admin/screen-seats", h.CreateSeat)
		ar.Put("/admin/screen-seats/{id}", h.UpdateSeat)
		ar.Delete("/admin/screen-seats/{id}", h.DeleteSeat)

		// Seat Types (1 endpoint)
		ar.Get("/admin/seat-types", h.ListSeatTypes)

		// Showtimes (5 endpoints)
		ar.Get("/admin/showtimes", h.ListShowtimes)
		ar.Get("/admin/showtimes/{id}", h.GetShowtimeByID)
		ar.Post("/admin/showtimes", h.CreateShowtime)
		ar.Put("/admin/showtimes/{id}", h.UpdateShowtime)
		ar.Delete("/admin/showtimes/{id}", h.DeleteShowtime)
	})
}

// --- Cinemas ---

func (h *Handler) ListCinemas(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.ListCinemas(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) ListCinemasByCity(w http.ResponseWriter, r *http.Request) {
	city := chi.URLParam(r, "city")
	resp, err := h.svc.ListCinemasByCity(r.Context(), city)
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

func (h *Handler) CreateCinema(w http.ResponseWriter, r *http.Request) {
	var req CinemaRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.CreateCinema(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Created successfully"))
}

func (h *Handler) UpdateCinema(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req CinemaRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.UpdateCinema(r.Context(), id, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Updated successfully"))
}

func (h *Handler) PreviewDeleteCinema(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.PreviewDeleteCinema(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Delete preview"))
}

func (h *Handler) DeleteCinema(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.DeleteCinema(r.Context(), id); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Deleted successfully"))
}

// --- Screens / Rooms ---

func (h *Handler) ListRooms(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.ListRooms(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetRoomByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetRoomByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var req RoomRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.CreateRoom(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Created successfully"))
}

func (h *Handler) UpdateRoom(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req RoomRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.UpdateRoom(r.Context(), id, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Updated successfully"))
}

func (h *Handler) PreviewDeleteRoom(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.PreviewDeleteRoom(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Delete preview"))
}

func (h *Handler) DeleteRoom(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.DeleteRoom(r.Context(), id); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Deleted successfully"))
}

// --- Screen Seats ---

func (h *Handler) ListSeats(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.ListSeats(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) ListSeatsByRoom(w http.ResponseWriter, r *http.Request) {
	roomID, err := parsePathInt64(r, "roomId")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.ListSeatsByRoom(r.Context(), roomID)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) GetSeatByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.GetSeatByID(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

func (h *Handler) CreateSeat(w http.ResponseWriter, r *http.Request) {
	var req SeatRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.CreateSeat(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Created successfully"))
}

func (h *Handler) UpdateSeat(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req SeatRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.UpdateSeat(r.Context(), id, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Updated successfully"))
}

func (h *Handler) DeleteSeat(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.DeleteSeat(r.Context(), id); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Deleted successfully"))
}

// --- Seat Types ---

func (h *Handler) ListSeatTypes(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.ListSeatTypes(r.Context())
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Success"))
}

// --- Showtimes ---

func (h *Handler) ListShowtimes(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.ListShowtimes(r.Context())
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

func (h *Handler) CreateShowtime(w http.ResponseWriter, r *http.Request) {
	var req ShowtimeCreateRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.CreateShowtime(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, httpx.NewSuccess(resp, "Tạo suất chiếu thành công"))
}

func (h *Handler) UpdateShowtime(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	var req ShowtimeRequest
	if err := httpx.DecodeJSONWithWriter(w, r, &req); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := req.Validate(); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	resp, err := h.svc.UpdateShowtime(r.Context(), id, req)
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccess(resp, "Cập nhật suất chiếu thành công"))
}

func (h *Handler) DeleteShowtime(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathInt64(r, "id")
	if err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	if err := h.svc.DeleteShowtime(r.Context(), id); err != nil {
		httpx.WriteError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.NewSuccessNoData("Xóa suất chiếu thành công"))
}

func parsePathInt64(r *http.Request, key string) (int64, error) {
	raw := chi.URLParam(r, key)
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, &httpx.MethodParamValidationError{Errors: []string{fmt.Sprintf("%s: invalid integer", key)}}
	}
	return v, nil
}
