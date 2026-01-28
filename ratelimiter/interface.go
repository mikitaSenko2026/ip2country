package ratelimiter

import (
	"context"
	"fmt"
	"ip2country/config"
	"log/slog"
)

type RateLimiter interface {
	Allow(ctx context.Context, key string) (allowed bool)
	Close() error
}

func New(cfg config.Config) (RateLimiter, error) {
	if cfg.RateLimitRPS <= 0 {
		return nil, fmt.Errorf("rate limit RPS must be positive")
	}

	switch cfg.RateLimiterType {
	case config.TypeMemory:
		slog.Info("initializing memory rate limiter", "rps", cfg.RateLimitRPS)
		return NewMemoryRateLimiter(cfg.RateLimitRPS), nil
	case config.TypeRedis:
		if cfg.RedisURL == "" {
			return nil, fmt.Errorf("redis URL is required for redis rate limiter")
		}
		slog.Info("initializing redis rate limiter", "url", cfg.RedisURL, "rps", cfg.RateLimitRPS, "fail_open", cfg.RateLimiterFailOpen)
		return NewRedisRateLimiter(cfg.RedisURL, cfg.RateLimitRPS, cfg.RateLimiterFailOpen)
	default:
		return nil, fmt.Errorf("invalid rate limiter type: %s (must be '%s' or '%s')",
			cfg.RateLimiterType, config.TypeMemory, config.TypeRedis)
	}
}
