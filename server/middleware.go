package server

import (
	"log/slog"
	"strconv"
	"time"

	"ip2country/ratelimiter"

	"github.com/gofiber/fiber/v2"
)

func LoggingMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		latency := time.Since(start)
		status := c.Response().StatusCode()
		statusStr := strconv.Itoa(status)
		// Note: behind proxy, configure fiber.Config{ProxyHeader: "X-Forwarded-For"}
		ip := c.IP()

		HttpRequestsTotal.WithLabelValues(c.Method(), c.Path(), statusStr).Inc()
		HttpRequestDuration.WithLabelValues(c.Method(), c.Path()).Observe(latency.Seconds())

		logLvl := slog.LevelInfo
		if status >= 500 {
			logLvl = slog.LevelError
		} else if status >= 400 && status != 429 {
			logLvl = slog.LevelWarn
		}

		slog.Log(c.Context(), logLvl, "request processed",
			"method", c.Method(),
			"path", c.Path(),
			"ip", ip,
			"status", status,
			"latency_ms", float64(latency.Nanoseconds())/1e6,
		)

		return err
	}
}

func RateLimitMiddleware(limiter ratelimiter.RateLimiter) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Note: behind proxy, configure fiber.Config{ProxyHeader: "X-Forwarded-For"}
		key := c.IP()

		allowed := limiter.Allow(c.Context(), key)

		if !allowed {
			slog.Warn("rate limit exceeded", "ip", key)

			RateLimitDeniedTotal.WithLabelValues(key).Inc()

			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"error": "rate limit exceeded"})
		}

		return c.Next()
	}
}
