package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cinema-hub-backend-go/internal/admincatalog"
	"cinema-hub-backend-go/internal/adminops"
	"cinema-hub-backend-go/internal/adminvenue"
	"cinema-hub-backend-go/internal/auth"
	"cinema-hub-backend-go/internal/booking"
	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/catalog"
	"cinema-hub-backend-go/internal/cloudinary"
	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/mail"
	"cinema-hub-backend-go/internal/payment"
	"cinema-hub-backend-go/internal/scheduler"
	"cinema-hub-backend-go/internal/security"
	"cinema-hub-backend-go/internal/server"
	"cinema-hub-backend-go/internal/staff"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, ".env"); err != nil {
		slog.Error("server exited with error", "error", err)
		os.Exit(1)
	}
}

func newLogger(cfg *config.Config) *slog.Logger {
	var handler slog.Handler
	if cfg.IsProduction() {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	}
	return slog.New(handler)
}

func run(ctx context.Context, envFile string) error {
	cfg, err := config.Load(envFile)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	log := newLogger(cfg)
	slog.SetDefault(log)

	jwtSvc, err := security.NewJWTService(cfg.JWTSecret, cfg.JWTExpiration(), cfg.JWTRefreshExpiration())
	if err != nil {
		return fmt.Errorf("init jwt service: %w", err)
	}

	db, err := database.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	if cfg.MigrationsEnabled {
		migRes, err := database.RunMigrations(ctx, cfg, cfg.MigrationsDir)
		if err != nil {
			_ = db.Close()
			return fmt.Errorf("run migrations: %w", err)
		}
		log.Info("Database migrations completed", "applied", len(migRes.Applied), "skipped", len(migRes.Skipped))
	}

	cacheMgr := cache.NewManager()
	mailSvc := mail.NewService(cfg, log)
	mailTemplates := mail.NewTemplateRenderer(cfg.MailFromName, cfg.MailSupportEmail)
	passwordEnc := security.NewBCryptEncoder(0)
	shedLock := database.NewShedLock(db, "", database.DefaultLockAtMostFor)
	sched := scheduler.New(shedLock, log)
	userLoader := security.NewSQLUserLoader(db)
	authSvc, otpSvc, bookingSvc, seatHub, registrars := buildRegistrars(db, cfg, log, cacheMgr, mailSvc, mailTemplates, passwordEnc, jwtSvc)

	if err := registerScheduledJobs(sched, authSvc, otpSvc, bookingSvc); err != nil {
		_ = shutdownSequence(log, nil, sched, mailSvc, db.Close)
		return err
	}

	if cfg.SchedulerEnabled {
		sched.Start()
		log.Info("Scheduler started")
	}

	handler := server.NewRouter(server.Dependencies{
		Config:     cfg,
		DB:         db,
		Cache:      cacheMgr,
		Mail:       mailSvc,
		JWT:        jwtSvc,
		UserLoader: userLoader,
		Logger:     log,
		StartedAt:  time.Now(),
		Registrars: registrars,
	})

	httpSrv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.ServerPort),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	// Disconnect live SSE streams immediately on shutdown so httpSrv.Shutdown does not stall for 15s.
	httpSrv.RegisterOnShutdown(seatHub.Close)

	ln, err := net.Listen("tcp", httpSrv.Addr)
	if err != nil {
		_ = shutdownSequence(log, nil, sched, mailSvc, db.Close)
		return fmt.Errorf("listen %s: %w", httpSrv.Addr, err)
	}

	log.Info("Cinema Hub Go backend listening", "addr", ln.Addr().String(), "env", cfg.AppEnv)
	return serveUntilShutdown(ctx, log, ln, httpSrv, sched, mailSvc, db.Close)
}

func registerScheduledJobs(
	sched *scheduler.Scheduler,
	authSvc *auth.Service,
	otpSvc *auth.OTPService,
	bookingSvc *booking.Service,
) error {
	jobs := []scheduler.JobSpec{
		{
			Name:           "purgeExpiredRefreshTokens",
			CronExpr:       "0 0 3 * * *",
			LockAtMostFor:  10 * time.Minute,
			LockAtLeastFor: time.Minute,
			Fn:             authSvc.PurgeExpiredAndRevokedTokens,
		},
		{
			Name:           "purgeExpiredEmailOtps",
			CronExpr:       "0 30 3 * * *",
			LockAtMostFor:  10 * time.Minute,
			LockAtLeastFor: time.Minute,
			Fn:             otpSvc.PurgeStaleOTPs,
		},
		{
			Name:           "releaseExpiredHeldSeats",
			Interval:       60 * time.Second,
			LockAtMostFor:  50 * time.Second,
			LockAtLeastFor: 10 * time.Second,
			Fn:             bookingSvc.ReleaseExpiredHeldSeats,
		},
		{
			Name:           "cancelExpiredBookings",
			Interval:       60 * time.Second,
			LockAtMostFor:  50 * time.Second,
			LockAtLeastFor: 10 * time.Second,
			Fn:             bookingSvc.CancelExpiredBookings,
		},
		{
			Name:           "sendUpcomingShowtimeReminders",
			Interval:       300 * time.Second,
			LockAtMostFor:  240 * time.Second,
			LockAtLeastFor: 30 * time.Second,
			Fn: func(ctx context.Context) error {
				_, err := bookingSvc.SendUpcomingShowtimeReminders(ctx)
				return err
			},
		},
	}
	for _, spec := range jobs {
		if err := sched.Register(spec); err != nil {
			return fmt.Errorf("register %s cron: %w", spec.Name, err)
		}
	}
	return nil
}

func buildRegistrars(
	db *sql.DB,
	cfg *config.Config,
	log *slog.Logger,
	cacheMgr *cache.Manager,
	mailSvc *mail.Service,
	mailTemplates *mail.TemplateRenderer,
	passwordEnc security.PasswordEncoder,
	jwtSvc *security.JWTService,
) (*auth.Service, *auth.OTPService, *booking.Service, *booking.SeatEventHub, []server.RouteRegistrar) {
	authUserRepo := auth.NewSQLUserRepository(db)
	authRefreshRepo := auth.NewSQLRefreshTokenRepository(db)
	authOTPRepo := auth.NewSQLEmailOTPRepository(db)
	authNotifCreator := auth.NewSQLNotificationCreator(db, log)
	otpSvc := auth.NewOTPService(
		db,
		authOTPRepo,
		passwordEnc,
		mailSvc,
		log,
		auth.WithOTPTemplateRenderer(mailTemplates),
	)
	googleVerifier := auth.NewGoogleTokenVerifier(cfg.GoogleClientID, log)
	authSvc := auth.NewService(
		db,
		authUserRepo,
		authRefreshRepo,
		passwordEnc,
		jwtSvc,
		auth.WithOTPService(otpSvc),
		auth.WithGoogleVerifier(googleVerifier),
		auth.WithNotificationCreator(authNotifCreator),
		auth.WithRequireEmailOTP(cfg.AuthRequireEmailOTP),
	)
	authHandler := auth.NewHandler(authSvc, cfg.CookieSecure, log)

	catalogRepo := catalog.NewSQLRepository(db)
	catalogSvc := catalog.NewService(db, catalogRepo, cacheMgr)
	catalogHandler := catalog.NewHandler(catalogSvc, log)

	adminCatalogRepo := admincatalog.NewSQLRepository(db)
	adminCatalogSvc := admincatalog.NewService(db, adminCatalogRepo, catalogSvc, catalogRepo, cacheMgr)
	adminCatalogHandler := admincatalog.NewHandler(adminCatalogSvc, log)

	adminVenueRepo := adminvenue.NewSQLRepository(db)
	adminVenueSvc := adminvenue.NewService(db, adminVenueRepo, catalogSvc, catalogRepo, cacheMgr)
	adminVenueHandler := adminvenue.NewHandler(adminVenueSvc, log)

	adminOpsRepo := adminops.NewSQLRepository(db)
	adminOpsSvc := adminops.NewService(db, adminOpsRepo, passwordEnc)
	adminOpsHandler := adminops.NewHandler(adminOpsSvc, log)

	seatHub := booking.NewSeatEventHub(log)
	bookingRepo := booking.NewSQLRepository(db)
	bookingSvc := booking.NewService(
		db,
		bookingRepo,
		seatHub,
		log,
		booking.WithMailService(mailSvc),
		booking.WithMailTemplates(mailTemplates),
		booking.WithTicketQRCheckinURL(cfg.TicketQRCheckinURL),
	)
	bookingHandler := booking.NewHandler(bookingSvc, seatHub, log)

	cldClient := cloudinary.NewClient(cfg, log)
	cldHandler := cloudinary.NewHandler(cldClient, log)

	payOSClient := payment.NewPayOSClient(cfg, log)
	sePayClient := payment.NewSePayClient(cfg, log)
	paymentRepo := payment.NewSQLRepository(db)
	paymentSvc := payment.NewPaymentService(db, paymentRepo, bookingSvc, payOSClient, sePayClient, cfg, log)
	refundSvc := payment.NewRefundService(db, paymentRepo, bookingSvc, mailSvc, mailTemplates, log, payment.WithRefundCloudinary(cldClient))
	loyaltySvc := payment.NewLoyaltyService(db, paymentRepo, log)
	paymentHandler := payment.NewHandler(paymentSvc, refundSvc, loyaltySvc, log)

	staffRepo := staff.NewSQLRepository(db)
	staffSvc := staff.NewService(db, staffRepo, bookingSvc, adminOpsSvc, passwordEnc, staff.WithLogger(log))
	staffHandler := staff.NewHandler(staffSvc, bookingSvc, paymentSvc, adminOpsSvc, log)

	return authSvc, otpSvc, bookingSvc, seatHub, []server.RouteRegistrar{
		authHandler,
		catalogHandler,
		adminCatalogHandler,
		adminVenueHandler,
		adminOpsHandler,
		bookingHandler,
		paymentHandler,
		staffHandler,
		cldHandler,
	}
}

type httpShutdowner interface {
	Shutdown(ctx context.Context) error
}

type stoppable interface {
	Stop(ctx context.Context) error
}

type closable interface {
	Close(ctx context.Context) error
}

func serveUntilShutdown(
	ctx context.Context,
	log *slog.Logger,
	ln net.Listener,
	httpSrv *http.Server,
	sched stoppable,
	mailSvc closable,
	closeDB func() error,
) error {
	errCh := make(chan error, 1)
	go func() {
		if err := httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	var serveErr error
	select {
	case serveErr = <-errCh:
	case <-ctx.Done():
		log.Info("Shutdown signal received")
	}

	shutdownErr := shutdownSequence(log, httpSrv, sched, mailSvc, closeDB)
	if serveErr != nil {
		return serveErr
	}
	return shutdownErr
}

// shutdownSequence drains strictly in order: HTTP (15s) -> Scheduler (10s) -> Mail (10s) -> DB close.
func shutdownSequence(
	log *slog.Logger,
	httpSrv httpShutdowner,
	sched stoppable,
	mailSvc closable,
	closeDB func() error,
) error {
	var errs []error

	if httpSrv != nil {
		httpCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		if err := httpSrv.Shutdown(httpCtx); err != nil {
			errs = append(errs, fmt.Errorf("http shutdown: %w", err))
		}
		cancel()
	}

	if sched != nil {
		schedCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if err := sched.Stop(schedCtx); err != nil {
			errs = append(errs, fmt.Errorf("scheduler stop: %w", err))
		}
		cancel()
	}

	if mailSvc != nil {
		mailCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if err := mailSvc.Close(mailCtx); err != nil {
			errs = append(errs, fmt.Errorf("mail drain: %w", err))
		}
		cancel()
	}

	if closeDB != nil {
		if err := closeDB(); err != nil {
			errs = append(errs, fmt.Errorf("db close: %w", err))
		}
	}

	if len(errs) > 0 {
		for _, err := range errs {
			log.Error("Shutdown step error", "error", err)
		}
		return errors.Join(errs...)
	}
	log.Info("Graceful shutdown complete")
	return nil
}
