package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"soundflow/api/internal/config"
	"soundflow/api/internal/features/feature_requests"
	"soundflow/api/internal/features/users"
	"soundflow/api/internal/features/votes"
	"soundflow/api/internal/platform/auth"
	"soundflow/api/internal/platform/db"
	"soundflow/api/internal/platform/httpapi"
	"soundflow/api/internal/platform/logging"
	"soundflow/api/internal/platform/ratelimit"
)

func main() {
	if err := run(); err != nil {
		os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logging.New(cfg.LogLevel)
	log.Info("boot", "port", cfg.Port, "db", cfg.DBPath)

	rootCtx, cancelRoot := context.WithCancel(context.Background())
	defer cancelRoot()

	d, err := db.Open(rootCtx, db.Config{Path: cfg.DBPath})
	if err != nil {
		return err
	}
	defer func() { _ = d.Close() }()

	if err := db.RunMigrations(rootCtx, d); err != nil {
		return err
	}

	var count int
	if err := d.QueryRowContext(rootCtx, `SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		log.Info("seeding empty database")
		if err := db.RunSeed(rootCtx, d, time.Now().UTC().Unix()); err != nil {
			return err
		}
	}

	signer := auth.NewSigner(cfg.JWTSecret, cfg.JWTExpiry)

	usersRepo := users.NewRepository(d)
	usersSvc := users.NewService(users.Deps{Repo: usersRepo, Signer: signer, Cost: cfg.BcryptCost})
	usersHandler := users.NewHandler(usersSvc)

	frRepo := feature_requests.NewRepository(d)
	frSvc := feature_requests.NewService(feature_requests.Deps{Repo: frRepo})
	frHandler := feature_requests.NewHandler(frSvc)

	votesSvc := votes.NewService(votes.Deps{DB: d})
	votesHandler := votes.NewHandler(votesSvc)

	limiter := ratelimit.New(cfg.RateBurst, cfg.RateRefill)

	r := chi.NewRouter()
	r.Use(httpapi.RequestID())
	r.Use(httpapi.CSPMiddleware)
	r.Use(httpapi.CORS(cfg.CORSOrigin))
	r.Use(httpapi.BodyLimit(int64(cfg.BodyLimitKiB) * 1024))
	r.Use(httpapi.Recoverer(log))
	r.Use(httpapi.AccessLog(log))

	r.Get("/health", healthHandler(d))

	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Use(authRateLimit(limiter))
		r.Mount("/", usersHandler.PublicRoutes())
		r.With(users.AuthMiddleware(signer)).Get("/me", usersHandler.Me)
	})

	r.Group(func(r chi.Router) {
		r.Get("/api/v1/features", frHandler.List)
		r.Get("/api/v1/features/{id}", frHandler.Get)
	})

	r.Route("/api/v1/features/{id}/vote", func(r chi.Router) {
		r.Use(users.AuthMiddleware(signer))
		r.Post("/", votesHandler.VoteOnFeature)
	})

	r.Group(func(r chi.Router) {
		r.Use(users.AuthMiddleware(signer))
		r.Post("/api/v1/features", frHandler.Create)
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	select {
	case err := <-errCh:
		return err
	case sig := <-stop:
		log.Info("shutdown signal", "sig", sig.String())
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownWait)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown error", "err", err)
		return err
	}
	log.Info("shutdown complete")
	return nil
}

func healthHandler(d *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := d.PingContext(ctx); err != nil {
			httpapi.WriteError(w, http.StatusServiceUnavailable, httpapi.ErrorBody{
				Code:    httpapi.CodeHealthcheckFailed,
				Message: "Database is not reachable",
			})
			return
		}
		var fk int
		if err := d.QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&fk); err != nil || fk == 0 {
			httpapi.WriteError(w, http.StatusServiceUnavailable, httpapi.ErrorBody{
				Code:    httpapi.CodeHealthcheckFailed,
				Message: "Database foreign keys are not enabled",
			})
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func authRateLimit(l *ratelimit.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !l.Allow(ratelimit.ClientIP(r)) {
				httpapi.WriteMessage(w, http.StatusTooManyRequests, httpapi.CodeRateLimited, "Too many requests")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
