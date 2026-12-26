package server

import (
	"context"
	"net/http"
	"runtime"
	"sort"
	"time"

	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/mail"
	"cinema-hub-backend-go/internal/security"
)

const (
	appName    = "cinema-hub-backend-go"
	appVersion = "1.0.0"
)

type actuatorHandler struct {
	db        DBHealthPinger
	cacheMgr  *cache.Manager
	mailSvc   *mail.Service
	startedAt time.Time
}

func newActuatorHandler(db DBHealthPinger, cacheMgr *cache.Manager, mailSvc *mail.Service, startedAt time.Time) *actuatorHandler {
	return &actuatorHandler{
		db:        db,
		cacheMgr:  cacheMgr,
		mailSvc:   mailSvc,
		startedAt: startedAt,
	}
}

type healthComponent struct {
	Status  string         `json:"status"`
	Details map[string]any `json:"details,omitempty"`
}

type healthResponse struct {
	Status     string                     `json:"status"`
	Components map[string]healthComponent `json:"components,omitempty"`
}

type infoResponse struct {
	App infoApp `json:"app"`
}

type infoApp struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	GoVersion string `json:"go_version"`
	StartedAt string `json:"started_at"`
}

type metricsResponse struct {
	Names []string `json:"names"`
}

// Health serves GET /api/v1/actuator/health (public).
// Mirrors management.endpoint.health.show-details=when-authorized and DatabaseHealthIndicator.java:
// unauthenticated callers receive only {"status":"UP|DOWN"}, while authenticated callers
// receive safe db/ping component details without leaking host/credentials/error internals.
func (h *actuatorHandler) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	dbUp := false
	if h.db != nil {
		if err := h.db.PingContext(ctx); err == nil {
			dbUp = true
		}
	}

	status := "DOWN"
	httpStatus := http.StatusServiceUnavailable
	if dbUp {
		status = "UP"
		httpStatus = http.StatusOK
	}

	resp := healthResponse{Status: status}
	if security.PrincipalFromContext(r.Context()) != nil {
		dbDetail := "MySQL Connection is not valid"
		dbStatus := "DOWN"
		if dbUp {
			dbDetail = "MySQL Connection is OK"
			dbStatus = "UP"
		}
		resp.Components = map[string]healthComponent{
			"db": {
				Status: dbStatus,
				Details: map[string]any{
					"database": dbDetail,
				},
			},
			"ping": {
				Status: "UP",
			},
		}
	}

	httpx.WriteJSON(w, httpStatus, resp)
}

// Info serves GET /api/v1/actuator/info (ADMIN only).
// Exposes safe non-secret runtime metadata only.
func (h *actuatorHandler) Info(w http.ResponseWriter, _ *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, infoResponse{
		App: infoApp{
			Name:      appName,
			Version:   appVersion,
			GoVersion: runtime.Version(),
			StartedAt: httpx.FormatTimestamp(h.startedAt),
		},
	})
}

// Metrics serves GET /api/v1/actuator/metrics (ADMIN only) matching Spring Actuator {"names":[...]}.
func (h *actuatorHandler) Metrics(w http.ResponseWriter, _ *http.Request) {
	names := []string{
		"go.goroutines",
		"go.memory.alloc_bytes",
	}
	if h.db != nil {
		names = append(names,
			"db.pool.open_connections",
			"db.pool.idle_connections",
			"db.pool.in_use_connections",
		)
	}
	if h.cacheMgr != nil {
		for _, cName := range h.cacheMgr.Names() {
			names = append(names,
				"cache."+cName+".hits",
				"cache."+cName+".misses",
				"cache."+cName+".evictions",
				"cache."+cName+".size",
			)
		}
	}
	if h.mailSvc != nil {
		names = append(names,
			"mail.queue.depth",
			"mail.sent",
			"mail.failed",
			"mail.skipped",
			"mail.dropped",
		)
	}
	sort.Strings(names)
	httpx.WriteJSON(w, http.StatusOK, metricsResponse{Names: names})
}
