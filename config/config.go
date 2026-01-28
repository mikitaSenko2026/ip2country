package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Port                int
	LogLevel            string
	RateLimiterType     string
	RateLimitRPS        int
	RedisURL            string
	RateLimiterFailOpen bool
	DataSourceType      string
	DataSourcePath      string
}

const (
	TypeMemory = "memory"
	TypeRedis  = "redis"
)

const (
	TypeCSV = "csv"
)

func Load() Config {
	v := viper.New()
	v.AutomaticEnv()

	v.SetDefault(PORT, 8080)
	v.SetDefault(LogLevel, "info")
	v.SetDefault(RateLimiterType, TypeMemory)
	v.SetDefault(RateLimitRPS, 10.0)
	v.SetDefault(RateLimiterFailOpen, true)
	v.SetDefault(DataSourceType, TypeCSV)

	cfg := Config{
		Port:                v.GetInt(PORT),
		LogLevel:            v.GetString(LogLevel),
		RateLimiterType:     v.GetString(RateLimiterType),
		RateLimitRPS:        v.GetInt(RateLimitRPS),
		RedisURL:            v.GetString(RedisURL),
		RateLimiterFailOpen: v.GetBool(RateLimiterFailOpen),
		DataSourceType:      v.GetString(DataSourceType),
		DataSourcePath:      v.GetString(DataSourcePath),
	}

	if err := validate(cfg); err != nil {
		panic(fmt.Errorf("failed to validate configuration: %w", err))
	}

	return cfg
}

func parseLogLevel(cfg Config) slog.Level {
	switch strings.ToLower(cfg.LogLevel) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func InitLogger(cfg Config) {
	logLevel := parseLogLevel(cfg)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))
	slog.SetDefault(logger)
}

func validate(cfg Config) error {
	if cfg.Port <= 0 || cfg.Port > 65535 {
		return fmt.Errorf("invalid %s: must be between 1 and 65535", PORT)
	}

	return nil
}
