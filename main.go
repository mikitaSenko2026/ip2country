package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ip2country/config"
	"ip2country/datasource"
	"ip2country/ratelimiter"
	"ip2country/server"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg := config.Load()
	config.InitLogger(cfg)

	slog.Info("config loaded successfully", "port", cfg.Port, "log_level", cfg.LogLevel, "limiter", cfg.RateLimiterType)

	slog.Info("loading IP database", "type", cfg.DataSourceType, "path", cfg.DataSourcePath)
	startTime := time.Now()

	ds, err := datasource.New(cfg)
	if err != nil {
		slog.Error("failed to init datasource", "error", err)
		panic(fmt.Sprintf("datasource initialization failed: %v", err))
	}

	loadDuration := time.Since(startTime)
	slog.Info("IP database loaded successfully", "duration_ms", loadDuration.Milliseconds())

	limiter, err := ratelimiter.New(cfg)
	if err != nil {
		slog.Error("failed to init rate limiter", "error", err)
		panic(fmt.Sprintf("rate limiter initialization failed: %v", err))
	}

	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
	})
	app.Use(recover.New())

	server.SetupRoutes(app, limiter, ds)

	go func() {
		addr := fmt.Sprintf(":%d", cfg.Port)
		slog.Info("starting server", "addr", addr)
		if err := app.Listen(addr); err != nil {
			slog.Error("server failed", "error", err)
			panic(fmt.Sprintf("server failed to start: %v", err))
		}
	}()

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	sig := <-c
	slog.Info("received shutdown signal", "signal", sig.String())

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		slog.Error("server shutdown failed", "error", err)
	}

	if err := limiter.Close(); err != nil {
		slog.Error("failed to close limiter", "error", err)
	}
	slog.Info("shutdown complete")
}
