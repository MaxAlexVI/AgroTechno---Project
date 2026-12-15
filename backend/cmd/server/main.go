package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/config"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/db"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/handler"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/repository"
	"github.com/MaxAlexVI/AgroTechno---Project/backend/internal/service"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("сервер остановлен", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := db.Migrate(pool); err != nil {
		return err
	}
	if err := db.Seed(ctx, pool, cfg.SeedManagerPassword, cfg.SeedWorkerPassword, log); err != nil {
		return err
	}

	store := repository.New(pool)
	authSvc, err := service.NewAuthService(store, cfg.SessionTTL, service.SystemClock{}, log)
	if err != nil {
		return err
	}
	cleanupCtx, stopCleanup := context.WithCancel(context.Background())
	defer stopCleanup()
	service.StartSessionCleanup(cleanupCtx, store, log)

	srv := &http.Server{
		Addr: ":" + cfg.AppPort,
		Handler: newRouter(
			log,
			authSvc,
			handler.NewHealthHandler(service.NewHealthService(pool), log),
			handler.NewAuthHandler(authSvc, cfg.CookieSecure, log),
			handler.NewReferenceHandler(service.NewReferenceService(store), log),
			handler.NewTaskHandler(service.NewTaskService(store, service.SystemClock{}, cfg.Location), log),
		),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("сервер запущен", "addr", srv.Addr, "timezone", cfg.Timezone)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}
