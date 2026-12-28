package server

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"time"

	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/mail"
	"cinema-hub-backend-go/internal/security"

	"github.com/go-chi/chi/v5"
)

const (
	// APIBasePath matches server.servlet.context-path=/api/v1.
	APIBasePath = "/api/v1"
)

// RouteRegistrar allows later domain waves to plug controllers into /api/v1.
type RouteRegistrar interface {
	RegisterRoutes(r chi.Router)
}

// DBHealthPinger abstracts *sql.DB for actuator health/metrics and testability.
type DBHealthPinger interface {
	PingContext(ctx context.Context) error
	Stats() sql.DBStats
}

// Dependencies wires runtime components into the HTTP router.
type Dependencies struct {
	Config       *config.Config
	DB           DBHealthPinger
	Cache        *cache.Manager
	Mail         *mail.Service
	JWT          *security.JWTService
	UserLoader   security.UserLoader
	Logger       *slog.Logger
	StartedAt    time.Time
	RateLimitNow func() time.Time
	Registrars   []RouteRegistrar
}

// NewRouter builds the chi router under /api/v1 with full middleware chain,
// Wave 0 actuator endpoints, JSON 404/405 handlers, and RouteRegistrar hooks.
func NewRouter(deps Dependencies) http.Handler {
	cfg := deps.Config
	if cfg == nil {
		cfg = &config.Config{
			CORSAllowedOrigins: append([]string(nil), config.DefaultCORSAllowedOrigins...),
		}
	}
	log := deps.Logger
	if log == nil {
		log = slog.Default()
	}
	startedAt := deps.StartedAt
	if startedAt.IsZero() {
		startedAt = time.Now()
	}

	r := chi.NewRouter()

	// Exact middleware order matching Wave 0 architecture plan:
	// RequestID -> Logger -> Recoverer -> SecurityHeaders -> CORS -> Compress -> NoCache -> AuthRateLimit -> OptionalAuth
	r.Use(httpx.RequestID)
	r.Use(httpx.Logger(log))
	r.Use(httpx.Recoverer(log))
	r.Use(httpx.SecurityHeaders)
	r.Use(httpx.CORS(cfg.CORSAllowedOrigins))
	r.Use(httpx.Compress)
	r.Use(httpx.NoCacheAPI)
	r.Use(security.AuthRateLimit(security.AuthRateLimitConfig{
		TrustProxyHeaders: cfg.TrustProxyHeaders,
		TrustProxyHops:    cfg.TrustProxyHops,
		Window:            security.DefaultRateLimitWindow,
		MaxBuckets:        security.DefaultRateLimitMaxBuckets,
		BasePath:          APIBasePath,
		Now:               deps.RateLimitNow,
	}))
	r.Use(security.OptionalAuth(deps.JWT, deps.UserLoader, log))

	notFound := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		httpx.WriteNotFound(w, req, req.URL.Path)
	})
	methodNotAllowed := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		httpx.WriteMethodNotAllowed(w, req)
	})
	r.NotFound(notFound)
	r.MethodNotAllowed(methodNotAllowed)

	actuator := newActuatorHandler(deps.DB, deps.Cache, deps.Mail, startedAt)

	r.Route(APIBasePath, func(api chi.Router) {
		api.NotFound(notFound)
		api.MethodNotAllowed(methodNotAllowed)

		// Wave 0 HTTP routes (exactly 3 endpoints):
		api.Get("/actuator/health", actuator.Health)
		api.With(security.RequireRole("ADMIN")).Get("/actuator/info", actuator.Info)
		api.With(security.RequireRole("ADMIN")).Get("/actuator/metrics", actuator.Metrics)

		for _, reg := range deps.Registrars {
			if reg != nil {
				reg.RegisterRoutes(api)
			}
		}
	})

	return r
}
