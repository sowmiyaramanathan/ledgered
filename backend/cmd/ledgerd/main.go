package main

import (
	"context"
	"ledgerd/apperrors"
	"ledgerd/db/postgres"
	"ledgerd/internal/config"
	"ledgerd/internal/handlers"
	"ledgerd/internal/models"
	"ledgerd/internal/services"
	"ledgerd/internal/web"
	"ledgerd/middlewares"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	config, err := config.LoadConfig()
	if err != nil {
		return
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if config.Env == "DEV" {
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}))
	}
	slog.SetDefault(logger)

	db, sqlDB, err := postgres.Connect(config)
	if err != nil {
		return
	}

	apperrors.RegisterAppErrors()
	model := models.New(db)
	svc := services.New(&model)
	handler := handlers.New(&svc, config.WebhookSecret)

	r := web.NewRouter(*handler)

	lr := middlewares.LoggingMiddleware(r)

	server := &http.Server{
		Addr:    ":8000",
		Handler: lr,
	}
	go func() {
		slog.Info("Server starting...", "address", server.Addr)
		if err = server.ListenAndServe(); err != nil {
			slog.Warn("server stopped unexpectedly", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutdown signal received")

	sutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(sutdownCtx); err != nil {
		slog.Error("server shutdown failed", "error", err)
		return
	}

	if err := sqlDB.Close(); err != nil {
		slog.Error("database pool close failed", "error", err)
		return
	}

	slog.Info("Server exited cleanly")
}
