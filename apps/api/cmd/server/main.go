package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dr-toke/api/internal/api"
	"github.com/dr-toke/api/internal/config"
	"github.com/dr-toke/api/internal/db"
	"github.com/dr-toke/api/internal/jobs"
	"github.com/dr-toke/api/internal/storage"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("db connect", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		slog.Error("migrations", "err", err)
		os.Exit(1)
	}

	// MinIO — image storage (optional; pipeline degrades gracefully if unavailable)
	minioClient, err := storage.NewMinioClient(cfg)
	if err != nil {
		slog.Warn("minio client init failed — images disabled", "err", err)
		minioClient = nil
	} else if err := storage.EnsureBucket(ctx, minioClient, cfg.MinioBucket); err != nil {
		slog.Warn("minio bucket setup failed — images disabled", "err", err)
		minioClient = nil
	}

	riverClient, err := jobs.New(ctx, pool, cfg, minioClient)
	if err != nil {
		slog.Error("river client", "err", err)
		os.Exit(1)
	}

	if err := riverClient.Start(ctx); err != nil {
		slog.Error("river start", "err", err)
		os.Exit(1)
	}

	router := api.NewRouter(cfg, pool, riverClient)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("server starting", "port", cfg.Port, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")

	riverClient.Stop(context.Background()) //nolint:errcheck

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)

	slog.Info("stopped")
}
