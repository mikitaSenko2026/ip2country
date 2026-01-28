package ratelimiter

import (
	"context"
	_ "embed"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

//go:embed ratelimit.lua
var luaScriptContent string

var luaScript = redis.NewScript(luaScriptContent)

type RedisRateLimiter struct {
	client   *redis.Client
	rps      int
	capacity int
	failOpen bool
}

func NewRedisRateLimiter(redisURL string, rps int, failOpen bool) (*RedisRateLimiter, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	// Sets burst size equal to refill rate to prevent excessive spikes.
	capacity := rps
	if capacity < 1 {
		capacity = 1
	}
	return &RedisRateLimiter{
		client:   client,
		rps:      rps,
		failOpen: failOpen,
		capacity: capacity,
	}, nil
}

func (rl RedisRateLimiter) Allow(ctx context.Context, key string) bool {
	now := time.Now().UnixMilli()

	result, err := luaScript.Run(ctx, rl.client, []string{"ratelimit:" + key},
		rl.capacity,
		rl.rps,
		now,
	).Int64Slice()

	if err != nil {
		slog.Error("redis rate limiter error", "error", err, "fail_open", rl.failOpen)
		// If Redis fails, we allow the request if failOpen is true
		return rl.failOpen
	}

	allowed := result[0] == 1

	if !allowed {
		return false
	}

	return true
}

func (rl RedisRateLimiter) Close() error {
	return rl.client.Close()
}
