package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/example/fiber-go-monolithic-boilerplate/internal/app"
	"github.com/example/fiber-go-monolithic-boilerplate/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))
	slog.SetDefault(logger)

	app := app.NewRouter(cfg, logger)

	go func() {
		logger.Info("api server starting", "addr", ":"+cfg.Port, "env", cfg.AppEnv)
		if err := app.Listen(":" + cfg.Port); err != nil {
			logger.Error("api server failed", "error", err)
			os.Exit(1)
		}
	}()

	shutdownSignals := make(chan os.Signal, 1)
	signal.Notify(shutdownSignals, syscall.SIGINT, syscall.SIGTERM)

	sig := <-shutdownSignals
	logger.Info("shutdown signal received", "signal", sig.String())

	if err := app.Shutdown(); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}

	logger.Info("api server stopped")
}
