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

	"github.com/lozayonasadugna-dotcom/addis-eats-api-capstone-project/internal/menu"
	"github.com/lozayonasadugna-dotcom/addis-eats-api-capstone-project/internal/order"
)

type application struct {
	addr          string
	allowedOrigin string
	logger        *slog.Logger
	dishes        menu.Store
	orders        order.Store
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	port := envOrDefault("PORT", "8080")
	allowedOrigin := envOrDefault("ALLOWED_ORIGINS", "http://localhost:3000")

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	dishStore := menu.NewMemoryStore()
	_ = menu.Seed(context.Background(), dishStore)
	orderStore := order.NewMemoryStore()

	app := &application{
		addr:          ":" + port,
		allowedOrigin: allowedOrigin,
		logger:        logger,
		dishes:        dishStore,
		orders:        orderStore,
	}

	srv := &http.Server{
		Addr:         app.addr,
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("server_starting", "addr", app.addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-errCh:
		logger.Error("server_failed", "error", err.Error())
		os.Exit(1)
	case <-sigCtx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("shutdown_failed", "error", err.Error())
			os.Exit(1)
		}
		logger.Info("server_stopped")
	}
}
